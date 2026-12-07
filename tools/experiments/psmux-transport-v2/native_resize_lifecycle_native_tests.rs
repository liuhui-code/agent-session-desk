// ASD original MIT. Completion must not free a still-live OS handle budget.
struct AsdResizeProbe {
    calls: std::sync::Arc<std::sync::atomic::AtomicUsize>,
    dropping: Option<std::sync::mpsc::Sender<()>>,
    fail: bool,
}
struct AsdResizeProbeHandle(AsdResizeProbe);
impl portable_pty::ResizeHandle for AsdResizeProbeHandle {
    fn resize(&mut self, _: portable_pty::PtySize) -> anyhow::Result<()> {
        self.0.calls.fetch_add(1, std::sync::atomic::Ordering::AcqRel);
        if self.0.fail { Err(anyhow::anyhow!("controlled resize failure")) } else { Ok(()) }
    }
}
impl Drop for AsdResizeProbeHandle {
    fn drop(&mut self) {
        if let Some(tx) = &self.0.dropping {
            let _ = tx.send(());
            std::thread::sleep(std::time::Duration::from_millis(200));
        }
    }
}
impl portable_pty::MasterPty for AsdResizeProbe {
    fn try_clone_resizer(&self) -> anyhow::Result<Box<dyn portable_pty::ResizeHandle>> {
        Ok(Box::new(AsdResizeProbeHandle(Self {
            calls: self.calls.clone(), dropping: self.dropping.clone(), fail: self.fail,
        })))
    }
    fn resize(&self, _: portable_pty::PtySize) -> anyhow::Result<()> { panic!("unexpected Main resize") }
    fn get_size(&self) -> anyhow::Result<portable_pty::PtySize> { AsdSlowResizeMaster.get_size() }
    fn try_clone_reader(&self) -> anyhow::Result<Box<dyn std::io::Read + Send>> { AsdSlowResizeMaster.try_clone_reader() }
    fn take_writer(&self) -> anyhow::Result<Box<dyn std::io::Write + Send>> { AsdSlowResizeMaster.take_writer() }
    #[cfg(unix)]
    fn process_group_leader(&self) -> Option<i32> { None }
    #[cfg(unix)]
    fn as_raw_fd(&self) -> Option<std::os::unix::io::RawFd> { None }
    #[cfg(unix)]
    fn tty_name(&self) -> Option<std::path::PathBuf> { None }
}
fn asd_resize_probe(f: &mut AsdEncodingFixture, fail: bool, dropping: Option<std::sync::mpsc::Sender<()>>)
    -> std::sync::Arc<std::sync::atomic::AtomicUsize> {
    let calls = std::sync::Arc::new(std::sync::atomic::AtomicUsize::new(0));
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &Vec::new()).unwrap().master =
        Box::new(AsdResizeProbe { calls: calls.clone(), dropping, fail });
    calls
}
fn asd_resize_job(f: &AsdEncodingFixture, until: std::time::Instant) -> Box<crate::native_resize_job::Job> {
    let p = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new()).unwrap();
    crate::native_resize_job::Job::prepare(p,
        portable_pty::PtySize { rows: 20, cols: 80, pixel_width: 0, pixel_height: 0 },
        Some(std::sync::Arc::downgrade(&f.client)), until).unwrap()
}
#[test]
fn asd_native_resize_completion_waits_for_physical_handle_retirement() {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = std::sync::mpsc::channel();
    let calls = asd_resize_probe(&mut f, false, Some(tx));
    let job = asd_resize_job(&f, std::time::Instant::now() + std::time::Duration::from_secs(1));
    let ticket = job.ticket();
    let worker = std::thread::spawn(move || job.run());
    rx.recv_timeout(std::time::Duration::from_secs(1)).unwrap();
    let before_retired = ticket.native();
    worker.join().unwrap();
    assert!(before_retired.is_none(), "Main observed completion while original handle was still dropping");
    assert!(ticket.native().unwrap().is_ok());
    assert_eq!(calls.load(std::sync::atomic::Ordering::Acquire), 1);
}
#[test]
fn asd_native_resize_expired_or_closed_owner_does_not_call_the_os() {
    for closed in [false, true] {
        let mut f = AsdEncodingFixture::new();
        let calls = asd_resize_probe(&mut f, false, None);
        let until = std::time::Instant::now() + if closed {
            std::time::Duration::from_secs(1)
        } else { std::time::Duration::ZERO };
        let job = asd_resize_job(&f, until);
        let ticket = job.ticket();
        if closed { f.client.close(&f.tx); }
        job.run();
        assert!(ticket.native().unwrap().is_err());
        assert_eq!(calls.load(std::sync::atomic::Ordering::Acquire), 0);
    }
}
#[test]
fn asd_native_resize_os_failure_never_claims_applied_or_replays() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded(); crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    let calls = asd_resize_probe(&mut f, true, None);
    let result = f.client.resize_viewport(&mut f.app, crate::transport_input::Viewport {
        cols: 80, rows: 20, epoch: 1, seq: 1,
    });
    assert_eq!(result.err().unwrap().reason, "native-pending");
    let until = std::time::Instant::now() + std::time::Duration::from_secs(1);
    while crate::native_resize_plan::any_pending(&f.app) {
        assert!(std::time::Instant::now() < until);
        crate::native_resize_plan::poll(&mut f.app);
        std::thread::sleep(std::time::Duration::from_millis(1));
    }
    let result = f.client.resize_viewport(&mut f.app, crate::transport_input::Viewport {
        cols: 80, rows: 20, epoch: 1, seq: 1,
    });
    assert_eq!(result.err().unwrap().reason, "native-resize-uncertain");
    assert_eq!(calls.load(std::sync::atomic::Ordering::Acquire), 1);
    let p = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new()).unwrap();
    assert_ne!((p.last_cols, p.last_rows), (80, 20));
    assert!(p.writer.resize_failed());
}
#[test]
fn asd_native_resize_old_parser_completion_cannot_resize_a_replacement() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded(); crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    asd_resize_probe(&mut f, false, None);
    let result = f.client.resize_viewport(&mut f.app, crate::transport_input::Viewport {
        cols: 80, rows: 20, epoch: 1, seq: 1,
    });
    assert_eq!(result.err().unwrap().reason, "native-pending");
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &Vec::new()).unwrap();
    let old = p.term.clone();
    p.term = std::sync::Arc::new(std::sync::Mutex::new(vt100::Parser::new(8, 40, 0)));
    let until = std::time::Instant::now() + std::time::Duration::from_secs(1);
    while crate::native_resize_plan::any_pending(&f.app) {
        assert!(std::time::Instant::now() < until);
        crate::native_resize_plan::poll(&mut f.app);
        std::thread::sleep(std::time::Duration::from_millis(1));
    }
    let p = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new()).unwrap();
    assert!(p.writer.resize_failed());
    assert_eq!(p.term.lock().unwrap().screen().size(), (8, 40));
    assert!(old.lock().unwrap().screen().size() == (20, 80));
}
