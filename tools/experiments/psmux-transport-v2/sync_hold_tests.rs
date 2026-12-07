// ASD original MIT. Production helper bytes, no PTY/host or Agent claims.
use super::*;
#[test]
fn asd_sync_empty_outputs_do_not_own_growing_held_copies() {
    let mut gate=SyncGate::new();let now=Instant::now();
    assert!(gate.feed(SYNC_BEGIN.to_vec(),now,false).is_empty());
    let chunk=vec![b'x';16*1024];let mut empty_capacity=0usize;
    let rounds=SYNC_MAX_HELD/chunk.len()-1;
    for _ in 0..rounds {
        let output=gate.feed(chunk.clone(),now,false);
        assert!(output.is_empty());empty_capacity+=output.capacity();
    }
    let held=gate.take_all();
    assert_eq!(held.len(),SYNC_BEGIN.len()+rounds*chunk.len());
    assert!(held.starts_with(SYNC_BEGIN));
    assert!(held[SYNC_BEGIN.len()..].iter().all(|byte| *byte==b'x'));
    eprintln!("input_bytes={} chunks={} empty_result_capacity_sum={} max_allowed={}",held.len(),rounds,empty_capacity,4*SYNC_MAX_HELD);
    assert!(empty_capacity<=4*SYNC_MAX_HELD,"empty results repeatedly own held-buffer capacity");
}
#[test]
fn asd_sync_all_byte_splits_preserve_prefix_frames_unicode_links_and_tail() {
    let mut bytes=b"prefix\x1b[?2026h".to_vec();
    bytes.extend_from_slice("界🐈\x1b]8;;file:///C:/public.md\x1b\\label\x1b]8;;\x1b\\".as_bytes());
    bytes.extend_from_slice(b"\x1b[?2026ltail\x1b[?2026hsecond\x1b[?2026lend");
    let now=Instant::now();
    for split in 0..=bytes.len() {
        let mut gate=SyncGate::new();
        let mut output=gate.feed(bytes[..split].to_vec(),now,false);
        output.extend_from_slice(&gate.feed(bytes[split..].to_vec(),now,false));
        output.extend_from_slice(&gate.take_all());assert_eq!(output,bytes,"byte split {split}");
    }
}
#[test]
fn asd_sync_query_timeout_eof_and_size_keep_original_release_contract() {
    let now=Instant::now();let mut gate=SyncGate::new();
    let input=[SYNC_BEGIN,b"body"].concat();assert!(gate.feed(input.clone(),now,false).is_empty());
    assert_eq!(gate.feed(b"\x1b[6n".to_vec(),now,true),[input.clone(),b"\x1b[6n".to_vec()].concat());
    assert!(gate.is_open());assert_eq!(gate.feed(b"tail".to_vec(),now+SYNC_TIMEOUT,false),b"tail");assert!(!gate.is_open());
    assert!(gate.feed(input.clone(),now,false).is_empty());assert_eq!(gate.take_all(),input);assert!(!gate.is_open());
    assert!(gate.feed(SYNC_BEGIN.to_vec(),now,false).is_empty());
    let large=vec![b'x';SYNC_MAX_HELD];
    let output=gate.feed(large,now,false);assert_eq!(output.len(),SYNC_BEGIN.len()+SYNC_MAX_HELD);
    assert!(output.starts_with(SYNC_BEGIN));assert!(!gate.is_open());
}
