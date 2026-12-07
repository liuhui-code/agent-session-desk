// ASD original MIT. Actual input::send_paste_to_active -> native queue.
struct AsdLegacyPasteFixture {
    app: Option<AppState>,
    release: Option<std::sync::mpsc::Sender<()>>,
    progress: std::sync::mpsc::Receiver<usize>,
    retired: std::sync::mpsc::Receiver<()>,
    pending: Option<crate::delivery_ledger::Ticket>,
}
impl AsdLegacyPasteFixture {
    fn new() -> Self {
        Self::configured(false)
    }
    fn configured(tracking: bool) -> Self {
        struct Sink {
            enter: Option<std::sync::mpsc::Sender<()>>,
            release: std::sync::mpsc::Receiver<()>,
            progress: std::sync::mpsc::Sender<usize>,
            retired: std::sync::mpsc::Sender<()>,
            bytes: usize,
        }
        impl std::io::Write for Sink {
            fn write(&mut self, bytes: &[u8]) -> std::io::Result<usize> {
                if let Some(enter) = self.enter.take() {
                    enter.send(()).unwrap();
                    self.release.recv_timeout(std::time::Duration::from_secs(3)).unwrap();
                }
                self.bytes += bytes.len();
                let _ = self.progress.send(self.bytes);
                Ok(bytes.len())
            }
            fn flush(&mut self) -> std::io::Result<()> { Ok(()) }
        }
        impl Drop for Sink { fn drop(&mut self) { let _ = self.retired.send(()); } }
        let (enter, entered) = std::sync::mpsc::channel();
        let (release, released) = std::sync::mpsc::channel();
        let (progress, seen) = std::sync::mpsc::channel();
        let (retired, done) = std::sync::mpsc::channel();
        let mut app = make_scrollback_app(false);
        let p = crate::tree::active_pane_mut(&mut app.windows[0].root, &Vec::new()).unwrap();
        p.term.lock().unwrap().process(b"\x1b[?2004h");
        p.writer = crate::pane::spawn_pane_write_queue(Box::new(Sink {
            enter: Some(enter), release: released, progress, retired, bytes: 0,
        }));
        let start = if tracking { Some(p.writer.begin_delivery().unwrap()) } else { None };
        p.writer.write_all(&vec![b'X'; 65536]).unwrap();
        entered.recv_timeout(std::time::Duration::from_secs(2)).unwrap();
        let pending = start.map(|start| p.writer.finish_delivery(start).unwrap());
        for _ in 0..2 { p.writer.write_all(&vec![b'X'; 65536]).unwrap(); }
        Self { app: Some(app), release: Some(release), progress: seen, retired: done, pending }
    }
    fn release(&mut self) { if let Some(release) = self.release.take() { let _ = release.send(()); } }
}
#[test]
fn asd_legacy_paste_refusal_does_not_poison_an_existing_v2_native_ticket() {
    let mut f = AsdLegacyPasteFixture::configured(true);
    assert!(crate::input_observation::run(||
        crate::input::send_paste_to_active(f.app.as_mut().unwrap(), &"Y".repeat(65536))).is_err());
    f.release();
    let ticket = f.pending.take().unwrap();
    assert!(matches!(ticket.wait_timeout(std::time::Duration::from_secs(2)),
        Some(crate::delivery_ledger::Outcome::Written { .. })),
        "unstarted legacy admission failed another operation's native receipt");
}

#[test]
fn asd_legacy_paste_route_reuses_the_v2_reservation_and_delivers_the_complete_payload() {
    let mut f = AsdLegacyPasteFixture::new();
    f.release();
    let mut bytes = 0;
    while bytes < 3 * 65536 {
        bytes = f.progress.recv_timeout(std::time::Duration::from_secs(2)).unwrap();
    }
    let app = f.app.as_mut().unwrap();
    let start = crate::tree::active_pane_mut(&mut app.windows[0].root, &Vec::new())
        .unwrap().writer.begin_paste_delivery(65536).unwrap();
    crate::input_observation::run(|| crate::input::send_paste_to_active(app, &"Y".repeat(65536))).unwrap();
    let ticket = crate::tree::active_pane_mut(&mut app.windows[0].root, &Vec::new())
        .unwrap().writer.finish_text_delivery(start).unwrap();
    assert!(matches!(ticket.wait_timeout(std::time::Duration::from_secs(2)),
        Some(crate::delivery_ledger::Outcome::Written { .. })));
    while bytes < 4 * 65536 + 12 {
        bytes = f.progress.recv_timeout(std::time::Duration::from_secs(2)).unwrap();
    }
    assert_eq!(bytes, 4 * 65536 + 12);
}

#[test]
fn asd_legacy_oversized_paste_refuses_without_copy_or_partial_native_input() {
    use std::sync::atomic::Ordering;
    let mut f = AsdLegacyPasteFixture::new();
    for bytes in [300 * 1024, 1024 * 1024 + 123, 1300 * 1024, 2 * 1024 * 1024] {
        let text = "Y".repeat(bytes); // Caller owns the public test input.
        let before = crate::transport_memory::global().used.load(Ordering::Acquire);
        let at = std::time::Instant::now();
        let (result, largest) = crate::wire_json::allocation_probe::measure(||
            crate::input_observation::run(|| crate::input::send_paste_to_active(f.app.as_mut().unwrap(), &text)));
        assert!(result.is_err());
        assert!(at.elapsed() < std::time::Duration::from_millis(250));
        assert!(largest <= 65536, "oversized paste was copied before admission: {}", largest);
        assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), before);
    }
    f.release();
    let mut bytes = 0;
    while bytes < 3 * 65536 { bytes = f.progress.recv_timeout(std::time::Duration::from_secs(2)).unwrap(); }
    // A new legal operation can proceed after the refused operations.
    crate::input_observation::run(|| crate::input::send_paste_to_active(f.app.as_mut().unwrap(), "OK")).unwrap();
    while bytes < 3 * 65536 + 14 { bytes = f.progress.recv_timeout(std::time::Duration::from_secs(2)).unwrap(); }
    assert_eq!(bytes, 3 * 65536 + 14);
}
impl Drop for AsdLegacyPasteFixture {
    fn drop(&mut self) {
        drop(self.app.take()); self.release();
        self.retired.recv_timeout(std::time::Duration::from_secs(2)).unwrap();
    }
}
#[test]
fn asd_legacy_whole_paste_refuses_before_an_open_bracket_or_payload_is_queued() {
    use std::sync::atomic::Ordering;
    let mut f = AsdLegacyPasteFixture::new();
    let before = crate::transport_memory::global().used.load(Ordering::Acquire);
    let text = "Y".repeat(65536);
    let result = crate::input_observation::run(||
        crate::input::send_paste_to_active(f.app.as_mut().unwrap(), &text));
    assert!(result.is_err(), "paste unexpectedly fit into only 64KiB spare capacity");
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), before,
        "failed paste already queued a prefix without its closing bracket");
    f.release();
    let mut bytes = 0;
    while bytes < 3 * 65536 {
        bytes = f.progress.recv_timeout(std::time::Duration::from_secs(2)).unwrap();
    }
    assert_eq!(bytes, 3 * 65536);
}
