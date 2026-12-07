#!/usr/bin/env python3
"""Exercise prepared transport modules in memory; no PTY/socket/clipboard."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

MODULES = ("transport_encode_queue", "reply_flow", "reply_cell", "reply_payload", "view_work", "compact_view",
           "transport_io_observation", "transport_memory", "capture_text", "snapshot", "snapshot_memory", "frame_json", "frame_text",
           "view_slot", "reply_line", "wire_record", "transport_view", "delivery_ledger",
           "transport_identity", "transport_scope", "native_payload", "input_observation", "input_origin")


def writer_boundary(source):
    """Execute the actual prelude, not a duplicate close-order implementation."""
    text = (source / "src/server/connection.rs").read_text()
    marker = "let mut pending = crate::reply_flow::WriterQueue::new();"
    begin = text.index("loop {", text.index(marker)) + len("loop {")
    end = text.index("// Each iteration drains all three sources", begin)
    prelude = text[begin:end]
    return '''use crate::{input_origin::Origin, reply_flow::Gate, reply_payload::Allowance, view_slot::Slot};
use std::sync::{Arc,Mutex,mpsc};
fn boundary(frame_slot: &Arc<Mutex<Slot>>, mut ws_bg: &mut Vec<u8>,
    input_origin: &Origin, reply_gate_writer: &Arc<Gate>, reply_pool_writer: &Allowance) {
''' + prelude + '''
}
#[test]
fn closed_reader_still_delivers_a_known_reply_refusal() {
    let slot=Arc::new(Mutex::new(Slot::new()));
    let allowance=Allowance::new().unwrap(); assert!(allowance.bind_view(&slot));
    let (tx,_rx)=mpsc::channel();
    let origin=Origin::new(&slot,tx,allowance.clone()).unwrap();
    let gate=Gate::new(0); assert!(gate.enter().is_none());
    origin.close();
    let mut wire=Vec::new(); boundary(&slot,&mut wire,&origin,&gate,&allowance);
    assert_eq!(wire,b"ASD-VIEW-ERROR resource-limit\\n");
}
#[test]
fn closed_reader_preserves_the_earlier_view_reason() {
    let slot=Arc::new(Mutex::new(Slot::new()));
    let allowance=Allowance::new().unwrap(); assert!(allowance.bind_view(&slot));
    let (tx,_rx)=mpsc::channel();
    let origin=Origin::new(&slot,tx,allowance.clone()).unwrap();
    slot.lock().unwrap().offer(crate::view_slot::refusal("ASD-VIEW-ERROR frame-limit"));
    let gate=Gate::new(0); assert!(gate.enter().is_none()); origin.close();
    let mut wire=Vec::new(); boundary(&slot,&mut wire,&origin,&gate,&allowance);
    assert_eq!(wire,b"ASD-VIEW-ERROR frame-limit\\n");
}
#[test]
fn normal_reader_close_does_not_invent_a_refusal() {
    let slot=Arc::new(Mutex::new(Slot::new()));
    let allowance=Allowance::new().unwrap(); assert!(allowance.bind_view(&slot));
    let (tx,_rx)=mpsc::channel();
    let origin=Origin::new(&slot,tx,allowance.clone()).unwrap(); origin.close();
    let mut wire=Vec::new(); boundary(&slot,&mut wire,&origin,&Gate::new(1),&allowance);
    assert!(wire.is_empty());
}
'''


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
        "transport_encode_queue_tests.rs", "reply_flow_tests.rs", "reply_payload_tests.rs", "view_work_tests.rs",
        "transport_memory_unit.rs", "capture_text_tests.rs", "snapshot_tests.rs", "snapshot_memory_tests.rs", "frame_json_tests.rs", "frame_text_tests.rs",
        "view_slot_tests.rs", "reply_line_tests.rs", "wire_record_tests.rs",
        "transport_view_json.rs", "transport_view_validate.rs", "transport_view_tests.rs",
        "delivery_ledger_tests.rs", "transport_identity_tests.rs", "transport_scope_tests.rs",
        "native_payload_tests.rs", "input_observation_tests.rs", "input_origin_tests.rs")]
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
    modules += '#[cfg(test)]\nmod writer_boundary_tests;\n'
    (output / "src/lib.rs").write_text('#![allow(dead_code)]\n' + modules)
    (output / "src/transport_memory_tests.rs").write_bytes(fixture.read_bytes())
    boundary = writer_boundary(source)
    (output / "src/writer_boundary_tests.rs").write_text(boundary)
    record = {"source_sha256": fingerprints,
              "fixture_sha256": hashlib.sha256(fixture.read_bytes()).hexdigest(),
              "writer_connection_sha256": hashlib.sha256((source / "src/server/connection.rs").read_bytes()).hexdigest(),
              "writer_boundary_sha256": hashlib.sha256(boundary.encode()).hexdigest(),
              "raw_terminal_data": False, "native_windows_executed": False}
    (output / "sources.json").write_text(json.dumps(record, indent=2) + "\n")
    subprocess.run(["cargo", "generate-lockfile", "--offline", "--manifest-path", str(output / "Cargo.toml")],
                   check=True, timeout=120)
    result = subprocess.run(["cargo", "test", "--offline", "--locked", "--manifest-path", str(output / "Cargo.toml"),
                             "--target-dir", str(args.target_dir), "--", "--test-threads=1"], timeout=120)
    raise SystemExit(result.returncode)


if __name__ == "__main__":
    main()
