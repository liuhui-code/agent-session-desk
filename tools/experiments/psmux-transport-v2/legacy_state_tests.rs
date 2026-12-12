// ASD original MIT. Original reply/CONTROL owners; no sockets or user state.
fn asd_legacy_state_reply() -> (crate::reply_payload::Sender, crate::reply_payload::Receiver) {
    crate::reply_payload::channel(crate::reply_payload::Allowance::new().unwrap(), None).unwrap()
}
fn asd_legacy_state_next(tx: &std::sync::mpsc::Sender<crate::types::CtrlReq>, rx: &std::sync::mpsc::Receiver<crate::types::CtrlReq>) -> crate::types::CtrlReq {
    crate::legacy_state::dispatch_at(tx, std::time::Instant::now() + std::time::Duration::from_millis(20));
    rx.try_recv().unwrap()
}
fn asd_legacy_state_unpack(req: crate::types::CtrlReq, app: &crate::types::AppState) -> (crate::reply_payload::Sender, u64, std::time::Instant, crate::legacy_state::Meta) {
    let (req, values, owner, meta) = crate::legacy_state::restore(req, app).unwrap();
    assert!(values.is_none()); assert!(owner.is_none());
    let crate::types::CtrlReq::Targeted(target, inner) = req else { panic!("original target missing") };
    assert!(target.win_is_id && target.pane_is_id);
    let crate::types::CtrlReq::DumpState(reply, allow, client, started) = *inner else { panic!("pure capture missing") };
    assert!(!allow, "a pending first frame became NC-eligible");
    (reply, client, started, meta.unwrap())
}
#[test]
fn asd_legacy_state_retry_preserves_acceptance_deadline_and_first_frame_request() {
    use std::time::{Instant, Duration};
    crate::legacy_state::clear_tests();
    let f = AsdEncodingFixture::new(); let (reply, result) = asd_legacy_state_reply();
    let started = Instant::now(); let (tx, rx) = std::sync::mpsc::channel();
    crate::legacy_state::defer(&f.app, reply, false, 1, started, None, None, None);
    assert!(result.try_recv().is_err());
    let (reply, client, observed, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
    assert_eq!(observed, started); assert_eq!(client, 1);
    crate::legacy_state::defer(&f.app, reply, false, client, Instant::now(), Some(meta), None, None);
    crate::legacy_state::dispatch_at(&tx, started + Duration::from_secs(4));
    assert!(rx.try_recv().is_err());
    let failure = result.try_recv().unwrap();
    assert_eq!(&*failure, "ASD-VIEW-ERROR reply-timeout");
    assert_eq!(failure.failure_message(), Some("ERROR: terminal reply wait expired"));
    crate::legacy_state::clear_tests();
}
#[test]
fn asd_legacy_state_deleted_replaced_or_other_session_cannot_capture_new_target() {
    for kind in 0..3 {
        crate::legacy_state::clear_tests();
        let mut f = AsdEncodingFixture::new(); let (reply, result) = asd_legacy_state_reply();
        let (tx, rx) = std::sync::mpsc::channel();
        crate::legacy_state::defer(&f.app, reply, false, 2, std::time::Instant::now(), None, None, None);
        match kind {
            0 => f.app.windows.clear(),
            1 => crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().data_version = std::sync::Arc::new(std::sync::atomic::AtomicU64::new(0)),
            _ => f.app.session_id += 1,
        }
        assert!(crate::legacy_state::restore(asd_legacy_state_next(&tx, &rx), &f.app).is_none());
        assert_eq!(&*result.try_recv().unwrap(), "ASD-VIEW-ERROR reply-ended");
    }
    crate::legacy_state::clear_tests();
}
#[test]
fn asd_legacy_state_hot_client_cannot_retake_the_next_main_turn() {
    crate::legacy_state::clear_tests();
    let f = AsdEncodingFixture::new(); let (tx, rx) = std::sync::mpsc::channel(); let mut receivers = Vec::new();
    for client in 1..=8 {
        let (reply, receiver) = asd_legacy_state_reply(); receivers.push(receiver);
        crate::legacy_state::defer(&f.app, reply, false, client, std::time::Instant::now(), None, None, None);
    }
    let mut clients = Vec::new();
    for _ in 0..8 {
        let req = asd_legacy_state_next(&tx, &rx); assert!(rx.try_recv().is_err());
        let (reply, client, started, meta) = asd_legacy_state_unpack(req, &f.app);
        clients.push(client);
        crate::legacy_state::defer(&f.app, reply, false, client, started, Some(meta), None, None);
    }
    clients.sort_unstable(); assert_eq!(clients, (1..=8).collect::<Vec<_>>());
    crate::legacy_state::clear_tests();
}
#[test]
fn asd_legacy_state_original_control_scope_moves_back_without_new_generation() {
    use crate::types::CtrlReq;
    crate::legacy_state::clear_tests();
    let f = AsdEncodingFixture::new(); let (client, _events) = crate::control_queue::channel(None).unwrap();
    let scope = crate::control_command::Scope::enter(&client, 32).unwrap();
    let (reply, _result) = asd_legacy_state_reply(); let (tx, rx) = std::sync::mpsc::channel();
    crate::control_command::send(&tx, CtrlReq::DumpState(reply, false, 4, std::time::Instant::now())).unwrap();
    let (request, owner) = crate::control_command::unpack(rx.recv().unwrap()).unwrap();
    assert!(crate::control_command::main_owned());
    let CtrlReq::DumpState(reply, allow, id, started) = request else { unreachable!() };
    crate::legacy_state::defer(&f.app, reply, allow, id, started, None, None, owner);
    assert!(!crate::control_command::main_owned());
    let (_, _, owner, _) = crate::legacy_state::restore(asd_legacy_state_next(&tx, &rx), &f.app).unwrap();
    assert!(crate::control_command::main_owned());
    drop(owner); assert!(!crate::control_command::main_owned()); drop(scope);
    crate::legacy_state::clear_tests();
}
#[test]
fn asd_legacy_state_terminal_reason_survives_full_pool_and_cannot_be_replaced() {
    use std::sync::{Arc, Mutex, atomic::Ordering};
    crate::transport_memory::prepare_failure_records();
    let allowance = crate::reply_payload::Allowance::new().unwrap();
    let slot = Arc::new(Mutex::new(crate::view_slot::Slot::new())); assert!(allowance.bind_view(&slot));
    let (sender, receiver) = crate::reply_payload::channel(allowance, None).unwrap();
    let pool = crate::transport_memory::global(); let used = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - used).unwrap();
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| sender.fail(crate::reply_flow::Failure::ReplyTimeout));
    assert!(result.is_ok()); assert_eq!(largest, 0);
    assert!(sender.fail(crate::reply_flow::Failure::QueueLimit).is_err());
    assert_eq!(&*receiver.try_recv().unwrap(), "ASD-VIEW-ERROR reply-timeout");
    let mut data = Vec::new(); slot.lock().unwrap().take_terminal().unwrap().write(&mut data).unwrap();
    assert_eq!(data, b"ASD-VIEW-ERROR reply-timeout\n");
    drop(pressure);
}

#[test]
fn asd_legacy_state_control_snapshot_reserves_before_cloning_a_large_reply() {
    use std::sync::atomic::Ordering;
    let (client, _events) = crate::control_queue::channel(None).unwrap();
    let scope = crate::control_command::Scope::enter(&client, 32).unwrap();
    let (sender, receiver) = asd_legacy_state_reply();
    let value = crate::transport_memory::copy(&"p".repeat(131072)).unwrap();
    sender.send_shared(value).unwrap(); let value = receiver.try_recv().unwrap();
    let (tx, rx) = std::sync::mpsc::channel();
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 16384).unwrap();
    let (_, largest) = crate::wire_json::allocation_probe::measure(|| crate::control_snapshot_reply::send(&tx, &value));
    let result = rx.try_recv().unwrap();
    eprintln!("public_control_snapshot_bytes=131072 available_pool_bytes=16384 largest_allocation={}", largest);
    assert!(largest < 16384, "CONTROL cloned a snapshot before producer quota");
    assert!(result.starts_with("\u{0001}ERR\u{0001}"));
    drop(pressure); drop(result);
    crate::control_snapshot_reply::send(&tx, &value);
    let result = rx.try_recv().unwrap(); assert_eq!(result.len(), 131072);
    drop(result); drop(value); drop(scope);
}

#[test]
fn asd_legacy_state_target_wrapper_keeps_capture_in_the_input_after_bucket() {
    use crate::types::{CtrlReq, TempTarget};
    let (reply, _receiver) = asd_legacy_state_reply();
    let request = CtrlReq::Targeted(TempTarget { win: Some(1), win_is_id: true,
        win_name: None, pane: Some(41), pane_is_id: true },
        Box::new(CtrlReq::DumpState(reply, false, 1, std::time::Instant::now())));
    assert!(matches!(crate::control_command::peek(&request), CtrlReq::DumpState(..)),
        "a targeted capture sorts before later terminal input");
    let input = CtrlReq::SendText("public".into());
    assert!(matches!(crate::control_command::peek(&input), CtrlReq::SendText(_)));
}

#[test]
fn asd_legacy_state_control_wait_cannot_return_empty_success_on_timeout_or_eof() {
    for ended in [false, true] {
        let (client, _events) = crate::control_queue::channel(None).unwrap();
        let _scope = crate::control_command::Scope::enter(&client, 32).unwrap();
        let (sender, receiver) = asd_legacy_state_reply();
        let sender = if ended { drop(sender); None } else { Some(sender) };
        let (tx, rx) = std::sync::mpsc::channel();
        crate::control_snapshot_reply::receive(&tx, &receiver, std::time::Duration::ZERO);
        let value = rx.try_recv().expect("CONTROL wait error had no complete %error body");
        assert_eq!(value, if ended { "\u{0001}ERR\u{0001}terminal reply producer ended" }
            else { "\u{0001}ERR\u{0001}terminal reply wait expired" });
        drop(sender);
    }
}

#[test]
fn asd_legacy_state_existing_persistent_pipeline_keeps_both_reply_cells_in_fifo() {
    crate::legacy_state::clear_tests();
    let f = AsdEncodingFixture::new(); let (tx, rx) = std::sync::mpsc::channel();
    let (one, first) = asd_legacy_state_reply(); let (two, second) = asd_legacy_state_reply();
    let started = std::time::Instant::now();
    crate::legacy_state::defer(&f.app, one, false, 7, started, None, None, None);
    crate::legacy_state::defer(&f.app, two, false, 7, started, None, None, None);
    assert!(first.try_recv().is_err());
    assert!(second.try_recv().is_err(), "an already-admitted second capture was rejected solely by the wait adapter");
    let (reply, client, observed, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
    crate::legacy_state::defer(&f.app, reply, false, client, observed, Some(meta), None, None);
    // Retry of the head must precede its already-admitted follower.
    let (reply, _, _, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
    reply.send("FIRST".into()).unwrap(); drop(meta);
    assert_eq!(&*first.try_recv().unwrap(), "FIRST"); assert!(second.try_recv().is_err());
    let (reply, _, _, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
    reply.send("SECOND".into()).unwrap(); drop(meta);
    assert_eq!(&*second.try_recv().unwrap(), "SECOND");
    crate::legacy_state::clear_tests();
}

#[test]
fn asd_legacy_state_inflight_blocks_only_its_own_followers_and_close_releases_it() {
    crate::legacy_state::clear_tests();
    let f = AsdEncodingFixture::new(); let (tx, rx) = std::sync::mpsc::channel();
    let mut results = Vec::new();
    for id in [7] {
        let (reply, result) = asd_legacy_state_reply(); results.push(result);
        crate::legacy_state::defer(&f.app, reply, false, id, std::time::Instant::now(), None, None, None);
    }
    assert!(crate::legacy_state::waiting(7));
    let first = asd_legacy_state_next(&tx, &rx);
    assert!(crate::legacy_state::waiting(7)); assert!(!crate::legacy_state::waiting(8));
    for id in [7, 8] {
        let (reply, result) = asd_legacy_state_reply(); results.push(result);
        crate::legacy_state::defer(&f.app, reply, false, id, std::time::Instant::now(), None, None, None);
    }
    let (other, id, _, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
    assert_eq!(id, 8); other.send("OTHER".into()).unwrap(); drop(meta);
    crate::legacy_state::dispatch_at(&tx, std::time::Instant::now() + std::time::Duration::from_millis(20));
    assert!(rx.try_recv().is_err(), "same-client follower overtook a Main in-flight request");
    drop(results.remove(0));
    assert!(crate::legacy_state::restore(first, &f.app).is_none());
    let (reply, id, _, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
    assert_eq!(id, 7); reply.send("FOLLOWER".into()).unwrap(); drop(meta);
    assert_eq!(&*results[0].try_recv().unwrap(), "FOLLOWER");
    assert_eq!(&*results[1].try_recv().unwrap(), "OTHER");
    assert!(!crate::legacy_state::waiting(7)); assert!(!crate::legacy_state::waiting(8));
    crate::legacy_state::clear_tests();
}

#[test]
fn asd_legacy_state_preserves_existing_64_request_bound_and_retires_all_owners() {
    crate::legacy_state::clear_tests();
    let f = AsdEncodingFixture::new(); let (tx, rx) = std::sync::mpsc::channel();
    let mut results = Vec::new();
    for _ in 0..crate::reply_flow::MAX_PENDING {
        let (reply, result) = asd_legacy_state_reply(); results.push(result);
        crate::legacy_state::defer(&f.app, reply, false, 11, std::time::Instant::now(), None, None, None);
    }
    let (excess, result) = asd_legacy_state_reply();
    crate::legacy_state::defer(&f.app, excess, false, 11, std::time::Instant::now(), None, None, None);
    assert_eq!(&*result.try_recv().unwrap(), crate::reply_flow::RESOURCE_ERROR);
    for (n, result) in results.into_iter().enumerate() {
        let (reply, id, _, meta) = asd_legacy_state_unpack(asd_legacy_state_next(&tx, &rx), &f.app);
        assert_eq!(id, 11); reply.send(n.to_string()).unwrap(); drop(meta);
        assert_eq!(&*result.try_recv().unwrap(), n.to_string());
    }
    assert!(!crate::legacy_state::waiting(11)); crate::legacy_state::clear_tests();
}
