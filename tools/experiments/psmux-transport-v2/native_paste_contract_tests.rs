// Exact original queue/remainder with public data and controlled native calls.
use crate::delivery_ledger::{Outcome, Refusal};
use crate::native_paste_budget::WORKSPACE;
use crate::pane::{spawn_pane_write_queue_with, InjectPaste, PasteInjectResult};
use std::io::{self, Write};
use std::sync::atomic::Ordering;
use std::sync::{mpsc, Arc, Mutex};
use std::time::Duration;

struct Sink {
    data: Arc<Mutex<Vec<u8>>>,
    entered: Option<mpsc::Sender<()>>,
    release: Option<mpsc::Receiver<()>>,
    ended: mpsc::Sender<()>,
}
impl Write for Sink {
    fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
        if let Some(tx) = self.entered.take() {
            tx.send(()).unwrap();
        }
        if let Some(rx) = self.release.take() {
            rx.recv_timeout(Duration::from_secs(3))
                .map_err(|_| io::ErrorKind::TimedOut)?;
        }
        self.data.lock().unwrap().extend_from_slice(bytes);
        Ok(bytes.len())
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}
impl Drop for Sink {
    fn drop(&mut self) {
        let _ = self.ended.send(());
    }
}
fn sink(data: Arc<Mutex<Vec<u8>>>) -> (Sink, mpsc::Receiver<()>) {
    let (tx, rx) = mpsc::channel();
    (
        Sink {
            data,
            entered: None,
            release: None,
            ended: tx,
        },
        rx,
    )
}
fn fallback(_: u32, _: &str, _: &std::sync::atomic::AtomicBool) -> PasteInjectResult {
    PasteInjectResult {
        consumed: 0,
        complete: false,
    }
}

#[test]
fn complete_maximum_paste_keeps_markers_and_the_following_key_in_one_fifo() {
    let data = Arc::new(Mutex::new(Vec::new()));
    let (inner, ended) = sink(data.clone());
    let mut writer = spawn_pane_write_queue_with(Box::new(inner), Arc::new(fallback));
    let before = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"BEFORE").unwrap();
    let before = writer.finish_text_delivery(before).unwrap();
    let paste = "X".repeat(65536);
    let start = writer.begin_paste_delivery(paste.len()).unwrap();
    assert!(crate::input::write_paste_remainder(
        &mut *writer,
        &paste,
        0,
        true
    ));
    let ticket = writer.finish_text_delivery(start).unwrap();
    let after = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"AFTER").unwrap();
    let after = writer.finish_text_delivery(after).unwrap();
    assert_eq!(
        before.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(
        ticket.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 2 })
    );
    assert_eq!(
        after.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    let expected = [
        b"BEFORE\x1b[200~".as_slice(),
        paste.as_bytes(),
        b"\x1b[201~AFTER",
    ]
    .concat();
    assert_eq!(*data.lock().unwrap(), expected);
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn a_maximum_paste_refuses_before_open_marker_when_two_parts_cannot_fit() {
    let data = Arc::new(Mutex::new(Vec::new()));
    let (mut inner, ended) = sink(data.clone());
    let (tx, entered) = mpsc::channel();
    let (release, rx) = mpsc::channel();
    inner.entered = Some(tx);
    inner.release = Some(rx);
    let mut writer = spawn_pane_write_queue_with(Box::new(inner), Arc::new(fallback));
    let old = writer.begin_delivery().unwrap();
    for _ in 0..3 {
        writer.write_all(&vec![b'B'; 65536]).unwrap();
    }
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    assert!(matches!(
        writer.begin_paste_delivery(65536),
        Err(Refusal::Resource)
    ));
    let old = writer.finish_delivery(old).unwrap();
    release.send(()).unwrap();
    assert_eq!(
        old.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 3 })
    );
    assert_eq!(data.lock().unwrap().len(), 3 * 65536);
    assert!(!data.lock().unwrap().contains(&0x1b));
    // Admission refusal did not poison or begin a partial paste.
    let next = writer.begin_paste_delivery(5).unwrap();
    assert!(crate::input::write_paste_remainder(
        &mut *writer,
        "hello",
        0,
        true
    ));
    let next = writer.finish_text_delivery(next).unwrap();
    assert_eq!(
        next.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn partial_injection_fallback_never_replays_consumed_unicode_or_crlf() {
    // Offsets are in original UTF8 payload, not normalized bytes/UTF16 units.
    let text = "界🐈\r\nY";
    let expected = "\x1b[200~界🐈\rY\x1b[201~";
    for (consumed, prefix) in [
        (0, ""),
        (6, "\x1b[200~"),
        (13, "\x1b[200~界🐈"),
        (15, "\x1b[200~界🐈\r"),
        (22, expected),
    ] {
        let data = Arc::new(Mutex::new(Vec::new()));
        let (inner, ended) = sink(data.clone());
        let console = data.clone();
        let inject = Arc::new(move |_: u32, _: &str, _: &std::sync::atomic::AtomicBool| {
            console.lock().unwrap().extend_from_slice(prefix.as_bytes());
            PasteInjectResult {
                consumed,
                complete: consumed == 22,
            }
        });
        let mut writer = spawn_pane_write_queue_with(Box::new(inner), inject);
        let start = writer.begin_paste_delivery(text.len()).unwrap();
        assert!(writer
            .queue_inject_paste(InjectPaste {
                pid: 1,
                text: text.to_string(),
                normalize: true
            })
            .is_ok());
        let ticket = writer.finish_text_delivery(start).unwrap();
        assert_eq!(
            ticket.wait_timeout(Duration::from_secs(2)),
            Some(Outcome::Written { queued_items: 1 })
        );
        assert_eq!(*data.lock().unwrap(), expected.as_bytes());
        drop(writer);
        ended.recv_timeout(Duration::from_secs(2)).unwrap();
    }
}

#[test]
fn closed_owner_does_not_refund_inflight_paste_or_claim_cancellation() {
    let pool = crate::transport_memory::global();
    let baseline = pool.used.load(Ordering::Acquire);
    let data = Arc::new(Mutex::new(Vec::new()));
    let (mut inner, ended) = sink(data.clone());
    let (tx, entered) = mpsc::channel();
    let (release, rx) = mpsc::channel();
    inner.entered = Some(tx);
    inner.release = Some(rx);
    let mut writer = spawn_pane_write_queue_with(Box::new(inner), Arc::new(fallback));
    let start = writer.begin_paste_delivery(65536).unwrap();
    assert!(crate::input::write_paste_remainder(
        &mut *writer,
        &"X".repeat(65536),
        0,
        true
    ));
    let ticket = writer.finish_text_delivery(start).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    drop(writer);
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
    assert!(pool.used.load(Ordering::Acquire) >= baseline + 65536 + WORKSPACE);
    release.send(()).unwrap();
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
    assert_eq!(data.lock().unwrap().len(), 65536);
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
    drop(ticket);
    // The worker's per-input hold is released before the inner sink drops.
    assert_eq!(pool.used.load(Ordering::Acquire), baseline);
}
