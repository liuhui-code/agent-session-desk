#!/usr/bin/env python3
"""Actual source/credit/pool code plus an explicitly synthetic Shared shell."""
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
             "transport_scope", "event_payload", "event_slots", "event_source"]
    extra = ["event_future", "event_future_tests", "transport_memory_unit",
             "capture_text_tests", "wire_record_tests", "transport_identity_tests",
             "transport_scope_tests", "transport_endpoint_state"]
    hashes = {name: sha(source / (name + ".rs")) for name in names + extra}
    code = "#![allow(dead_code)]\n"
    for name in names:
        code += "#[path=" + json.dumps(str(source / (name + ".rs"))) + "]\nmod " + name + ";\n"
    state = (source / "transport_endpoint_state.rs").read_text()
    transition = state[state.index("    pub fn transition<T>"):state.rfind("\n}")]
    template = Path(__file__).with_name("event_source_contract_probe.rs")
    body = template.read_text()
    marker = "/* INSERT_PRODUCTION_TRANSITION */"
    if body.count(marker) != 1 or "work(&mut state)" not in transition:
        raise ValueError("production transition/template boundary changed")
    code += body.replace(marker, transition)
    harness = out / "probe.rs"
    harness.write_text(code)
    (out / "sources.json").write_text(json.dumps({
        "modules": hashes, "template_sha256": sha(template),
        "transition_sha256": hashlib.sha256(transition.encode()).hexdigest(),
        "harness_sha256": sha(harness),
        "scope": "actual event source/future/slots/payload/pool and extracted transition; "
                 "synthetic Shared shell and trait; no parser/socket/native Main/host",
    }, indent=2) + "\n")
    binary = out / "probe"
    subprocess.run(["rustc", "--edition", "2021", "--test", str(harness), "-o", str(binary)], check=True)
    subprocess.run([str(binary), "--test-threads=1"], check=True, timeout=30)
    if any(sha(source / (name + ".rs")) != digest for name, digest in hashes.items()):
        raise ValueError("source changed during probe")


if __name__ == "__main__":
    main()
