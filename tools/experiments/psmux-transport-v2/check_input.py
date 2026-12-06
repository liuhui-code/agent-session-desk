#!/usr/bin/env python3
"""Frozen input schema/assembly/ledger tests; no socket, PTY or host effects."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess

MODULES = ("transport_input_outcome", "transport_mouse_encoding", "transport_copy_schema", "transport_input", "transport_ingress", "transport_bind", "transport_capability",
           "wire_record", "wire_message", "wire_json", "transport_io_observation", "transport_memory", "reply_flow",
           "native_payload", "delivery_ledger", "reply_cell", "reply_payload", "view_slot", "reply_line")


def registry(path):
    found = set()
    for package in path.read_text().split('[[package]]')[1:]:
        if 'source = "registry+' not in package:
            continue
        found.add(tuple(re.search(r'^' + key + r' = "([^\"]+)"$', package, re.M).group(1)
                        for key in ("name", "version", "checksum")))
    return found


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--target-dir", type=Path, required=True)
    args = parser.parse_args()
    source, out = args.source.resolve(), args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh destination required")
    out.mkdir()
    fixed = registry(source / "Cargo.lock")
    manifest = (source / "Cargo.toml").read_text()
    versions = {}
    for name in ("base64", "serde", "serde_json"):
        match = re.search(r'^' + name + r'\s*=\s*(?:\{\s*version\s*=\s*)?"([^\"]+)"', manifest, re.M)
        if not match:
            raise ValueError("fixed dependency declaration missing")
        versions[name] = match.group(1)
        if not any(n == name and v == versions[name] for n, v, _ in fixed):
            raise ValueError("dependency does not match fixed lock")
    cargo = '[package]\nname="asd-input-contract"\nversion="0.0.0"\nedition="2021"\n[dependencies]\n'
    cargo += 'base64="=' + versions["base64"] + '"\n'
    cargo += 'serde={version="=' + versions["serde"] + '",features=["derive"]}\n'
    cargo += 'serde_json="=' + versions["serde_json"] + '"\n'
    cargo += '[lib]\npath="lib.rs"\n'
    (out / "Cargo.toml").write_text(cargo)
    (out / "lib.rs").write_text('#![allow(dead_code)]\n' + ''.join(
        '#[path=' + json.dumps(str(source / "src" / (m + ".rs"))) + ']\nmod ' + m + ';\n'
        for m in MODULES))
    subprocess.run(["cargo", "generate-lockfile", "--offline", "--manifest-path", str(out / "Cargo.toml")],
                   check=True, timeout=60)
    resolved = registry(out / "Cargo.lock")
    if not resolved.issubset(fixed):
        raise ValueError("dependency differs from fixed source lock")
    files = set(MODULES)
    for m in MODULES:
        files.update(re.findall(r'#\[path\s*=\s*"([^\"]+)\.rs"\]', (source / "src" / (m + ".rs")).read_text()))
    inputs = {str(m + ".rs"): hashlib.sha256((source / "src" / (m + ".rs")).read_bytes()).hexdigest()
              for m in sorted(files)}
    (out / "sources.json").write_text(json.dumps({"source_sha256": inputs,
        "registry_dependencies": len(resolved), "all_match_fixed_lock": True,
        "scope": "actual schema/ingress/ledger/payload; synthetic reader only; no native or host"}, indent=2) + "\n")
    result = subprocess.run(["cargo", "test", "--offline", "--locked", "--manifest-path", str(out / "Cargo.toml"),
                             "--target-dir", str(args.target_dir), "--", "--test-threads=1"], timeout=120)
    raise SystemExit(result.returncode)


if __name__ == "__main__":
    main()
