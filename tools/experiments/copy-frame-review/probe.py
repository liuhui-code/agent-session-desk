#!/usr/bin/env python3
"""Owned POSIX psmux wire review; structural JSON only, no host clipboard calls.

Never point at a user registry. See README.md for scope and replay instructions.
"""
import argparse
import hashlib
import json
import os
import pathlib
import re
import shlex
import socket
import subprocess
import sys
import tempfile
import threading
import time


class Peer:
    def __init__(self, port, key, width=191, height=69, compact=True, slow=False):
        self.sock = socket.socket()
        if slow:
            self.sock.setsockopt(socket.SOL_SOCKET, socket.SO_RCVBUF, 4096)
        self.sock.settimeout(2)
        self.sock.connect(("127.0.0.1", port))
        self.reader = self.sock.makefile("rb")
        self.send("AUTH " + key)
        assert self.reader.readline(128) == b"OK\n", "private authentication"
        self.send("PERSISTENT ASD-VIEW-1" if compact else "PERSISTENT")
        if compact:
            assert self.reader.readline(128) == b"ASD-VIEW compact-v1 2097152\n"
        self.sock.settimeout(None)  # Silent live streams have no idle read deadline.
        self.cv = threading.Condition()
        self.frames = self.nc = self.bytes = self.max_record = self.clips = 0
        self.copy_frames = self.row_changes = 0
        self.max_synthetic_counter = -1
        self.errors = []
        self.latest = {}
        self.paused = threading.Event()
        self.closed = False
        self.thread = threading.Thread(target=self.read, daemon=True)
        self.thread.start()
        self.send(f"client-attach\nclient-size {width} {height}\ndump-state")
        self.wait(lambda x: x.get("cols") == width)

    def send(self, command):
        self.sock.sendall((command + "\n").encode())

    def read(self):
        try:
            while not self.closed:
                if self.paused.is_set():
                    time.sleep(0.01)
                    continue
                line = self.reader.readline(3 * 1024 * 1024)
                if not line:
                    raise EOFError()
                if not line.endswith(b"\n"):
                    raise ValueError("incomplete_or_oversize")
                with self.cv:
                    self.bytes += len(line)
                    self.max_record = max(self.max_record, len(line))
                    if line.strip() == b"NC":
                        self.nc += 1
                    elif line.startswith(b"{"):
                        obj = json.loads(line)
                        self.frames += 1
                        self.clips += int(bool(obj.get("clipboard_osc52")))
                        self.copy_frames += int(bool(obj["layout"].get("copy_mode")))
                        self.row_changes += int(self.latest.get("rows_v2") != obj["layout"].get("rows_v2"))
                        self.latest = obj["layout"]
                        for row in self.latest.get("rows_v2", []):
                            for run in row.get("runs", []):
                                for value in re.findall(r"ROW (\d{8})", run.get("text", "")):
                                    self.max_synthetic_counter = max(self.max_synthetic_counter, int(value))
                    else:
                        raise ValueError("unexpected_record_category")
                    self.cv.notify_all()
        except Exception as exc:
            if not self.closed:
                with self.cv:
                    self.errors.append(type(exc).__name__)
                    self.cv.notify_all()

    def wait(self, predicate, timeout=6):
        end = time.monotonic() + timeout
        with self.cv:
            while not predicate(self.latest):
                assert not self.errors, self.errors
                remaining = end - time.monotonic()
                assert remaining > 0, ("owned state wait timeout", {k: self.latest.get(k)
                    for k in ("rows", "cols", "copy_mode", "sel_start_col", "sel_end_col")})
                self.cv.wait(remaining)

    def stats(self):
        with self.cv:
            return {"bytes": self.bytes, "frames": self.frames, "nc": self.nc,
                    "max_record_including_lf": self.max_record,
                    "clipboard_records": self.clips, "copy_frames": self.copy_frames,
                    "row_changes": self.row_changes, "copy_mode": self.latest.get("copy_mode"),
                    "max_synthetic_counter": self.max_synthetic_counter,
                    "errors": list(self.errors)}

    def close(self):
        self.closed = True
        self.sock.shutdown(socket.SHUT_RDWR)
        self.sock.close()
        self.thread.join(3)
        self.reader.close()


def delta(before, after):
    return {k: after[k] - before[k] for k in
            ("bytes", "frames", "nc", "clipboard_records", "copy_frames", "row_changes")}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--binary", type=pathlib.Path, required=True)
    parser.add_argument("--output", type=pathlib.Path, required=True)
    parser.add_argument("--queue", action="store_true", help="finite command reply backlog case only")
    parser.add_argument("--queue-pace-ms", type=int, default=0)
    parser.add_argument("--frozen-only", action="store_true", help="frozen copy transport regression")
    args = parser.parse_args()
    assert sys.platform == "darwin", "review clipboard safety checked only for fixed mac source"
    binary = str(args.binary.resolve())
    result = {"binary_sha256": hashlib.sha256(args.binary.read_bytes()).hexdigest(),
              "platform": sys.platform, "raw_output_retained": False, "phases": []}
    peers = []
    with tempfile.TemporaryDirectory(prefix="asd-copy-review-") as directory:
        root = pathlib.Path(directory)
        config = root / "empty.conf"
        config.write_text("")
        env = {"PATH": "/usr/bin:/bin", "HOME": directory, "USERPROFILE": directory,
               "TMPDIR": directory, "SHELL": "/bin/sh", "TERM": "xterm-256color",
               "LANG": "C", "PSMUX_NO_WARM": "1", "PSMUX_ALLOW_NESTING": "1",
               "PSMUX_CONFIG_FILE": str(config), "PSMUX_DATA_DIR": str(root / "registry"),
               "XDG_CONFIG_HOME": str(root / "config"), "XDG_STATE_HOME": str(root / "state")}
        namespace, session = "asd_copy_review", "owned"

        def cli(*words):
            proc = subprocess.run([binary, "-L", namespace, *words], env=env,
                                  cwd=root, capture_output=True, timeout=10)
            assert proc.returncode == 0, ("owned command failed", words[0], proc.returncode,
                                          len(proc.stdout), len(proc.stderr))
            return proc.stdout

        def phase(name, seconds=3, poll=False):
            before = a.stats()
            start = time.monotonic()
            next_poll = start
            while time.monotonic() - start < seconds:
                if poll and time.monotonic() >= next_poll:
                    a.send("dump-state")
                    next_poll += 1
                time.sleep(0.02)
            end = a.stats()
            assert not end["errors"], end["errors"]
            row = {"phase": name, "seconds": time.monotonic() - start,
                   "one_hz_dump": poll, **delta(before, end),
                   "copy_before": before["copy_mode"], "copy_after": end["copy_mode"],
                   "synthetic_counter_before": before["max_synthetic_counter"],
                   "synthetic_counter_after": end["max_synthetic_counter"],
                   "max_record_including_lf_cumulative": end["max_record_including_lf"]}
            result["phases"].append(row)
            print(json.dumps(row), flush=True)

        def text(command):
            a.send("send-keys -t %" + str(pane) + " -H " +
                   " ".join(f"{n:02x}" for n in command.encode()) +
                   f"\nsend-keys -t %{pane} Enter")

        def output(seconds):
            # One changing visible row; finite child, no terminal body recorded.
            code = ("import time; [(print('\\x1b[HROW %08d'%i,end='',flush=True),"
                    "time.sleep(.01)) for i in range(" + str(seconds * 100) + ")]")
            text(shlex.quote(sys.executable) + " -c " + shlex.quote(code))

        def work_stats():
            with socket.create_connection(("127.0.0.1", port), timeout=2) as conn:
                reader = conn.makefile("rb")
                conn.sendall(("AUTH " + key + "\n").encode())
                assert reader.readline(128) == b"OK\n"
                conn.sendall(b"ASD-VIEW-WORK ; display-message -p ASD-WORK-UNSUPPORTED\n")
                value = reader.readline(512)
                reader.close()
                if not value.startswith(b"ASD-VIEW-WORK 1 "):
                    return None  # Old fixed runtime has no diagnostic capability.
                return {k.decode(): int(v) for k, v in re.findall(rb"([a-z-]+)=(\d+)", value)}

        started = False
        try:
            cli("new-session", "-d", "-s", session, "-c", directory,
                "-x", "191", "-y", "69", "--", "/bin/sh", "-i")
            started = True
            cli("set-option", "-g", "mouse", "on")
            base = str(root / "registry") + "\\" + namespace + "__" + session
            key = pathlib.Path(base + ".key").read_text().strip()
            port = int(pathlib.Path(base + ".port").read_text())
            pane = int(cli("list-panes", "-t", session, "-F", "#{pane_id}").strip().lstrip(b"%"))
            a = Peer(port, key)
            peers.append(a)
            if args.frozen_only:
                output(6)
                time.sleep(.5)
                a.send(f"copy-mode -t %{pane}\ndump-state")
                a.wait(lambda x: x.get("copy_mode"))
                before_work = work_stats()
                phase("frozen_copy_no_visible_change", seconds=3)
                after_work = work_stats()
                result["frozen_work"] = {"before": before_work, "after": after_work}
                observed = result["phases"][-1]
                assert observed["copy_before"] and observed["copy_after"]
                assert observed["row_changes"] == 0, "fixture must remain frozen"
                assert observed["frames"] <= 3, "unchanged copy floods complete screens"
                if before_work is not None and after_work is not None:
                    assert after_work["rows-builds"] == before_work["rows-builds"], "frozen rows rebuilt"
                    a.close()
                    peers.remove(a)
                    until = time.monotonic() + 2
                    closed_work = work_stats()
                    while closed_work["cached-bytes"] and time.monotonic() < until:
                        time.sleep(.02)
                        closed_work = work_stats()
                    result["view_closed_work"] = closed_work
                    assert closed_work["cached-bytes"] == 0, "last closed view retained row cache"
                    result["shell_backend_remains_after_view_close"] = bool(cli("list-panes", "-t", session))
                result["frozen_copy_regression"] = "pass"
                return
            if args.queue:
                a.send("client-size 500 200\ndump-state")
                a.wait(lambda x: x.get("cols") == 500)
                text("printf '\\033[2J\\033[H%s\\n' " + shlex.quote("0123456789" * 20))
                a.wait(lambda x: any("01234567890123456789" in run.get("text", "")
                       for row in x.get("rows_v2", []) for run in row.get("runs", [])))
                slow = Peer(port, key, width=500, height=200, slow=True)
                peers.append(slow)
                slow.paused.set()
                before = slow.stats()
                start = time.monotonic()
                count = 64
                commands = [f"copy-drag-begin {pane} 0 0 1 0\ndump-state"] + [
                    f"pane-mouse {pane} 32 {i} 0 M\ndump-state" for i in range(2, count + 1)]
                if args.queue_pace_ms:
                    for command in commands:
                        slow.send(command)
                        time.sleep(args.queue_pace_ms / 1000)
                else:
                    slow.send("\n".join(commands))
                a.wait(lambda x: x.get("sel_end_col") == count, timeout=10)
                final_ms = (time.monotonic() - start) * 1000
                time.sleep(.3)
                slow.paused.clear()
                slow.wait(lambda x: x.get("sel_end_col") == count, timeout=15)
                time.sleep(.3)
                result["finite_command_queue"] = {"commands": count,
                    "pace_ms": args.queue_pace_ms,
                    "fast_peer_final_selection_ms": final_ms,
                    "slow_peer_received": delta(before, slow.stats()),
                    "slow_peer_errors": slow.stats()["errors"],
                    "full_frames_at_least_request_count": slow.stats()["frames"] - before["frames"] >= count}
                slow.close()
                peers.remove(slow)
                reconnect = Peer(port, key, width=500, height=200)
                peers.append(reconnect)
                reconnect.wait(lambda x: x.get("sel_end_col") == count)
                result["new_connection_sees_existing_pane_selection"] = True
                return
            time.sleep(.3)
            phase("normal_quiet_no_poll")
            phase("normal_quiet_poll", poll=True)
            output(3)
            phase("normal_one_row_output_100hz", seconds=3.5)
            a.send(f"copy-mode -t %{pane}\ndump-state")
            a.wait(lambda x: x.get("copy_mode"))
            time.sleep(.2)
            phase("copy_quiet_no_poll")
            phase("copy_quiet_poll", poll=True)
            a.send(f"send-keys -t %{pane} Escape")
            a.wait(lambda x: not x.get("copy_mode"))
            output(5)
            time.sleep(.5)
            a.send(f"copy-mode -t %{pane}\ndump-state")
            a.wait(lambda x: x.get("copy_mode"))
            phase("copy_frozen_behind_one_row_output_100hz", seconds=3)
            time.sleep(2)
            b = Peer(port, key)
            peers.append(b)
            b.wait(lambda x: x.get("copy_mode"))
            b.send(f"send-keys -t %{pane} Escape")
            a.wait(lambda x: not x.get("copy_mode"))
            b.wait(lambda x: not x.get("copy_mode"))
            text("printf '\\033[2J\\033[HABCDE\\nSECOND\\n'")
            time.sleep(.3)
            a.send(f"copy-drag-begin {pane} 0 0 4 0\ndump-state")
            a.wait(lambda x: x.get("sel_end_col") == 4)
            b.wait(lambda x: x.get("sel_end_col") == 4)
            selection_a = {k: a.latest.get(k) for k in
                           ("copy_mode", "sel_start_row", "sel_start_col", "sel_end_row", "sel_end_col")}
            b.send(f"send-keys -t %{pane} Escape")
            a.wait(lambda x: not x.get("copy_mode"))
            result["same_pane_clients"] = {"a_selection_visible_to_b": True,
                                           "b_escape_exits_a_copy": True,
                                           "selection_geometry": selection_a}
            a.send(f"copy-drag-begin {pane} 0 0 4 0\ndump-state")
            a.wait(lambda x: x.get("sel_end_col") == 4)
            time.sleep(.1)
            before_a, before_b = a.stats(), b.stats()
            # Fixed non-Windows backend clipboard setter is a no-op; raw peer
            # counts JSON fields only and NEVER emits OSC52 or touches OS clipboard.
            a.send(f"send-keys -t %{pane} y\ndump-state")
            time.sleep(.4)
            result["synthetic_yank"] = {"a": delta(before_a, a.stats()),
                                         "b": delta(before_b, b.stats()),
                                         "host_clipboard_api_called": False}
            # Yank may already leave copy mode. An extra Escape would be literal
            # shell input; use the backend's mode-only quit command instead.
            a.send(f"copy-mode -q -t %{pane}\nclient-size 500 200\ndump-state")
            a.wait(lambda x: x.get("cols") == 500 and not x.get("copy_mode"))
            phase("large_500x200_quiet_poll", poll=True)
            b.close()
            peers.remove(b)
            output(3)
            phase("large_500x200_one_row_output_100hz", seconds=3.5)
            slow = Peer(port, key, width=500, height=200, slow=True)
            peers.append(slow)
            slow.paused.set()
            output(9)
            before = a.stats()
            begin = time.monotonic()
            phase("fast_peer_while_other_tcp_reader_paused_500x200", seconds=9.5)
            # Read remaining finite bytes without retaining body. TCP buffer timeouts
            # are per write, not an application-wide 5s deadline.
            slow.paused.clear()
            time.sleep(2)
            result["slow_peer"] = {"pause_seconds": time.monotonic() - begin - 2,
                                   "fast": delta(before, a.stats()), "slow": slow.stats()}
            text("printf '\\033[HAFTER_REVIEW\\n'")
            time.sleep(.3)
            result["owned_backend_responsive_after_load"] = bool(cli("list-panes", "-t", session))
        finally:
            for peer in peers:
                peer.close()
            if started:
                cli("kill-session", "-t", session)
                result["cleanup_kill_owned_session_ok"] = True
                until = time.monotonic() + 2
                while time.monotonic() < until:
                    try:
                        check = socket.create_connection(("127.0.0.1", port), timeout=.2)
                        check.close()
                    except OSError:
                        result["cleanup_owned_endpoint_closed"] = True
                        break
                    time.sleep(.05)
                assert result.get("cleanup_owned_endpoint_closed"), "owned cleanup not verified"
            args.output.parent.mkdir(parents=True, exist_ok=True)
            args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
