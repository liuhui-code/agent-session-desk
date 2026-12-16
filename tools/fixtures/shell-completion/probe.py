#!/usr/bin/env python3
"""Isolated real PSReadLine PTY probe; all command/history data is synthetic."""
import fcntl
import json
import os
from pathlib import Path
import pty
import re
import select
import struct
import subprocess
import sys
import termios
import time


def main():
    request = json.loads(Path(sys.argv[1]).read_text())
    root = Path(request["root"])
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 32, 140, 0, 0))
    env = dict(os.environ, TERM="xterm-256color", ASD_SHELL_TEST_ROOT=str(root))
    for key in ("HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "XDG_DATA_HOME",
                "XDG_CONFIG_HOME", "DOTNET_CLI_HOME"):
        env[key] = str(root)
    process = subprocess.Popen([request["binary"]] + request["args"], stdin=slave,
                               stdout=slave, stderr=slave, env=env, cwd=root,
                               start_new_session=True)
    os.close(slave)
    transcript = bytearray()
    stages = []

    def read_for(seconds=0.1):
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            if select.select([master], [], [], min(0.05, max(0, end-time.monotonic())))[0]:
                try:
                    data = os.read(master, 65536)
                except OSError:
                    return
                transcript.extend(data)
                # PSReadLine asks for the terminal cursor position on startup.
                if b"\x1b[6n" in data:
                    os.write(master, b"\x1b[1;1R")

    def until(check, label):
        end = time.monotonic() + 12
        while not check():
            if time.monotonic() > end:
                raise AssertionError(label + ": " + transcript[-2500:].decode("utf-8", "replace"))
            read_for()

    def send(data):
        os.write(master, data)
        read_for(0.15)

    try:
        until(lambda: b"ASD_READY" in transcript and b"ASD_PS>" in transcript, "shell ready")
        config = transcript.decode("utf-8", "replace")
        for expected in ('"Version":"2.4.5"', '"Source":"History"',
                         '"View":"InlineView"', '"Tab":"MenuComplete"'):
            assert expected in config, ("configuration", expected, config)
        options = json.loads(re.search(r"ASD_CONFIG=(\{[^\r\n]+\})", config)[1])
        inline_color = options["InlineColor"].encode()
        assert inline_color.startswith(b"\x1b[") and inline_color.endswith(b"m")
        stages.append("native-options")

        history = "Add-Content -LiteralPath '" + str(root / 'accepted.txt').replace("'", "''") + "' -Value 'ASD_HISTORY_PUBLIC'"
        send(history.encode("utf-8") + b"\r")
        until(lambda: (root / "accepted.txt").exists(), "seed synthetic command history")
        (root / "accepted.txt").unlink()
        history_start = len(transcript)

        send(b"Add-Con")
        until(lambda: re.search(re.escape(inline_color) + rb"[^\x1b\r\n]*ASD_HISTORY_PUBLIC",
                               transcript[history_start:]), "styled inline history suggestion")
        assert not (root / "accepted.txt").exists(), "suggestion executed without acceptance"
        send(b"\x1b[C")
        assert not (root / "accepted.txt").exists(), "acceptance submitted command"
        send(b"\r")
        until(lambda: (root / "accepted.txt").exists(), "explicit history execution")
        assert (root / "accepted.txt").read_text(encoding="utf-8-sig").splitlines() == ["ASD_HISTORY_PUBLIC"]
        stages.append("history-right-accept-enter-once")

        send(b"ASDCompletion\t")
        until(lambda: b"ASDCompletionAlpha" in transcript and b"ASDCompletionBeta" in transcript,
              "native completion menu")
        send(b"\r")
        assert not (root / "completed.txt").exists(), "menu acceptance submitted command"
        send(b"\r")
        until(lambda: (root / "completed.txt").exists(), "explicit completion execution")
        assert len((root / "completed.txt").read_text().splitlines()) == 1
        stages.append("tab-menu-accept-enter-once")

        cancel_start = len(transcript)
        send(b"ASDCompletion\t")
        send(b"\x1b")
        send(b"\x03")
        send(b"Write-Output ASD_CANCEL_PUBLIC_MARKER\r")
        until(lambda: b"\r\nASD_CANCEL_PUBLIC_MARKER\r\n" in transcript[cancel_start:],
              "cancel menu and continue native editing")
        assert len((root / "completed.txt").read_text().splitlines()) == 1
        assert b"Exception" not in transcript[cancel_start:], "cancel changed native exception behavior"
        stages.append("menu-escape-ctrl-c-preserves-shell")

        send(b"Add-Con\x1b[A")
        send(b"\r")
        until(lambda: len((root / "accepted.txt").read_text().splitlines()) == 2,
              "prefix history recall")
        stages.append("prefix-history")

        send(b"\x12ASD_HISTORY_PUBLIC\r")
        until(lambda: len((root / "accepted.txt").read_text().splitlines()) == 3,
              "reverse history search")
        stages.append("ctrl-r-history")

        (root / "ASDPath 中文.txt").write_text("ASD_PATH_PUBLIC_MARKER", encoding="utf-8")
        path_start = len(transcript)
        send(b"Get-Content -LiteralPath ./ASDPath\t\r")
        until(lambda: b"ASD_PATH_PUBLIC_MARKER" in transcript[path_start:], "Unicode path completion")
        stages.append("native-path-completion")
        send(b"exit\r")
        process.wait(timeout=8)
        assert process.returncode == 0, process.returncode
        print(json.dumps({"stages": stages, "exit": process.returncode,
                          "platform": sys.platform, "windows_native": False}))
    finally:
        if process.poll() is None:
            process.terminate()
            try:
                process.wait(timeout=3)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
        os.close(master)


if __name__ == "__main__":
    main()
