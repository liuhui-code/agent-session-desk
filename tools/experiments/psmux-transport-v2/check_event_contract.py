#!/usr/bin/env python3
"""Compile real event payload/credit modules; no socket, native RPC or host API."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    args = parser.parse_args()
    source, out = args.source.resolve() / "src", args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh isolated destination required")
    out.mkdir(parents=True)
    names = ["transport_io_observation", "transport_memory", "capture_text", "wire_record", "transport_identity",
             "transport_scope", "event_payload", "event_slots"]
    hashes = {name: sha(source / (name + ".rs")) for name in names}
    code = "#![allow(dead_code)]\n"
    for name in names:
        code += "#[path=" + json.dumps(str(source / (name + ".rs"))) + "]\nmod " + name + ";\n"
    probe = Path(__file__).with_name("event_contract_probe.rs")
    code += probe.read_text()
    harness = out / "probe.rs"
    harness.write_text(code)
    (out / "sources.json").write_text(json.dumps({"modules": hashes,
        "probe_sha256": sha(probe), "harness_sha256": sha(harness),
        "scope": "actual payload/slots/pool; no network, native RPC or clipboard"}, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", str(harness), "-o", str(out / "probe")], check=True)
    subprocess.run([str(out / "probe")], check=True, timeout=10)
    if any(sha(source / (name + ".rs")) != digest for name, digest in hashes.items()):
        raise ValueError("source changed during probe")


if __name__ == "__main__":
    main()
