"""Isolated POSIX PTY shell/fixture return probe; never Windows evidence."""
import argparse
import json
import os
from pathlib import Path
import pty
import select
import shlex
import subprocess
import sys
import tempfile
import time


def run():
    if os.name != "posix":
        raise RuntimeError("This probe requires POSIX PTY; no Windows fallback")
    prompt = b"ASD_STREAM_PROMPT> "
    events = []
    with tempfile.TemporaryDirectory(prefix="asd-stream-shell-") as home:
        master, slave = pty.openpty()
        env = {"PATH": os.environ.get("PATH", "/usr/bin:/bin"), "HOME": home,
               "ENV": "/dev/null", "PS1": prompt.decode(), "LANG": "C", "TERM": "xterm-256color"}
        child = subprocess.Popen(["/bin/sh", "-i"], stdin=slave, stdout=slave, stderr=slave,
                                 cwd=home, env=env, start_new_session=True)
        os.close(slave)
        pending = bytearray()

        def send(text):
            data = text.encode()
            while data:
                data = data[os.write(master, data):]

        def until(marker):
            deadline = time.monotonic() + 3
            while marker not in pending:
                remaining = deadline - time.monotonic()
                if remaining <= 0 or not select.select([master], [], [], remaining)[0]:
                    raise RuntimeError("Synthetic marker timeout (raw terminal text omitted)")
                data = os.read(master, 8192)
                if not data:
                    raise RuntimeError("PTY EOF before synthetic marker")
                pending.extend(data)
                if len(pending) > 65536:
                    raise RuntimeError("Probe capture bound exceeded")
            pos = pending.index(marker) + len(marker)
            result = bytes(pending[:pos])
            del pending[:pos]
            return result

        def check_pid(stage):
            send("printf 'ASD_SHELL_PID=%s\\n' $$\n")
            until(("ASD_SHELL_PID=" + str(child.pid) + "\r\n").encode() + prompt)
            events.append(stage)

        try:
            until(prompt)
            check_pid("original shell PID confirmed")
            # A synthetic child, no private CLI/account/history or model request.
            agent = ("import sys;sys.stdout.write('\\x1b[?1049h\\x1b[?25l\\x1b[?1000h'"
                     "+'\\nASD_AGENT_READY\\n');sys.stdout.flush();"
                     "assert input()=='exit';sys.stdout.write('\\x1b[?1000l\\x1b[?25h\\x1b[?1049l');sys.stdout.flush()")
            send(shlex.quote(sys.executable) + " -u -c " + shlex.quote(agent)
                 + "; printf '\\nASD_CHILD_DONE\\n'\n")
            until(b"\x1b[?1000h\r\nASD_AGENT_READY\r\n")
            events.append("synthetic child entered alternate screen/mouse/cursor states")
            send("exit\n")
            output = until(b"\r\nASD_CHILD_DONE\r\n" + prompt)
            if b"\x1b[?1000l\x1b[?25h\x1b[?1049l" not in output:
                raise RuntimeError("Synthetic child restoration sequence missing")
            check_pid("child exited; original shell PID confirmed")
            started = time.monotonic()
            if select.select([master], [], [], 3.2)[0]:
                raise RuntimeError("Unexpected output/EOF during isolated idle")
            idle = time.monotonic() - started
            check_pid("idle completed; original shell still accepts command")
            send("printf 'ASD_POST_IDLE_%s\\n' OK\n")
            until(b"\r\nASD_POST_IDLE_OK\r\n" + prompt)
            events.append("post-idle command response confirmed")
            send("exit\n")
            code = child.wait(timeout=3)
            if code != 0:
                raise RuntimeError("Owned shell did not exit normally")
            return {"scope": "POSIX PTY shell and synthetic child only; no app/psmux/ConPTY/real Agent",
                    "events": events, "idle_seconds": round(idle, 3), "shell_exit": code,
                    "same_shell_pid": True, "terminal_content_retained": False}
        finally:
            if child.poll() is None:
                child.terminate()
                try:
                    child.wait(timeout=3)
                except subprocess.TimeoutExpired:
                    child.kill()
                    child.wait(timeout=3)
            os.close(master)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    # Refuse to overwrite evidence, even if this run subsequently fails.
    with args.output.open("x") as receipt:
        try:
            result = run()
        except Exception as exc:
            receipt.write(json.dumps({"passed": False, "reason": str(exc)}) + "\n")
            raise
        receipt.write(json.dumps({"passed": True, **result}, indent=2) + "\n")
