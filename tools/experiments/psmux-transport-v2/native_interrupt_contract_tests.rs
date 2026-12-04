use crate::delivery_ledger::Outcome;
use crate::pane::{spawn_pane_write_queue_with_routes, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc, Mutex};
use std::time::Duration;

struct Sink {
    bytes: Arc<Mutex<Vec<u8>>>,
    entered: Option<mpsc::Sender<()>>,
    release: Option<mpsc::Receiver<()>>,
    ended: mpsc::Sender<()>,
}
impl Write for Sink {
    fn write(&mut self, b: &[u8]) -> io::Result<usize> {
        if let Some(tx) = self.entered.take() {
            tx.send(()).unwrap();
        }
        if let Some(rx) = self.release.take() {
            rx.recv_timeout(Duration::from_secs(3))
                .map_err(|_| io::ErrorKind::TimedOut)?;
        }
        self.bytes.lock().unwrap().extend_from_slice(b);
        Ok(b.len())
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
fn paste(_: u32, _: &str, _: &std::sync::atomic::AtomicBool) -> PasteInjectResult {
    panic!("paste outside interrupt test")
}

#[test]
fn interrupt_router_and_single_etx_share_the_original_fifo_position() {
    let data = Arc::new(Mutex::new(Vec::new()));
    let (entered_tx, entered) = mpsc::channel();
    let (release, release_rx) = mpsc::channel();
    let (done, ended) = mpsc::channel();
    let (called, call_rx) = mpsc::channel();
    let inner = Sink {
        bytes: data.clone(),
        entered: Some(entered_tx),
        release: Some(release_rx),
        ended: done,
    };
    let trace = data.clone();
    let mut writer = spawn_pane_write_queue_with_routes(
        Box::new(inner),
        Arc::new(paste),
        |_| panic!("key API"),
        move |pid| {
            assert_eq!(pid, 17);
            called.send(()).unwrap();
            trace.lock().unwrap().push(b'R');
            crate::native_interrupt::Attempt::signal(true, true)
        },
    );
    let before = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"B").unwrap();
    let before = writer.finish_text_delivery(before).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let key = writer.begin_text_delivery(128).unwrap();
    assert!(crate::native_interrupt::dispatch(&mut *writer, 17));
    let key = writer.finish_text_delivery(key).unwrap();
    assert!(call_rx.try_recv().is_err());
    assert_eq!(key.try_result(), None);
    let after = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"A").unwrap();
    let after = writer.finish_text_delivery(after).unwrap();
    release.send(()).unwrap();
    for ticket in [before, key, after] {
        assert_eq!(
            ticket.wait_timeout(Duration::from_secs(2)),
            Some(Outcome::Written { queued_items: 1 })
        );
    }
    assert_eq!(*data.lock().unwrap(), b"BR\x03A");
    assert!(call_rx.try_recv().is_ok());
    assert!(call_rx.try_recv().is_err());
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn closing_a_blocked_router_keeps_ownership_and_does_not_start_late_etx() {
    use std::sync::atomic::Ordering;
    let pool = crate::transport_memory::global();
    let baseline = pool.used.load(Ordering::Acquire);
    let data = Arc::new(Mutex::new(Vec::new()));
    let (done, ended) = mpsc::channel();
    let (call, entered) = mpsc::channel();
    let (release, release_rx) = mpsc::channel();
    let inner = Sink {
        bytes: data.clone(),
        entered: None,
        release: None,
        ended: done,
    };
    let mut writer = spawn_pane_write_queue_with_routes(
        Box::new(inner),
        Arc::new(paste),
        |_| panic!("key API"),
        move |_| {
            call.send(()).unwrap();
            release_rx.recv_timeout(Duration::from_secs(3)).unwrap();
            crate::native_interrupt::Attempt::signal(true, true)
        },
    );
    let start = writer.begin_text_delivery(128).unwrap();
    assert!(crate::native_interrupt::dispatch(&mut *writer, 17));
    let ticket = writer.finish_text_delivery(start).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    assert_eq!(ticket.try_result(), None);
    // A separate original pane must still progress while this API is blocked.
    let (done2, ended2) = mpsc::channel();
    let inner2 = Sink {
        bytes: Arc::new(Mutex::new(Vec::new())),
        entered: None,
        release: None,
        ended: done2,
    };
    let mut peer = spawn_pane_write_queue_with_routes(
        Box::new(inner2),
        Arc::new(paste),
        |_| panic!("peer key"),
        |_| panic!("peer router"),
    );
    let start = peer.begin_text_delivery(128).unwrap();
    peer.write_all(b"peer").unwrap();
    assert_eq!(
        peer.finish_text_delivery(start)
            .unwrap()
            .wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    drop(peer);
    ended2.recv_timeout(Duration::from_secs(2)).unwrap();
    drop(writer);
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
    assert!(pool.used.load(Ordering::Acquire) >= baseline + 128);
    release.send(()).unwrap();
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
    assert!(
        data.lock().unwrap().is_empty(),
        "closed pane received late ETX"
    );
    drop(ticket);
    assert_eq!(pool.used.load(Ordering::Acquire), baseline);
}

#[test]
fn only_confirmed_routes_write_one_etx_and_local_uncertainty_does_not_poison_pipe() {
    use crate::delivery_ledger::Stage;
    use crate::native_interrupt::Attempt;
    use std::sync::atomic::{AtomicUsize, Ordering};
    for (attempt, expected) in [
        (Attempt::skipped(true), true),
        (Attempt::signal(true, true), true),
        (Attempt::skipped(false), false),
        (Attempt::signal(false, true), false),
        (Attempt::signal(true, false), false),
    ] {
        let data = Arc::new(Mutex::new(Vec::new()));
        let (done, ended) = mpsc::channel();
        let inner = Sink {
            bytes: data.clone(),
            entered: None,
            release: None,
            ended: done,
        };
        let count = Arc::new(AtomicUsize::new(0));
        let calls = count.clone();
        let mut writer = spawn_pane_write_queue_with_routes(
            Box::new(inner),
            Arc::new(paste),
            |_| panic!("key API"),
            move |_| {
                calls.fetch_add(1, Ordering::Relaxed);
                attempt
            },
        );
        // No prepaid v2 operation: no new routing or injected byte is allowed.
        assert!(!crate::native_interrupt::dispatch(&mut *writer, 17));
        assert_eq!(count.load(Ordering::Relaxed), 0);
        let start = writer.begin_text_delivery(128).unwrap();
        assert!(crate::native_interrupt::dispatch(&mut *writer, 17));
        let result = writer
            .finish_text_delivery(start)
            .unwrap()
            .wait_timeout(Duration::from_secs(2));
        if expected {
            assert_eq!(result, Some(Outcome::Written { queued_items: 1 }));
        } else {
            assert!(matches!(
                result,
                Some(Outcome::Failed {
                    stage: Stage::ConsoleControl,
                    ..
                })
            ));
        }
        let start = writer.begin_text_delivery(128).unwrap();
        writer.write_all(b"A").unwrap();
        assert_eq!(
            writer
                .finish_text_delivery(start)
                .unwrap()
                .wait_timeout(Duration::from_secs(2)),
            Some(Outcome::Written { queued_items: 1 })
        );
        assert_eq!(
            *data.lock().unwrap(),
            if expected { b"\x03A".as_slice() } else { b"A" }
        );
        assert_eq!(count.load(Ordering::Relaxed), 1);
        drop(writer);
        ended.recv_timeout(Duration::from_secs(2)).unwrap();
    }
}
