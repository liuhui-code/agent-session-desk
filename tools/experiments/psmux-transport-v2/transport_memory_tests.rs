// ASD synthetic memory contract: no PTY, sockets, clipboard or user files.
use super::*;

#[test]
fn replies_and_shared_views_cannot_each_claim_a_separate_full_transport_pool() {
    let mut held = Vec::new();
    for _ in 0..reply_flow::MAX_VIEWS {
        let (sender, receiver) = reply_payload::channel(reply_payload::Allowance::new().unwrap(), None).unwrap();
        assert!(sender
            .send("x".repeat(reply_payload::MAX_CLIENT_BYTES - 4096))
            .unwrap());
        held.push(receiver.recv().unwrap());
    }
    let metadata = format!(
        "{{\"layout\":{{}},\"session_name\":\"owned\",\"pad\":\"{}\"}}",
        "x".repeat(64 * 1024)
    );
    let frames = compact_view::Frames::new(&metadata, "{}", None, true);
    let refused = frames.for_client(true).unwrap();
    assert!(
        refused.starts_with("ASD-VIEW-ERROR resource-limit"),
        "a shared view bypassed the almost-full reply pool"
    );
    assert!(refused.len() < 128);
    drop((held, frames, refused));
    let recovered = compact_view::Frames::new(&metadata, "{}", None, true);
    assert!(
        recovered.for_client(true).unwrap().starts_with('{'),
        "released replies did not return the shared allocation budget"
    );
}

#[test]
fn shared_reply_does_not_duplicate_a_screen_and_keeps_its_lease_through_delivery() {
    let before = transport_memory::global()
        .used
        .load(std::sync::atomic::Ordering::Acquire);
    let screen = transport_memory::copy(&"x".repeat(64 * 1024)).unwrap();
    let screen_bytes = transport_memory::global()
        .used
        .load(std::sync::atomic::Ordering::Acquire);
    let (sender, receiver) = reply_payload::channel(reply_payload::Allowance::new().unwrap(), None).unwrap();
    assert!(sender.send_shared(screen.clone()).unwrap());
    let queued = transport_memory::global()
        .used
        .load(std::sync::atomic::Ordering::Acquire);
    assert!(queued > screen_bytes);
    assert!(
        queued - screen_bytes < 1024,
        "reply duplicated the 64KiB screen payload"
    );
    drop(screen);
    let reply = receiver.recv().unwrap();
    assert_eq!(reply.len(), 64 * 1024);
    assert_eq!(
        transport_memory::global()
            .used
            .load(std::sync::atomic::Ordering::Acquire),
        queued
    );
    drop(reply);
    // Empty descriptors remain live until their actual owners exit.
    drop((sender, receiver));
    assert_eq!(
        transport_memory::global()
            .used
            .load(std::sync::atomic::Ordering::Acquire),
        before
    );
}
