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
