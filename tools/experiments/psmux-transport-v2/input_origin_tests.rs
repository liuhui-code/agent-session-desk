use super::*;
use std::sync::atomic::Ordering;
fn fixture() -> (Origin, Arc<Mutex<Slot>>, mpsc::Receiver<Wake>) {
    let slot = Arc::new(Mutex::new(Slot::new()));
    let allowance = Allowance::new().unwrap();
    assert!(allowance.bind_view(&slot));
    let (tx, rx) = mpsc::channel();
    (Origin::new(&slot, tx, allowance).unwrap(), slot, rx)
}
#[test]
fn native_failure_is_latched_once_on_only_the_origin_even_under_pool_pressure() {
    let (a, slot, rx) = fixture();
    let (b, peer, _) = fixture();
    let before = global().used.load(Ordering::Acquire);
    let all = global()
        .take(crate::transport_memory::LIMIT - before)
        .unwrap();
    a.fail(Failure::Write);
    a.fail(Failure::Queue);
    assert!(slot.lock().unwrap().take().unwrap().as_str() == Failure::Write.record());
    assert!(matches!(rx.try_recv(), Ok(Wake::Frame)));
    assert!(rx.try_recv().is_err());
    assert!(!a.may_execute());
    assert!(b.may_execute());
    assert!(!peer.lock().unwrap().failed());
    drop(all);
}
#[test]
fn normal_close_drains_already_admitted_requests_but_failure_never_reopens() {
    let (a, slot, _) = fixture();
    let admitted = a.admit(100).unwrap();
    a.close();
    assert!(a.admit(100).is_none());
    assert!(a.may_execute());
    drop(slot);
    a.fail(Failure::Write);
    assert!(!a.may_execute());
    drop(admitted);
}
#[test]
fn bounded_ingress_rejects_before_another_box_and_last_origin_releases_its_storage() {
    let before = global().used.load(Ordering::Acquire);
    let (a, slot, rx) = fixture();
    let accepted: Vec<_> = (0..64).map(|_| a.admit(10).unwrap()).collect();
    assert!(a.admit(10).is_none());
    assert!(!a.may_execute());
    assert!(slot.lock().unwrap().failed());
    drop(accepted);
    drop(a);
    drop(slot);
    drop(rx);
    assert_eq!(global().used.load(Ordering::Acquire), before);
}
#[test]
fn expired_input_and_retained_admission_cannot_reopen_or_refund_owner_early() {
    let before = global().used.load(Ordering::Acquire);
    let (a, slot, rx) = fixture();
    let mut admitted = a.admit(100).unwrap();
    admitted.expires = std::time::Instant::now() - std::time::Duration::from_millis(1);
    assert!(!admitted.may_execute());
    assert!(slot.lock().unwrap().take().unwrap().as_str() == Failure::Timeout.record());
    drop(a);
    drop(slot);
    drop(rx);
    assert!(global().used.load(Ordering::Acquire) > before);
    drop(admitted);
    assert_eq!(global().used.load(Ordering::Acquire), before);
}

#[test]
fn shared_view_failure_revokes_queued_work_even_after_the_writer_closes() {
    for observe_before_close in [false, true] {
        let (a, slot, _) = fixture();
        let admitted = a.admit(100).unwrap();
        slot.lock()
            .unwrap()
            .offer(crate::transport_memory::copy("ASD-VIEW-ERROR frame-limit").unwrap());
        if observe_before_close {
            assert!(
                !admitted.may_execute(),
                "queued work ignored a terminal view failure"
            );
        }
        a.close();
        drop(slot);
        assert!(
            !admitted.may_execute(),
            "writer close lost terminal permission revocation"
        );
    }
}
