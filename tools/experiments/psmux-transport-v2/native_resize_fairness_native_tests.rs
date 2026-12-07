// ASD original MIT. Actual viewport handler and original queued writer, with a
// controlled slow MasterPty boundary. This is not native Windows execution.
struct AsdSlowResizeMaster;
impl portable_pty::ResizeHandle for AsdSlowResizeMaster {
    fn resize(&mut self, size: portable_pty::PtySize) -> anyhow::Result<()> {
        portable_pty::MasterPty::resize(self, size)
    }
}
impl portable_pty::MasterPty for AsdSlowResizeMaster {
    fn try_clone_resizer(&self) -> anyhow::Result<Box<dyn portable_pty::ResizeHandle>> {
        Ok(Box::new(AsdSlowResizeMaster))
    }
    fn resize(&self, _size: portable_pty::PtySize) -> anyhow::Result<()> {
        std::thread::sleep(std::time::Duration::from_millis(200));
        Ok(())
    }
    fn get_size(&self) -> anyhow::Result<portable_pty::PtySize> {
        Ok(portable_pty::PtySize { rows: 8, cols: 40, pixel_width: 0, pixel_height: 0 })
    }
    fn try_clone_reader(&self) -> anyhow::Result<Box<dyn std::io::Read + Send>> {
        Err(anyhow::anyhow!("fixture has no reader"))
    }
    fn take_writer(&self) -> anyhow::Result<Box<dyn std::io::Write + Send>> {
        Err(anyhow::anyhow!("fixture writer is the original queued sink"))
    }
    #[cfg(unix)]
    fn process_group_leader(&self) -> Option<i32> { None }
    #[cfg(unix)]
    fn as_raw_fd(&self) -> Option<std::os::unix::io::RawFd> { None }
    #[cfg(unix)]
    fn tty_name(&self) -> Option<std::path::PathBuf> { None }
}
#[test]
fn asd_native_resize_slow_master_never_holds_main_or_claims_early_applied() {
    let mut f = AsdEncodingFixture::new();
    let ready = f.encoded();
    crate::transport_endpoint_rpc::handle(&mut f.app, ready);
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &Vec::new())
        .unwrap().master = Box::new(AsdSlowResizeMaster);
    let at = std::time::Instant::now();
    let result = f.client.resize_viewport(&mut f.app, crate::transport_input::Viewport {
        cols: 80, rows: 20, epoch: 1, seq: 1,
    });
    let elapsed = at.elapsed();
    assert!(elapsed < std::time::Duration::from_millis(30),
        "native resize held Main: {:?}", elapsed);
    assert_eq!(result.err().unwrap().reason, "native-pending",
        "queue admission must not claim OS and parser dimensions applied");
    let until = std::time::Instant::now() + std::time::Duration::from_secs(1);
    while crate::native_resize_plan::any_pending(&f.app) {
        assert!(std::time::Instant::now() < until, "original resize did not finish");
        crate::native_resize_plan::poll(&mut f.app);
        std::thread::sleep(std::time::Duration::from_millis(1));
    }
    let applied = f.client.resize_viewport(&mut f.app, crate::transport_input::Viewport {
        cols: 80, rows: 20, epoch: 1, seq: 1,
    }).unwrap();
    assert_eq!((applied.cols, applied.rows, applied.native_calls), (80, 20, 1));
}
