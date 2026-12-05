use super::*;
#[test]
fn queued_input_is_not_written_until_native_writer_passes_its_fence() {
    let tracker = Tracker::new().unwrap();
    let start = tracker
        .begin()
        .expect("reserve native completion before input");
    tracker.queued();
    let (fence, ticket) = tracker.finish(start).unwrap();
    assert_eq!(ticket.try_result(), None);
    assert_eq!(ticket.wait_timeout(Duration::from_millis(1)), None);
    fence.complete();
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Written { queued_items: 1 })
    );
}

#[test]
fn writer_exit_after_queue_acceptance_cannot_leave_a_silent_or_successful_receipt() {
    let tracker = Tracker::new().unwrap();
    let start = tracker.begin().unwrap();
    tracker.queued();
    let (fence, ticket) = tracker.finish(start).unwrap();
    drop(fence); // Receiver/thread ended before reaching this marker.
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Failed {
            stage: Stage::Abandoned,
            kind: ErrorKind::Interrupted
        })
    );
    assert!(matches!(tracker.begin(), Err(Refusal::Closed)));
}

#[test]
fn completion_slots_stay_owned_until_both_native_work_and_consumer_are_done() {
    let tracker = Tracker::new().unwrap();
    let mut pending = Vec::new();
    for _ in 0..MAX_RECEIPTS {
        let start = tracker.begin().unwrap();
        tracker.queued();
        pending.push(tracker.finish(start).unwrap());
    }
    assert!(matches!(tracker.begin(), Err(Refusal::Resource)));
    let (fence, ticket) = pending.pop().unwrap();
    drop(ticket);
    assert!(
        matches!(tracker.begin(), Err(Refusal::Resource)),
        "consumer cancellation released an unfinished native slot"
    );
    fence.complete();
    let spare = tracker.begin().unwrap();
    drop(spare); // No input accepted: safe to abandon this reservation.
    let mut completed = Vec::new();
    for (fence, ticket) in pending {
        fence.complete();
        completed.push(ticket)
    }
    let start = tracker.begin().unwrap();
    let (fence, ticket) = tracker.finish(start).unwrap();
    fence.complete();
    completed.push(ticket);
    assert!(
        matches!(tracker.begin(), Err(Refusal::Resource)),
        "completed but retained receipts were not charged"
    );
    drop(completed);
    assert!(tracker.begin().is_ok());
}

#[test]
fn no_queued_bytes_is_unknown_evidence_not_proof_of_direct_console_delivery() {
    let tracker = Tracker::new().unwrap();
    let (fence, ticket) = tracker.finish(tracker.begin().unwrap()).unwrap();
    fence.complete();
    assert_eq!(ticket.try_result(), Some(Outcome::NoQueuedEvidence));
    tracker.failed(Stage::PipeWrite, ErrorKind::BrokenPipe);
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::NoQueuedEvidence),
        "later failures rewrote a completed operation"
    );
}

#[test]
fn first_native_failure_survives_owner_close_and_later_fence_loss() {
    for complete in [true, false] {
        let tracker = Tracker::new().unwrap();
        let start = tracker.begin().unwrap();
        tracker.queued();
        let (fence, ticket) = tracker.finish(start).unwrap();
        tracker.failed(Stage::PipeWrite, ErrorKind::BrokenPipe);
        tracker.close();
        if complete {
            fence.complete()
        } else {
            drop(fence)
        }
        assert_eq!(
            ticket.try_result(),
            Some(Outcome::Failed {
                stage: Stage::PipeWrite,
                kind: ErrorKind::BrokenPipe
            })
        );
    }
}

#[test]
fn native_fence_wakes_once_without_a_per_input_waiter() {
    use std::sync::atomic::{AtomicUsize, Ordering};
    struct Wake(AtomicUsize);
    impl CompletionWake for Wake {
        fn wake(&self) {
            self.0.fetch_add(1, Ordering::AcqRel);
        }
    }
    let wake = Arc::new(Wake(AtomicUsize::new(0)));
    let tracker = Tracker::new().unwrap();
    let start = tracker.begin().unwrap();
    start.notify(wake.clone());
    tracker.queued();
    let (fence, ticket) = tracker.finish(start).unwrap();
    assert_eq!(ticket.try_result(), None);
    assert_eq!(wake.0.load(Ordering::Acquire), 0);
    fence.complete();
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(wake.0.load(Ordering::Acquire), 1);
}

#[test]
fn receipt_reserved_before_a_gesture_captures_only_its_later_activation_prefix() {
    let tracker = Tracker::new().unwrap();
    let release = tracker.reserve().unwrap();
    let first = tracker.begin().unwrap();
    tracker.queued();
    let (fence, ticket) = tracker.finish(first).unwrap();
    fence.complete();
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Written { queued_items: 1 })
    );
    let release = release.start().unwrap();
    tracker.queued();
    let (fence, ticket) = tracker.finish(release).unwrap();
    fence.complete();
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Written { queued_items: 1 })
    );
}

#[test]
fn all_receipt_slots_can_be_reserved_without_blocking_their_activation() {
    let tracker = Tracker::new().unwrap();
    let mut reserved: Vec<_> = (0..MAX_RECEIPTS)
        .map(|_| tracker.reserve().unwrap())
        .collect();
    assert!(matches!(tracker.begin(), Err(Refusal::Resource)));
    let start = reserved.pop().unwrap().start().unwrap();
    tracker.queued();
    let (fence, ticket) = tracker.finish(start).unwrap();
    fence.complete();
    assert_eq!(
        ticket.try_result(),
        Some(Outcome::Written { queued_items: 1 })
    );
    drop(reserved);
    drop(ticket);
    assert!(tracker.begin().is_ok());
}

#[test]
fn unused_receipt_reservation_drop_sends_nothing_and_closed_tracker_cannot_activate_it() {
    let tracker = Tracker::new().unwrap();
    drop(tracker.reserve().unwrap());
    let release = tracker.reserve().unwrap();
    tracker.close();
    assert!(matches!(release.start(), Err(Refusal::Closed)));
}
