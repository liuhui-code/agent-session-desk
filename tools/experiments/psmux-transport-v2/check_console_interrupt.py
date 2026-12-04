#!/usr/bin/env python3
"""Exact original/observed router with inert Win32 and process-snapshot APIs."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess

HERE = Path(__file__).resolve().parent


def extract(source):
    text = (source / "src/platform.rs").read_text()
    start = text.index("    pub fn send_ctrl_c_event(child_pid: u32, reattach: bool) -> bool {")
    fragment = text[start:text.index("    /// Send a genuine CTRL_BREAK_EVENT", start)]
    return re.sub(r'#\[link\(name = "kernel32"\)\]\s*extern "system" \{.*?\n\s*\}',
                  "", fragment, flags=re.S)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("source", "baseline", "destination"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    source, baseline, out = args.source.resolve(), args.baseline.resolve(), args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh isolated destination required")
    fixture = HERE / "console_interrupt_probe.rs"
    stubs, tests = fixture.read_text().split("// CHECK_ROUTER_TESTS", 1)
    notice = "".join("// " + line + "\n" for line in (source / "LICENSE").read_text().splitlines())
    text = notice + stubs
    text += "\n#[path=" + json.dumps(str(source / "src/native_interrupt.rs")) + "] mod native_interrupt;\n"
    text += "mod baseline {use super::*;\n" + extract(baseline) + "\n}\n" + extract(source) + tests
    out.mkdir()
    (out / "main.rs").write_text(text)
    inputs = {name: hashlib.sha256((source / name).read_bytes()).hexdigest()
              for name in ("src/platform.rs", "src/native_interrupt.rs", "LICENSE")}
    (out / "sources.json").write_text(json.dumps({"source_sha256": inputs,
        "baseline_platform_sha256": hashlib.sha256((baseline / "src/platform.rs").read_bytes()).hexdigest(),
        "fixture_sha256": hashlib.sha256(fixture.read_bytes()).hexdigest(),
        "scope": "exact original/observed helper; inert Win32 and process-snapshot substitutes; no real OS signals, modes or PID proof",
        "raw_user_data": False}, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", "--test", str(out / "main.rs"), "-o", str(out / "check")],
                   check=True, timeout=60)
    subprocess.run([str(out / "check"), "--test-threads=1"], check=True, timeout=60)


if __name__ == "__main__":
    main()
