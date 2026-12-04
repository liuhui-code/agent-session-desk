#!/usr/bin/env python3
"""Exercise prepared transport modules in memory; no PTY/socket/clipboard."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

MODULES = ("reply_flow", "reply_payload", "view_work", "compact_view",
           "transport_memory", "capture_text", "snapshot", "snapshot_memory", "frame_json", "frame_text",
           "view_slot", "reply_line", "wire_record", "transport_view", "delivery_ledger",
           "transport_identity", "transport_scope", "native_payload")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--target-dir", type=Path, required=True)
    args = parser.parse_args()
    source, output = args.source.resolve(), args.destination.resolve()
    if output.exists() or output.is_symlink():
        parser.error("fresh isolated destination required")
    fixture = Path(__file__).with_name("transport_memory_tests.rs")
    files = [source / "src" / (name + ".rs") for name in MODULES]
    files += [source / "src" / name for name in (
        "reply_flow_tests.rs", "reply_payload_tests.rs", "view_work_tests.rs",
        "transport_memory_unit.rs", "capture_text_tests.rs", "snapshot_tests.rs", "snapshot_memory_tests.rs", "frame_json_tests.rs", "frame_text_tests.rs",
        "view_slot_tests.rs", "reply_line_tests.rs", "wire_record_tests.rs",
        "transport_view_json.rs", "transport_view_validate.rs", "transport_view_tests.rs",
        "delivery_ledger_tests.rs", "transport_identity_tests.rs", "transport_scope_tests.rs",
        "native_payload_tests.rs")]
    fingerprints = {p.relative_to(source).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
                    for p in files}
    output.mkdir(parents=True)
    (output / "src").mkdir()
    manifest = '[package]\nname="asd-transport-memory"\nversion="0.0.0"\nedition="2021"\n'
    manifest += '[dependencies]\nserde={version="=1.0.229",features=["derive"]}\nserde_json="=1.0.151"\n'
    manifest += 'vt100={package="vt100-psmux",path=' + json.dumps(str(source / "crates/vt100-psmux")) + '}\n'
    manifest += '[target.\'cfg(windows)\'.dependencies]\nwindows-sys={version="=0.61.2",features=["Win32_Foundation","Win32_Security_Cryptography"]}\n'
    (output / "Cargo.toml").write_text(manifest)
    modules = ''.join('#[path=' + json.dumps(str(source / "src" / (name + ".rs"))) + ']\nmod ' + name + ';\n'
                      for name in MODULES)
    modules += '#[cfg(test)]\nmod transport_memory_tests;\n'
    (output / "src/lib.rs").write_text('#![allow(dead_code)]\n' + modules)
    (output / "src/transport_memory_tests.rs").write_bytes(fixture.read_bytes())
    record = {"source_sha256": fingerprints,
              "fixture_sha256": hashlib.sha256(fixture.read_bytes()).hexdigest(),
              "raw_terminal_data": False, "native_windows_executed": False}
    (output / "sources.json").write_text(json.dumps(record, indent=2) + "\n")
    subprocess.run(["cargo", "generate-lockfile", "--offline", "--manifest-path", str(output / "Cargo.toml")],
                   check=True, timeout=120)
    result = subprocess.run(["cargo", "test", "--offline", "--locked", "--manifest-path", str(output / "Cargo.toml"),
                             "--target-dir", str(args.target_dir), "--", "--test-threads=1"], timeout=120)
    raise SystemExit(result.returncode)


if __name__ == "__main__":
    main()
