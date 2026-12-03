#!/usr/bin/env python3
"""Test exact candidate slot delivery/cleanup, synthetic memory only, no PTY."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

TEST = r'''
#[test]
fn slot_terminal_failure_survives_later_good_snapshots_and_stays_sealed() {
    let _registration = compact_view::register(7002, true);
    compact_view::first_frame_ready(7002);
    let (tx, rx) = std::sync::mpsc::channel();
    let slot = register_frame_channel(7002, tx);
    let good = |status: &str| compact_view::Frames::new(
        &format!("{{\"layout\":{{}},\"session_name\":\"owned\",\"status_message\":\"{status}\"}}"),
        "{}", None, true);
    push_frame(&good("one"));
    push_frame(&compact_view::Frames::resource_refusal());
    push_frame(&good("two"));
    let pending = slot.lock().unwrap().take().unwrap();
    assert_eq!(pending.as_str(), "ASD-VIEW-ERROR resource-limit",
        "terminal failure was replaced by a later good frame");
    assert_eq!(rx.try_iter().count(), 1, "full-slot replacements must not add wakes");
    push_frame(&good("three"));
    assert!(slot.lock().unwrap().take().is_none(), "failed slot reopened after drain");
    assert_eq!(rx.try_iter().count(), 0, "sealed slot must not wake again");
    deregister_frame_channel(7002);
}

#[test]
fn slot_legacy_refusal_does_not_seal_a_healthy_compact_peer() {
    let _legacy = compact_view::register(7003, false);
    let _compact = compact_view::register(7004, true);
    compact_view::first_frame_ready(7004);
    let (ltx, lrx) = std::sync::mpsc::channel();
    let (ctx, crx) = std::sync::mpsc::channel();
    let old = register_frame_channel(7003, ltx);
    let new = register_frame_channel(7004, ctx);
    let frames = |n: usize| compact_view::Frames::new(
        &format!("{{\"layout\":{{}},\"session_name\":\"owned\",\"status_message\":\"{n}\"}}"),
        "{}", Some("{}"), true);
    push_frame(&frames(0).with_legacy_refusal(true));
    for n in 1..1001 { push_frame(&frames(n)); }
    assert_eq!(lrx.try_iter().count(), 1);
    assert_eq!(crx.try_iter().count(), 1);
    assert_eq!(old.lock().unwrap().take().unwrap().as_str(), "ASD-VIEW-ERROR resource-limit");
    assert!(new.lock().unwrap().take().unwrap().as_str().contains("\"1000\""));
    deregister_frame_channel(7003);
    push_frame(&frames(1001));
    assert!(new.lock().unwrap().take().unwrap().as_str().contains("\"1001\""));
    deregister_frame_channel(7004);
    assert!(!has_frame_receivers());
    assert!(view_work::stats().contains("view-clients=0"));
}

#[test]
fn pruning_poisoned_slot_releases_the_last_view_cache() {
    let _registration = compact_view::register(7001, true);
    compact_view::first_frame_ready(7001);
    let (tx, _rx) = std::sync::mpsc::channel();
    let slot = register_frame_channel(7001, tx);
    let parser = std::sync::Arc::new(std::sync::Mutex::new(vt100::Parser::new(3, 8, 0)));
    let key = view_work::Key::new(&parser, 0, 3, 8);
    view_work::remember(key, "[]");
    assert!(view_work::stats().contains("cached-bytes=2"));
    let old_hook = std::panic::take_hook();
    std::panic::set_hook(Box::new(|_| {}));
    assert!(std::panic::catch_unwind(|| {
        let _guard = slot.lock().unwrap();
        panic!("synthetic owned mutex poison");
    }).is_err());
    std::panic::set_hook(old_hook);
    let frames = compact_view::Frames::new("{\"layout\":{},\"session_name\":\"owned\"}", "{}", None, true);
    push_frame(&frames);
    assert!(!has_frame_receivers());
    assert!(view_work::stats().contains("view-clients=0"), "{}", view_work::stats());
    assert!(view_work::stats().contains("cached-bytes=0"), "{}", view_work::stats());
    deregister_frame_channel(7001); // Idempotent late guard cleanup.
    assert!(view_work::stats().contains("view-clients=0"));
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--target-dir", type=Path, required=True)
    args = parser.parse_args()
    root, output = args.source.resolve(), args.destination.resolve()
    if output.exists() or output.is_symlink():
        parser.error("fresh isolated destination required")
    text = (root / "src/types.rs").read_text()
    start = text.index("pub type FrameSlot =")
    extracted = text[start:text.index("/// Per-client directive channels", start)]
    output.mkdir(parents=True)
    # JSON quoting is valid TOML for these explicit absolute paths; no shell interpolation.
    manifest = '[package]\nname="asd-slot-cleanup"\nversion="0.0.0"\nedition="2021"\n'
    manifest += '[dependencies]\nserde={version="=1.0.229",features=["derive"]}\nserde_json="=1.0.151"\n'
    manifest += 'vt100={package="vt100-psmux",path=' + json.dumps(str(root / "crates/vt100-psmux")) + '}\n'
    (output / "Cargo.toml").write_text(manifest)
    (output / "src").mkdir()
    names = ["compact_view.rs", "view_work.rs", "reply_flow.rs", "reply_payload.rs", "transport_memory.rs"]
    # Earlier fixed sources have the Option slot, so the same regression can
    # demonstrate RED without importing an implementation that did not exist.
    if (root / "src/view_slot.rs").exists():
        names += ["view_slot.rs", "reply_line.rs"]
    modules = ''.join('#[path=' + json.dumps(str(root / "src" / name)) + ']\nmod ' + name[:-3] + ';\n'
                      for name in names)
    (output / "src/lib.rs").write_text('#![allow(dead_code)]\nuse std::sync::mpsc;\n' + modules + extracted + TEST)
    record = {"extracted_functions_sha256": hashlib.sha256(extracted.encode()).hexdigest(),
              "source_sha256": {name: hashlib.sha256((root / name).read_bytes()).hexdigest()
                                for name in ["src/types.rs"] + ["src/" + n for n in names]},
              "raw_terminal_data": False, "native_windows_executed": False}
    (output / "sources.json").write_text(json.dumps(record, indent=2) + "\n")
    run = subprocess.run(["cargo", "test", "--offline", "--manifest-path", str(output / "Cargo.toml"),
                          "--target-dir", str(args.target_dir), "slot_", "--", "--test-threads=1"], timeout=120)
    raise SystemExit(run.returncode)


if __name__ == "__main__":
    main()
