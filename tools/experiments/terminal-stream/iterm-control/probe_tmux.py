"""Private tmux control-mode probe; metadata only, never an iTerm2/Windows test."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import select
import socket as sockets
import shlex
import subprocess
import sys
import tempfile
import time


class Control:
    def __init__(self, process):
        self.process = process
        self.pending = bytearray()
        self.block = None
        self.body = []
        self.body_bytes = 0
        self.responses = []
        self.records = 0
        self.total = 0
        self.max_record = 0
        self.outputs = 0
        self.output_bytes = 0
        self.output_max_record = 0
        self.escaped = 0
        self.notifications = {}

    def pump(self, duration):
        end = time.monotonic() + duration
        while time.monotonic() < end:
            ready = select.select([self.process.stdout], [], [], max(0, end - time.monotonic()))[0]
            if not ready:
                break
            data = os.read(self.process.stdout.fileno(), 65536)
            if not data:
                raise RuntimeError("Owned control client ended unexpectedly")
            self.total += len(data)
            self.pending.extend(data)
            if len(self.pending) > 8 * 1024 * 1024:
                raise RuntimeError("Diagnostic line bound exceeded")
            while b"\n" in self.pending:
                at = self.pending.index(b"\n")
                line = bytes(self.pending[:at]).rstrip(b"\r")
                del self.pending[:at + 1]
                self.records += 1
                self.max_record = max(self.max_record, at + 1)
                self.handle(line, at + 1)

    def handle(self, line, wire_length):
        if self.block:
            if line.startswith((b"%end " + self.block, b"%error " + self.block)):
                body = b"\n".join(self.body)
                self.responses.append((body, line.startswith(b"%error ")))
                self.block, self.body = None, []
                self.body_bytes = 0
            else:
                self.body.append(line)
                self.body_bytes += len(line)
                if self.body_bytes > 8 * 1024 * 1024:
                    raise RuntimeError("Diagnostic response bound exceeded")
            return
        if line.startswith(b"%begin "):
            self.block = b" ".join(line.split()[1:3])
            return
        name = line.split(b" ", 1)[0].decode("ascii", "replace")
        self.notifications[name] = self.notifications.get(name, 0) + 1
        if line.startswith(b"%output "):
            payload = line.split(b" ", 2)[2]
        elif line.startswith(b"%extended-output "):
            payload = line.split(b" : ", 1)[1]
        else:
            return
        # Own synthetic output only. Keep counts, not payload or a text hash.
        self.outputs += 1
        self.output_max_record = max(self.output_max_record, wire_length)
        self.escaped += len(re.findall(rb"\\[0-7]{3}", payload))
        decoded = re.sub(rb"\\([0-7]{3})", lambda m: bytes([int(m[1], 8)]), payload)
        self.output_bytes += len(decoded)
        if any(c < 32 for c in payload):
            raise RuntimeError("Raw control byte inside output record")

    def command(self, command):
        expected = len(self.responses) + 1
        self.process.stdin.write(command.encode() + b"\n")
        self.process.stdin.flush()
        end = time.monotonic() + 8
        while len(self.responses) < expected:
            if time.monotonic() >= end:
                raise RuntimeError("Owned command guard timed out")
            self.pump(0.05)
        body, error = self.responses[-1]
        if error:
            raise RuntimeError("Owned tmux rejected probe command (body omitted)")
        return body

    def stats(self):
        return {"records": self.records, "read_bytes": self.total,
                "max_wire_record_bytes": self.max_record,
                "output_records": self.outputs, "decoded_output_bytes": self.output_bytes,
                "max_output_wire_record_bytes": self.output_max_record,
                "octal_escape_count": self.escaped, "partial_record_bytes": len(self.pending)}


def run(binary):
    with tempfile.TemporaryDirectory(prefix="asd-tmux-control-") as scratch:
        root = Path(scratch)
        socket = root / "server.sock"
        env = {"PATH": "/usr/bin:/bin", "HOME": scratch, "SHELL": "/bin/sh",
               "TERM": "xterm-256color", "LANG": "C", "PS1": "ASD_PROMPT> "}
        args = [str(binary), "-S", str(socket), "-f", "/dev/null"]

        def cli(*command):
            p = subprocess.run(args + list(command), env=env, cwd=root,
                               stdin=subprocess.DEVNULL, capture_output=True, timeout=8)
            if p.returncode:
                raise RuntimeError("Owned tmux CLI failed (body omitted)")
            return p.stdout

        cli("new-session", "-d", "-s", "probe", "-x", "191", "-y", "69", "/bin/sh", "-i")
        process = None
        result = None
        try:
            identity = cli("list-panes", "-t", "probe", "-F", "#{pane_id} #{pane_pid}").split()
            pane = identity[0].decode()
            shell_pid = int(identity[1])
            server_pid = int(cli("display-message", "-p", "#{pid}").strip())
            process = subprocess.Popen(args + ["-C", "attach-session", "-t", "probe"],
                                       env=env, cwd=root, stdin=subprocess.PIPE,
                                       stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
            control = Control(process)
            control.pump(0.3)
            control.command("refresh-client -C 191,69")
            before = control.command(f"capture-pane -peJN -S -2000 -t {pane}")
            control.command(f"copy-mode -t {pane}")
            copying = control.command(f"capture-pane -peJN -S -2000 -t {pane}")
            copy_result = {"viewport": [191, 69], "before_body_bytes": len(before),
                           "copy_body_bytes": len(copying), "capture_unchanged": before == copying,
                           "whole_view_json_used": False}
            control.command(f"send-keys -X -t {pane} cancel")
            control.command("refresh-client -C 300,100")
            resized = control.command(f"capture-pane -peJN -S -2000 -t {pane}")
            control.command("refresh-client -C 191,69")
            started = time.monotonic()
            control.pump(6.1)
            control.command(f"list-panes -t {pane} -F '#{{pane_id}} #{{pane_pid}}'")
            idle = {"seconds": time.monotonic() - started, "control_alive": process.poll() is None}
            fixture = root / "fixture.py"
            fixture.write_text("import sys,time,pathlib\n"
                               "if len(sys.argv)>1:\n"
                               " sys.stdout.buffer.write(b'\\x1b]2;ASD_PENDING');sys.stdout.flush()\n"
                               " pathlib.Path('pending-ready').touch();time.sleep(6.2)\n"
                               " sys.stdout.buffer.write(b'ASD_PENDING_DONE\\n');sys.stdout.flush()\n"
                               "else:\n"
                               " pattern=b'ASD\\\\DATA\\x00\\t'+b'x'*150+b'\\r\\n'\n"
                               " data=(pattern*14000)[:2238384]\n"
                               " sys.stdout.buffer.write(data+b'\\r\\nASD_OUTPUT_DONE\\r\\n');sys.stdout.flush()\n")

            def send_fixture(extra=""):
                text = shlex.quote(sys.executable) + " -u " + shlex.quote(str(fixture)) + extra
                cli("send-keys", "-t", pane, "-l", text)
                cli("send-keys", "-t", pane, "Enter")

            def wait_visible(marker, deadline=12):
                end = time.monotonic() + deadline
                while time.monotonic() < end:
                    control.pump(0.1)
                    if marker in cli("capture-pane", "-p", "-t", pane):
                        return
                raise RuntimeError("Owned fixture completion timeout (body omitted)")

            send_fixture()
            wait_visible(b"ASD_OUTPUT_DONE")
            burst = control.stats()
            if burst["decoded_output_bytes"] < 2238384:
                raise RuntimeError("Synthetic output did not fully drain")
            send_fixture(" pending")
            end = time.monotonic() + 3
            while not (root / "pending-ready").exists():
                if time.monotonic() > end:
                    raise RuntimeError("Owned pending fixture not ready")
                control.pump(0.05)
            pending_before = control.command(f"capture-pane -pPC -t {pane}")
            wait_visible(b"ASD_PENDING_DONE")
            pending_after = control.command(f"capture-pane -pPC -t {pane}")
            cli("send-keys", "-t", pane, "-l", "printf '\\033[0m'")
            cli("send-keys", "-t", pane, "Enter")
            control.pump(0.2)
            pending_complete = control.command(f"capture-pane -pPC -t {pane}")
            final_identity = cli("list-panes", "-t", "probe", "-F", "#{pane_id} #{pane_pid}").split()
            os.kill(shell_pid, 0)
            result = {"version": cli("-V").decode().strip(),
                      "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
                      "scope": "macOS native tmux private socket and shell; no iTerm2 GUI or Windows",
                      "pane": pane, "shell_pid": shell_pid, "server_pid": server_pid,
                      "same_identity": final_identity == identity,
                      "idle": idle, "copy_control": copy_result,
                      "resized_view_capture_bytes": len(resized), "burst": burst,
                      "pending_sequence": {"before_bytes": len(pending_before),
                                           "after_stall_bytes": len(pending_after),
                                           "after_complete_sgr_bytes": len(pending_complete),
                                           "shell_still_alive": True},
                      "final_wire": control.stats(), "raw_terminal_retained": False}
            return result
        finally:
            cli("kill-server")
            if process:
                process.communicate(timeout=5)
            # A leftover socket pathname does not establish a live server.
            # Test only this owned socket; never the default server or process name.
            accepting = True
            end = time.monotonic() + 2
            while accepting and time.monotonic() < end:
                with sockets.socket(sockets.AF_UNIX) as check:
                    check.settimeout(0.1)
                    accepting = check.connect_ex(str(socket)) == 0
                if accepting:
                    time.sleep(0.05)
            if accepting:
                raise RuntimeError("Owned server still accepts connections after kill-server")
            if result is not None:
                result["cleanup"] = {"kill_server_completed": True,
                                     "owned_control_exit": process.returncode,
                                     "owned_socket_accepting": False}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tmux", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    with args.output.open("x") as out:
        try:
            result = {"passed": True, **run(args.tmux.resolve())}
        except Exception as exc:
            result = {"passed": False, "error_class": type(exc).__name__, "error": str(exc)}
            out.write(json.dumps(result, indent=2) + "\n")
            raise
        out.write(json.dumps(result, indent=2) + "\n")
