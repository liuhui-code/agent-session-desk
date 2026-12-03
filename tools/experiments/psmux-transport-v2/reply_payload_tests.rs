use super::*;
use std::time::Duration;

#[test]
fn queued_and_delivered_bytes_stay_charged_until_writer_finishes() {
    let allowance = Allowance::with_limits(1024, 1024);
    let (sender, receiver) = channel(allowance.clone(), None);
    assert!(sender.send("owned synthetic view".to_string()).unwrap());
    let charged = allowance.local.used.load(Ordering::Acquire);
    assert!(charged > 0);
    let message = receiver.recv_timeout(Duration::from_millis(10)).unwrap();
    assert_eq!(allowance.local.used.load(Ordering::Acquire), charged);
    assert_eq!(&*message, "owned synthetic view");
    drop(message);
    assert_eq!(allowance.local.used.load(Ordering::Acquire), 0);
}

#[test]
fn capacity_refusal_is_complete_static_error_and_does_not_retain_payload() {
    let allowance = Allowance::with_limits(128, 256);
    let (sender, receiver) = channel(allowance.clone(), None);
    let mut text = String::with_capacity(1024);
    text.push_str("short visible value");
    assert!(!sender.send(text).unwrap()); // Charge capacity, not just current len.
    let reply = receiver.recv_timeout(Duration::from_millis(10)).unwrap();
    assert!(reply.failed());
    assert_eq!(&*reply, RESOURCE_ERROR);
    assert!(allowance.failed());
    assert_eq!(allowance.local.used.load(Ordering::Acquire), 0);
    assert_eq!(allowance.global.used.load(Ordering::Acquire), 0);
}

#[test]
fn cancelled_receiver_rejects_work_and_a_request_cannot_send_twice() {
    let allowance = Allowance::with_limits(1024, 1024);
    let (sender, receiver) = channel(allowance.clone(), None);
    drop(receiver);
    assert!(sender.closed());
    assert!(sender.send("not queued".to_string()).is_err());
    assert_eq!(allowance.local.used.load(Ordering::Acquire), 0);
    let (sender, receiver) = channel(allowance.clone(), None);
    assert!(sender.send("one".to_string()).unwrap());
    assert!(sender.send("two".to_string()).is_err());
    drop(receiver);
    assert_eq!(allowance.local.used.load(Ordering::Acquire), 0);
}

#[test]
fn one_full_client_does_not_consume_the_other_clients_share() {
    let shared = Bytes::new(2048);
    let make = || Allowance {
        local: Bytes::new(1024),
        global: Arc::clone(&shared),
        failed: Arc::new(AtomicBool::new(false)),
        terminal: Arc::new(OnceLock::new()),
    };
    let slow = make();
    let fast = make();
    let (one, held) = channel(slow.clone(), None);
    assert!(one.send("x".repeat(512)).unwrap());
    let (two, refused) = channel(slow.clone(), None);
    assert!(!two.send("x".repeat(512)).unwrap());
    let (peer, delivered) = channel(fast.clone(), None);
    assert!(peer.send("x".repeat(512)).unwrap());
    assert!(slow.failed());
    assert!(!fast.failed());
    assert!(shared.used.load(Ordering::Acquire) <= 2048);
    drop((held, refused, delivered));
    assert_eq!(shared.used.load(Ordering::Acquire), 0);
}

#[test]
fn a_terminal_reply_and_push_share_one_reason_and_stop_later_capture() {
    let allowance = Allowance::with_limits(4096, 4096);
    let slot = Arc::new(Mutex::new(crate::view_slot::Slot::new()));
    assert!(allowance.bind_view(&slot));
    assert!(
        !allowance.bind_view(&slot),
        "a pool cannot be rebound to another view"
    );
    let (sender, receiver) = channel(allowance.clone(), None);
    let first = "ASD-VIEW-ERROR frame-limit 2097153 2097152";
    assert!(sender
        .send_shared(crate::transport_memory::copy(first).unwrap())
        .unwrap());
    let reply = receiver.recv().unwrap();
    assert!(
        !reply.failed(),
        "frame-limit must not masquerade as allocation refusal"
    );
    assert!(reply.terminal());
    assert!(sender.closed(), "sealed view accepted a later pure capture");
    assert!(!slot
        .lock()
        .unwrap()
        .offer(crate::transport_memory::resource_error()));
    let mut wire = Vec::new();
    crate::view_slot::reject(&slot, &mut wire, "ASD-VIEW-ERROR reply-timeout").unwrap();
    assert_eq!(wire, format!("{first}\n").as_bytes());
    crate::view_slot::reject(&slot, &mut wire, "ASD-VIEW-ERROR reply-ended").unwrap();
    assert_eq!(wire, format!("{first}\n").as_bytes());
    let (late, _rx) = channel(allowance, None);
    assert!(late.send("must not be captured".to_string()).is_err());
    drop(slot);
    assert!(
        late.allowance.terminal_slot().is_none(),
        "allowance retained a view owner cycle"
    );
    assert!(
        late.closed(),
        "lost bound owner reopened capture permission"
    );
}

#[test]
fn a_prior_push_failure_rejects_the_reply_without_changing_its_cause() {
    let allowance = Allowance::with_limits(4096, 4096);
    let slot = Arc::new(Mutex::new(crate::view_slot::Slot::new()));
    assert!(allowance.bind_view(&slot));
    slot.lock()
        .unwrap()
        .offer(crate::view_slot::refusal("ASD-VIEW-ERROR invalid-frame"));
    let (sender, _rx) = channel(allowance, None);
    assert!(sender
        .send("ASD-VIEW-ERROR resource-limit".to_string())
        .is_err());
    let mut wire = Vec::new();
    crate::view_slot::reject(&slot, &mut wire, RESOURCE_ERROR).unwrap();
    assert_eq!(wire, b"ASD-VIEW-ERROR invalid-frame\n");
}
