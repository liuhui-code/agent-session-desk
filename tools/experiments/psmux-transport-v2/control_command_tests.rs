use super::*;
use std::sync::atomic::Ordering;
#[test]
fn late_format_failure_cannot_reclassify_a_different_command_or_hide_its_error() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let scope = Scope::enter(&client, 32).unwrap();
    let (tx, rx) = mpsc::channel();
    assert!(scope.next_command());
    send(&tx, CtrlReq::FocusPane(1)).unwrap();
    let old = rx.recv().unwrap();
    assert!(scope.next_command());
    send(&tx, CtrlReq::FocusPane(2)).unwrap();
    let next = rx.recv().unwrap();
    let (_, old_guard) = unpack(old).unwrap();
    format_failed();
    assert!(!current_format_failed(), "old result poisoned the next command");
    let (_, next_guard) = unpack(next).unwrap();
    format_failed();
    assert!(current_format_failed());
    drop(next_guard);
    format_failed(); // Late older result cannot overwrite a newer real error.
    assert!(current_format_failed());
    drop(old_guard);
    assert!(scope.next_command());
    assert!(!current_format_failed());
}
#[test]
fn late_main_request_retains_parse_and_request_memory_after_scope_exit() {
    let before = global().used.load(Ordering::Acquire);
    let (client, receiver) = crate::control_queue::channel(None).unwrap();
    let admitted = global().used.load(Ordering::Acquire);
    let (tx, rx) = mpsc::channel();
    {
        let scope = Scope::enter(&client, 100).unwrap();
        assert!(scope.alias(10));
        send(&tx, CtrlReq::FocusPane(7)).unwrap();
    }
    assert!(global().used.load(Ordering::Acquire) >= admitted + 110 * PARSE_BYTES_PER_INPUT_BYTE);
    let (req, guard) = unpack(rx.recv().unwrap()).unwrap();
    assert!(matches!(req, CtrlReq::FocusPane(7)));
    assert!(guard.is_some());
    drop(guard);
    assert_eq!(global().used.load(Ordering::Acquire), admitted);
    drop((client, receiver));
    assert_eq!(global().used.load(Ordering::Acquire), before);
}
#[test]
fn saturated_control_batch_closes_only_its_client_and_never_dispatches_prefix() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let (other, _other_receiver) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = mpsc::channel();
    let _scope = Scope::enter(&client, 256).unwrap();
    for n in 0..64 {
        send(&tx, CtrlReq::FocusPane(n)).unwrap();
    }
    assert!(send(&tx, CtrlReq::FocusPane(64)).is_err());
    assert!(client.closed());
    assert!(!other.closed());
    for _ in 0..64 {
        assert!(unpack(rx.recv().unwrap()).is_none());
    }
    assert!(rx.try_recv().is_err());
}
#[test]
fn original_noncontrol_sender_is_unchanged_and_nested_scope_restores_owner() {
    let (tx, rx) = mpsc::channel();
    send(&tx, CtrlReq::FocusPane(1)).unwrap();
    assert!(matches!(rx.recv().unwrap(), CtrlReq::FocusPane(1)));
    let (outer, _r1) = crate::control_queue::channel(None).unwrap();
    let (inner, _r2) = crate::control_queue::channel(None).unwrap();
    let _scope = Scope::enter(&outer, 12).unwrap();
    {
        let _inner_scope = Scope::enter(&inner, 12).unwrap();
        assert!(!_inner_scope.alias(crate::control_line::LIMIT + 1));
    }
    send(&tx, CtrlReq::FocusPane(2)).unwrap();
    assert!(unpack(rx.recv().unwrap()).is_some());
    assert!(!outer.closed());
}
#[test]
fn pending_limit_is_per_client_across_different_parse_batches() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = mpsc::channel();
    for n in 0..64 {
        let _scope = Scope::enter(&client, 10).unwrap();
        send(&tx, CtrlReq::FocusPane(n)).unwrap();
    }
    let _scope = Scope::enter(&client, 10).unwrap();
    assert!(send(&tx, CtrlReq::FocusPane(64)).is_err());
    for _ in 0..64 {
        assert!(unpack(rx.recv().unwrap()).is_none());
    }
}
#[test]
fn expired_queued_command_is_never_dispatched_or_replayed() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = mpsc::channel();
    let scope = Scope::enter(&client, 10).unwrap();
    send(&tx, CtrlReq::FocusPane(8)).unwrap();
    let request = rx.recv().unwrap();
    assert!(matches!(peek(&request), CtrlReq::FocusPane(8)));
    assert!(unpack_at(request, scope.owner.expires).is_none());
    assert!(client.closed());
    assert!(rx.try_recv().is_err());
}
#[test]
fn normal_peer_finish_drains_accepted_whole_commands_after_reader_scope_exit() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = mpsc::channel();
    {
        let _scope = Scope::enter(&client, 20).unwrap();
        send(&tx, CtrlReq::FocusPane(1)).unwrap();
        send(&tx, CtrlReq::FocusPane(2)).unwrap();
    }
    client.finish();
    assert!(client.closed());
    for id in [1, 2] {
        let (request, guard) =
            unpack(rx.recv().unwrap()).expect("normal EOF cancelled an accepted whole command");
        assert!(matches!(request, CtrlReq::FocusPane(n) if n == id));
        drop(guard);
    }
    assert!(rx.try_recv().is_err());
}
#[test]
fn missing_main_refuses_the_owner_without_a_successful_handoff() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = mpsc::channel();
    drop(rx);
    let _scope = Scope::enter(&client, 20).unwrap();
    assert!(send(&tx, CtrlReq::FocusPane(1)).is_err());
    assert!(client.closed());
    assert!(client.failed());
}

#[test]
fn detached_owner_moves_to_worker_without_refund_or_losing_generation() {
    let (client, _receiver) = crate::control_queue::channel(None).unwrap();
    let scope = Scope::enter(&client, 32).unwrap();
    let (tx, rx) = mpsc::channel();
    send(&tx, CtrlReq::FocusPane(1)).unwrap();
    let (_, guard) = unpack(rx.recv().unwrap()).unwrap();
    let held = global().used.load(Ordering::Acquire);
    let detached = guard.unwrap().detach();
    assert!(!main_owned());
    assert_eq!(global().used.load(Ordering::Acquire), held);
    let witness = detached.witness();
    std::thread::spawn(move || {
        assert!(!main_owned());
        let guard = detached.enter();
        assert!(main_owned());
        format_failed();
        drop(guard);
        assert!(!main_owned());
    }).join().unwrap();
    assert!(current_format_failed());
    assert!(witness.valid());
    assert!(scope.next_command());
    assert!(!current_format_failed());
    client.close();
    assert!(!witness.valid());
}
