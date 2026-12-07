use super::*;
use std::sync::{
    atomic::{AtomicBool, Ordering},
    Arc,
};
#[test]
fn preauth_record_requires_boundary_and_does_not_read_unbounded_input() {
    let mut text = String::new();
    let mut input = std::io::Cursor::new(vec![b'x'; 10000]);
    assert!(initial(&mut input, &mut text, 256).is_err());
    assert_eq!(input.position(), 257);
    assert!(initial(&mut std::io::Cursor::new(b"AUTH public"), &mut text, 256).is_err());
    assert!(initial(
        &mut std::io::Cursor::new(b"AUTH public\nrest\n"),
        &mut text,
        256
    )
    .is_ok());
    assert_eq!(text, "AUTH public\n");
}
#[test]
fn original_reader_stack_stays_paid_until_native_thread_join() {
    let before = global().used.load(Ordering::Acquire);
    let mut readers = Readers::new().unwrap();
    let admitted = global().used.load(Ordering::Acquire);
    let release = Arc::new(AtomicBool::new(false));
    let worker = release.clone();
    assert!(readers.spawn(move || {
        while !worker.load(Ordering::Acquire) {
            std::thread::yield_now();
        }
    }));
    assert!(
        global().used.load(Ordering::Acquire)
            >= admitted + crate::transport_worker_memory::READER_STACK
    );
    readers.reap();
    assert_eq!(readers.workers.len(), 1);
    release.store(true, Ordering::Release);
    while !readers.workers[0].thread.is_finished() {
        std::thread::yield_now();
    }
    // Still paid even though the closure has finished; only join releases it.
    assert!(global().used.load(Ordering::Acquire) > admitted);
    readers.reap();
    assert_eq!(global().used.load(Ordering::Acquire), admitted);
    drop(readers);
    assert_eq!(global().used.load(Ordering::Acquire), before);
}
#[test]
fn exhausted_pool_never_starts_an_unpaid_reader() {
    let mut readers = Readers::new().unwrap();
    let used = global().used.load(Ordering::Acquire);
    let pressure = global()
        .take(crate::transport_memory::LIMIT - used)
        .unwrap();
    let called = Arc::new(AtomicBool::new(false));
    let copy = called.clone();
    assert!(!readers.spawn(move || {
        copy.store(true, Ordering::Release);
    }));
    assert!(!called.load(Ordering::Acquire));
    assert!(readers.workers.is_empty());
    drop(pressure);
}
#[test]
fn legacy_projection_accepts_native_hex_size_and_refuses_partial_prefix() {
    let mut state = None;
    let mut line = String::new();
    let mut bytes = vec![b'x'; 64 * 1024 * 3];
    bytes.push(b'\n');
    let size = legacy(&mut state, &mut std::io::Cursor::new(bytes), &mut line).unwrap();
    assert_eq!(size, 64 * 1024 * 3 + 1);
    assert!(state.is_some());
    line.clear();
    assert!(legacy(
        &mut state,
        &mut std::io::Cursor::new(b"send-keys destructive"),
        &mut line
    )
    .is_err());
    assert!(line.is_empty());
}
