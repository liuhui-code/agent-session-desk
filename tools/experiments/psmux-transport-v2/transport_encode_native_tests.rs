// ASD original MIT. Included beside the PINNED window_ops fixtures: actual
// AppState/parser/queue/encoder, original proxy stub plus io::sink native writer.
// No AUTH, real PTY/console, user input or clipboard execution is claimed.
struct AsdEncodingFixture {
    app: AppState,
    client: std::sync::Arc<crate::transport_endpoint_rpc::Client>,
    receiver: Option<crate::reply_payload::Receiver>,
    info: std::sync::Arc<crate::transport_endpoint_rpc::Cell>,
    tx: std::sync::mpsc::Sender<crate::types::CtrlReq>,
    main: std::sync::mpsc::Receiver<crate::types::CtrlReq>,
    descriptor: usize,
}
impl AsdEncodingFixture {
    fn new() -> Self {
        let mut app = make_scrollback_app(false);
        let pane = crate::tree::active_pane_mut(&mut app.windows[0].root, &Vec::new()).unwrap();
        pane.writer = crate::pane::spawn_pane_write_queue(Box::new(std::io::sink()));
        let mut permit = crate::reply_flow::view();
        let client = crate::transport_endpoint_rpc::Client::new(
            781,
            crate::transport_bind::Request {
                id: 1,
                features: crate::transport_capability::Features(
                    crate::transport_capability::BASE | 32,
                ),
                session: &app.session_name,
                pane: 41,
                cols: 40,
                rows: 8,
            },
            &mut permit,
            crate::transport_encode_runtime::Encoder::manual(),
        )
        .unwrap();
        let allowance = crate::reply_payload::Allowance::new().unwrap();
        let wake = crate::transport_endpoint_state::Notify::new().unwrap();
        let (request, receiver, info) = crate::transport_endpoint_rpc::request(
            &client,
            true,
            1,
            1,
            None,
            allowance,
            Some(wake),
        )
        .unwrap();
        let request = Box::new(request);
        let descriptor = &*request as *const _ as usize;
        assert!(crate::transport_endpoint_rpc::handle(&mut app, request));
        let (tx, main) = std::sync::mpsc::channel();
        Self {
            app,
            client,
            receiver: Some(receiver),
            info,
            tx,
            main,
            descriptor,
        }
    }
    fn encoded(&self) -> Box<crate::transport_endpoint_rpc::Request> {
        let (r, active) = self.client.encoder.jobs.pop().unwrap();
        crate::transport_encode_work::encode(r, &self.tx);
        drop(active);
        match self.main.try_recv().unwrap() {
            crate::types::CtrlReq::TransportEndpoint(r) => {
                assert!(
                    self.descriptor == &*r as *const _ as usize,
                    "capture/encode/publication copied the descriptor"
                );
                r
            }
            _ => panic!("encoder must return the ORIGINAL descriptor to Main"),
        }
    }
}
impl Drop for AsdEncodingFixture {
    fn drop(&mut self) {
        self.receiver.take();
        self.client.close(&self.tx);
        while let Ok(request) = self.main.try_recv() {
            match request {
                crate::types::CtrlReq::TransportEndpointClose(c) => c.finish_close(&mut self.app),
                crate::types::CtrlReq::TransportEndpoint(r) => {
                    crate::transport_endpoint_rpc::handle(&mut self.app, r);
                }
                _ => panic!("unexpected Main test work"),
            }
        }
    }
}
#[test]
fn asd_encoding_queued_cancel_retires_original_snapshot_and_main_admission() {
    let pool = crate::transport_memory::global();
    let before = pool.used.load(std::sync::atomic::Ordering::Acquire);
    {
        let mut f = AsdEncodingFixture::new();
        assert!(
            f.info.get().is_err(),
            "capture metadata is not a complete encoded result"
        );
        let all: Vec<_> = (0..4)
            .map(|_| crate::input_admission::ordinary().unwrap())
            .collect();
        assert!(crate::input_admission::ordinary().is_none());
        drop(all);
        let held = pool.used.load(std::sync::atomic::Ordering::Acquire);
        f.receiver.take();
        f.client.close(&f.tx);
        assert!(pool.used.load(std::sync::atomic::Ordering::Acquire) < held);
    }
    assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), before);
}
#[test]
fn asd_encoding_result_waits_for_main_and_rejects_a_changed_session() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded();
    assert!(f.info.get().is_err());
    assert!(matches!(
        f.receiver.as_ref().unwrap().try_recv(),
        Err(std::sync::mpsc::TryRecvError::Empty)
    ));
    f.app.session_name.push_str("-different");
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    assert!(f.info.get().is_err());
    let reply = f.receiver.as_ref().unwrap().try_recv().unwrap();
    assert!(!reply.starts_with('{'), "stale source became a valid view");
}

#[test]
fn asd_encoding_rechecks_writer_identity_for_the_same_numeric_pane() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded();
    let pane = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &Vec::new()).unwrap();
    assert_eq!(pane.id, 41);
    pane.writer = crate::pane::spawn_pane_write_queue(Box::new(std::io::sink()));
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    assert_eq!(f.info.get().err().unwrap().reason, "stale-scope");
    assert!(!f
        .receiver
        .as_ref()
        .unwrap()
        .try_recv()
        .unwrap()
        .starts_with('{'));
}

#[test]
fn asd_encoding_receiver_close_revokes_a_completed_but_unpublished_result() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded();
    f.receiver.take();
    assert!(!crate::transport_endpoint_rpc::handle(&mut f.app, ready));
    assert!(
        f.info.get().is_err(),
        "closed receiver regained publication rights"
    );
}

#[test]
fn asd_encoding_stable_source_publishes_exactly_once_after_main_validation() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded();
    assert!(f.info.get().is_err());
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    let info = f.info.get().unwrap();
    assert!(f.client.check_input(&f.app).unwrap() == info.scope);
    assert!(f
        .receiver
        .as_ref()
        .unwrap()
        .try_recv()
        .unwrap()
        .starts_with('{'));
    assert!(f.receiver.as_ref().unwrap().try_recv().is_err());
}
#[test]
fn asd_encoding_deadline_covers_final_main_publication() {
    let mut f = AsdEncodingFixture::new();
    let mut ready = f.encoded();
    ready.until = std::time::Instant::now() - std::time::Duration::from_millis(1);
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    assert_eq!(f.info.get().err().unwrap().reason, "producer-timeout");
    assert!(!f
        .receiver
        .as_ref()
        .unwrap()
        .try_recv()
        .unwrap()
        .starts_with('{'));
}
#[test]
fn asd_encoding_main_close_never_waits_for_the_encoder_baseline_lock() {
    let mut f = AsdEncodingFixture::new();
    let client = f.client.clone();
    let (entered, at) = std::sync::mpsc::channel();
    let held = std::thread::spawn(move || {
        let _guard = client.lines.lock().unwrap();
        entered.send(()).unwrap();
        std::thread::sleep(std::time::Duration::from_millis(300));
    });
    at.recv_timeout(std::time::Duration::from_secs(1)).unwrap();
    f.client.close(&f.tx);
    let start = std::time::Instant::now();
    f.client.finish_close(&mut f.app);
    let elapsed = start.elapsed();
    held.join().unwrap();
    assert!(
        elapsed < std::time::Duration::from_millis(100),
        "Main waited for worker lock: {:?}",
        elapsed
    );
}

#[test]
fn asd_observation_does_not_wait_for_busy_parser_and_next_tick_observes_it() {
    let mut f = AsdEncodingFixture::new();
    let watch = crate::transport_view_notify::Watch::new(41).unwrap();
    crate::transport_view_notify::register(&mut f.app, &watch).unwrap();
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new())
        .unwrap()
        .term
        .clone();
    let (ready, held) = std::sync::mpsc::channel();
    let worker = std::thread::spawn(move || {
        let mut p = parser.lock().unwrap();
        ready.send(()).unwrap();
        std::thread::sleep(std::time::Duration::from_millis(150));
        p.process(b"PUBLIC_OBSERVED");
    });
    held.recv().unwrap();
    let before = crate::transport_view_notify::stats().0;
    let at = std::time::Instant::now();
    crate::transport_view_notify::publish(&f.app);
    let elapsed = at.elapsed();
    worker.join().unwrap();
    assert!(
        elapsed < std::time::Duration::from_millis(30),
        "busy parser held Main for {:?}",
        elapsed
    );
    assert_eq!(
        crate::transport_view_notify::stats().0,
        before,
        "busy is not a dirty frame or lost baseline"
    );
    crate::transport_view_notify::publish(&f.app);
    assert!(crate::transport_view_notify::stats().0 > before);
}
