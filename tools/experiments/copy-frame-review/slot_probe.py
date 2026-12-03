#!/usr/bin/env python3
"""Compile exact fixed backend slot functions against its compact module.

Only synthetic JSON is used. Does not open a socket or clipboard.
The extracted MIT source is temporary; origin and hashes are in the result.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile


MAIN = r'''
use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicUsize, Ordering};
struct Counting;
static ALLOCS: AtomicUsize = AtomicUsize::new(0);
static BYTES: AtomicUsize = AtomicUsize::new(0);
unsafe impl GlobalAlloc for Counting {
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        BYTES.fetch_add(layout.size(), Ordering::Relaxed);
        System.alloc(layout)
    }
    unsafe fn dealloc(&self, ptr: *mut u8, layout: Layout) { System.dealloc(ptr, layout); }
    unsafe fn realloc(&self, ptr: *mut u8, old: Layout, n: usize) -> *mut u8 {
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        BYTES.fetch_add(n, Ordering::Relaxed);
        System.realloc(ptr, old, n)
    }
}
#[global_allocator]
static ALLOCATOR: Counting = Counting;
fn counts() -> (usize, usize) { (ALLOCS.load(Ordering::Relaxed), BYTES.load(Ordering::Relaxed)) }
fn frames(clip: bool) -> compact_view::Frames {
    let s = if clip { "{\"layout\":{},\"clipboard_osc52\":\"QUJD\"}" }
            else { "{\"layout\":{}}" };
    compact_view::Frames::new(s, "{}", None, true)
}
fn main() {
    let _a = compact_view::register(9001, true);
    let _b = compact_view::register(9002, true);
    compact_view::first_frame_ready(9001);
    compact_view::first_frame_ready(9002);
    let (atx, arx) = mpsc::channel();
    let (btx, _brx) = mpsc::channel();
    let a = register_frame_channel(9001, atx);
    let b = register_frame_channel(9002, btx);
    push_frame(&frames(true));
    let same_arc = std::sync::Arc::ptr_eq(a.lock().unwrap().as_ref().unwrap(),
                                         b.lock().unwrap().as_ref().unwrap());
    for _ in 0..1000 { push_frame(&frames(false)); }
    let slot = a.lock().unwrap().take().unwrap();
    let wakes = arx.try_iter().count();
    let lost_clip = !slot.contains("clipboard_osc52");
    let payload = format!("{{\"layout\":{{}},\"pad\":\"{}\"}}", "x".repeat(2*1024*1024));
    let over = compact_view::Frames::new(&payload, "{}", None, true);
    push_frame(&over);
    let rejected = a.lock().unwrap().as_ref().unwrap().starts_with("ASD-VIEW-ERROR frame-limit");
    push_frame(&frames(false));
    let lost_reject = !a.lock().unwrap().take().unwrap().starts_with("ASD-VIEW-ERROR");
    println!("{{\"pushes\":1001,\"wake_messages\":{},\"shared_arc\":{},\"clipboard_lost_before_writer\":{},\"oversize_is_error_record\":{},\"error_lost_before_writer\":{}}}",
             wakes, same_arc, lost_clip, rejected, lost_reject);
    assert!(same_arc && lost_clip && rejected && lost_reject && wakes == 1);
    for n in [24_197usize, 120_998] {
        let meta = format!("{{\"layout\":{{}},\"pad\":\"{}\"}}", "x".repeat(n-49));
        let before = counts();
        let f = compact_view::Frames::new(&meta, "{}", None, true);
        let after = counts();
        let frame = f.for_client(true).unwrap();
        let start_clone = counts();
        let clone = f.for_client(true).unwrap();
        let end_clone = counts();
        let start_format = counts();
        // This is exactly the dynamic formatting expression ReplyStream::write_fmt
        // uses before its socket write. No socket/system clipboard in this probe.
        let wire = std::fmt::format(format_args!("{}\n", frame));
        let end_format = counts();
        println!("{{\"wire_bytes\":{},\"compact_build_alloc_or_realloc\":{},\"compact_build_requested_bytes\":{},\"arc_clone_allocs\":{},\"format_send_alloc_or_realloc\":{},\"format_send_requested_bytes\":{}}}",
            wire.len(), after.0-before.0, after.1-before.1, end_clone.0-start_clone.0,
            end_format.0-start_format.0, end_format.1-start_format.1);
        std::hint::black_box((clone, wire));
    }
    deregister_frame_channel(9001);
    deregister_frame_channel(9002);
}
'''


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    types = args.source / "src/types.rs"
    compact = args.source / "src/compact_view.rs"
    source = types.read_text()
    start = source.index("pub type FrameSlot =")
    end = source.index("/// Per-client directive channels", start)
    extracted = source[start:end]
    record = {"product_behavior_modified": False, "origin": "97e9779 compact candidate",
              "source_sha256": {str(p.relative_to(args.source)):
                                hashlib.sha256(p.read_bytes()).hexdigest()
                                for p in (types, compact)},
              "extracted_functions_sha256": hashlib.sha256(extracted.encode()).hexdigest()}
    with tempfile.TemporaryDirectory(prefix="asd-slot-review-") as directory:
        root = Path(directory)
        (root / "compact_view.rs").write_bytes(compact.read_bytes())
        (root / "main.rs").write_text("use std::sync::mpsc;\nmod compact_view;\n" + extracted + MAIN)
        compiled = subprocess.run(["rustc", "--edition=2021", "-A", "dead_code",
                                   str(root / "main.rs"), "-o", str(root / "probe")],
                                  capture_output=True, timeout=30)
        assert compiled.returncode == 0, "isolated source probe compile failed"
        run = subprocess.run([str(root / "probe")], capture_output=True, timeout=10)
        assert run.returncode == 0, "isolated source probe assertions failed"
        values = [json.loads(line) for line in run.stdout.splitlines()]
        record["result"], record["allocation_probes"] = values[0], values[1:]
    args.output.write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps(record))


if __name__ == "__main__":
    main()
