use super::*;

#[test]
fn pending_producer_is_nonblocking_and_does_not_reorder_replies() {
    let gate = Gate::new(MAX_PENDING);
    let allowance = crate::reply_payload::Allowance::new().unwrap();
    let (one, one_rx) = crate::reply_payload::channel(allowance.clone(), None).unwrap();
    let (two, two_rx) = crate::reply_payload::channel(allowance, None).unwrap();
    let mut queue = WriterQueue::new();
    queue
        .push(Pending::new(one_rx, gate.enter().unwrap()))
        .unwrap();
    queue
        .push(Pending::new(two_rx, gate.enter().unwrap()))
        .unwrap();
    two.send("second".to_string()).unwrap();
    assert!(queue.ready().unwrap().is_none()); // Caller can now service latest view.
    one.send("first".to_string()).unwrap();
    let first = queue.ready().unwrap().unwrap();
    assert_eq!(&*first.reply, "first");
    assert_eq!(gate.used.load(Ordering::Acquire), 2); // Credit held through write.
    drop(first);
    let second = queue.ready().unwrap().unwrap();
    assert_eq!(&*second.reply, "second");
    drop(second);
    assert_eq!(gate.used.load(Ordering::Acquire), 0);
}

#[test]
fn paused_consumer_accepts_exactly_budget_and_cancel_releases_every_credit() {
    let gate = Gate::new(MAX_PENDING);
    let allowance = crate::reply_payload::Allowance::new().unwrap();
    let mut queue = WriterQueue::new();
    let mut senders = Vec::new();
    for _ in 0..MAX_PENDING {
        let (sender, receiver) = crate::reply_payload::channel(allowance.clone(), None).unwrap();
        queue
            .push(Pending::new(receiver, request(&gate).unwrap()))
            .unwrap();
        senders.push(sender);
    }
    assert!(request(&gate).is_none());
    assert_eq!(gate.used.load(Ordering::Acquire), MAX_PENDING);
    drop(queue);
    assert_eq!(gate.used.load(Ordering::Acquire), 0);
    assert!(senders.iter().all(|sender| sender.closed()));
}

#[test]
fn producer_timeout_is_not_idle_screen_timeout_and_batch_is_fair() {
    let now = Instant::now();
    let mut queue = WriterQueue::new();
    assert!(queue
        .ready_at(now + Duration::from_secs(86_400))
        .unwrap()
        .is_none());
    let gate = Gate::new(1);
    let (_sender, receiver) =
        crate::reply_payload::channel(crate::reply_payload::Allowance::new().unwrap(), None).unwrap();
    let pending = Pending::new(receiver, gate.enter().unwrap());
    let deadline = pending.started + Duration::from_secs(5);
    queue.push(pending).unwrap();
    assert!(matches!(
        queue.ready_at(deadline),
        Err(Failure::ReplyTimeout)
    ));
    let mut batch = Batch::new();
    for _ in 0..8 {
        assert!(batch.next_at(now));
    }
    assert!(!batch.next_at(now));
    let mut batch = Batch::new();
    assert!(batch.next_at(now));
    assert!(!batch.next_at(now + Duration::from_secs(1)));
}

#[test]
fn reserved_background_admission_leaves_two_foreground_slots_without_expanding_gate() {
    let gate = Gate::new(4);
    let a = gate.enter_reserved(2).unwrap();
    let b = gate.enter_reserved(2).unwrap();
    assert!(gate.enter_reserved(2).is_none());
    let c = gate.enter().unwrap();
    let d = gate.enter().unwrap();
    assert!(gate.enter().is_none());
    drop(a);
    assert!(gate.enter_reserved(2).is_none(), "foreground jobs also count");
    drop((b, c, d));
    assert!(gate.enter_reserved(2).is_some());
    assert!(gate.enter_reserved(4).is_none());
}
