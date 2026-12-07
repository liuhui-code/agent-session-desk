// ASD original MIT. Actual capture path and original AppState; controlled parser
// lock holder, not a simulated Windows PTY or real Agent.
#[test]
fn asd_capture_busy_target_never_waits_on_main_or_emits_a_stale_prefix() {
    let mut f = AsdEncodingFixture::new();
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new())
        .unwrap().term.clone();
    let (ready, held) = std::sync::mpsc::channel();
    let worker = std::thread::spawn(move || {
        let _guard = parser.lock().unwrap();
        ready.send(()).unwrap();
        std::thread::sleep(std::time::Duration::from_millis(200));
    });
    held.recv().unwrap();
    let at = std::time::Instant::now();
    let result = crate::transport_capture::capture(&mut f.app, 41);
    let elapsed = at.elapsed();
    worker.join().unwrap();
    assert!(elapsed < std::time::Duration::from_millis(30),
        "busy target parser blocked Main: {:?}", elapsed);
    assert!(result.is_err(), "busy capture must not publish a partial frame");
}

fn asd_capture_retry(f: &mut AsdEncodingFixture) {
    crate::transport_main_deferred::dispatch_at(&f.tx,
        std::time::Instant::now() + std::time::Duration::from_millis(20));
    while let Ok(message) = f.main.try_recv() {
        match message {
            crate::types::CtrlReq::TransportEndpoint(r) => {
                crate::transport_endpoint_rpc::handle(&mut f.app, r);
            }
            crate::types::CtrlReq::TransportEndpointClose(c) => c.finish_close(&mut f.app),
            _ => panic!("unexpected Main retry"),
        }
    }
}
fn asd_capture_update_fixture() -> AsdEncodingFixture {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded();
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    let prior = f.info.get().unwrap().meta;
    f.receiver.as_ref().unwrap().try_recv().unwrap();
    let (request, receiver, info) = crate::transport_endpoint_rpc::request(
        &f.client, false, 1, 2, Some(prior),
        crate::reply_payload::Allowance::new().unwrap(), None,
    ).unwrap();
    let request = Box::new(request);
    f.descriptor = &*request as *const _ as usize;
    f.receiver = Some(receiver);
    f.info = info;
    // The caller keeps the original owner; no second request or baseline.
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new())
        .unwrap().term.clone();
    let guard = parser.lock().unwrap();
    let at = std::time::Instant::now();
    crate::transport_endpoint_rpc::handle(&mut f.app, request);
    assert!(at.elapsed() < std::time::Duration::from_millis(30));
    drop(guard);
    f
}
#[test]
fn asd_capture_busy_rpc_retains_original_owner_without_a_terminal_error() {
    let f = asd_capture_update_fixture();
    assert_eq!(f.info.get().err().unwrap().reason, "capture-missing",
        "temporary parser contention must leave original request pending");
    assert!(f.receiver.as_ref().unwrap().try_recv().is_err(),
        "temporary contention emitted a false terminal error");
}

#[test]
fn asd_capture_retry_publishes_same_box_scope_and_sequence_once() {
    let mut f = asd_capture_update_fixture();
    assert!(f.info.get().is_err());
    asd_capture_retry(&mut f);
    let ready = f.encoded();
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    let info = f.info.get().unwrap();
    assert_eq!(info.seq, 2);
    assert!(f.client.check_input(&f.app).unwrap() == info.scope);
    assert!(f.receiver.as_ref().unwrap().try_recv().unwrap().starts_with('{'));
    assert!(f.receiver.as_ref().unwrap().try_recv().is_err());
    assert_eq!(f.client.encoder.jobs.snapshot(), (false, 0));
}
#[test]
fn asd_capture_closed_owner_is_not_revived_by_later_parser_progress() {
    let mut f = asd_capture_update_fixture();
    f.client.close(&f.tx);
    asd_capture_retry(&mut f);
    assert!(f.info.get().is_err());
    assert_eq!(f.client.encoder.jobs.snapshot(), (false, 0));
}
#[test]
fn asd_capture_retry_revalidates_original_session_before_any_publication() {
    let mut f = asd_capture_update_fixture();
    f.app.session_name = "public-replacement".into();
    asd_capture_retry(&mut f);
    assert_eq!(f.info.get().err().unwrap().reason, "target-mismatch");
    assert_eq!(f.client.encoder.jobs.snapshot(), (false, 0));
}
#[test]
fn asd_capture_unrelated_background_parser_cannot_hold_target_view() {
    let mut f = AsdEncodingFixture::new();
    let mut other = make_scrollback_app(false);
    let mut window = other.windows.pop().unwrap();
    window.id = 990;
    let p = crate::tree::active_pane_mut(&mut window.root, &window.active_path).unwrap();
    p.id = 42;
    let parser = p.term.clone();
    f.app.windows.push(window);
    let (ready, held) = std::sync::mpsc::channel();
    let worker = std::thread::spawn(move || {
        let _guard = parser.lock().unwrap();
        ready.send(()).unwrap();
        std::thread::sleep(std::time::Duration::from_millis(200));
    });
    held.recv().unwrap();
    let at = std::time::Instant::now();
    let result = crate::transport_capture::capture(&mut f.app, 41);
    let elapsed = at.elapsed();
    worker.join().unwrap();
    assert!(elapsed < std::time::Duration::from_millis(30),
        "unrelated background parser blocked target: {:?}", elapsed);
    assert_eq!(result.unwrap().pane, 41);
}
#[test]
fn asd_capture_frozen_copy_does_not_wait_for_its_live_reader() {
    let mut f = AsdEncodingFixture::new();
    crate::copy_mode::enter_copy_mode(&mut f.app);
    let p = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new()).unwrap();
    let live = p.live_term.as_ref().unwrap().clone();
    let _guard = live.lock().unwrap();
    let at = std::time::Instant::now();
    let captured = crate::transport_capture::capture(&mut f.app, 41).unwrap();
    assert!(at.elapsed() < std::time::Duration::from_millis(30));
    assert!(captured.meta.copy);
    assert!(f.app.mode.in_copy());
}
