use crate::delivery_ledger::{CompletionWake, Outcome};
use crate::pane::{spawn_pane_write_queue_with_mode, PasteInjectResult};
use std::io::{self, Write};
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::{mpsc, Arc, Mutex};
use std::time::Duration;

struct Wake(AtomicUsize);
impl CompletionWake for Wake {
    fn wake(&self) {
        self.0.fetch_add(1, Ordering::Relaxed);
    }
}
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
    panic!("paste outside probe")
}

#[test]
fn console_query_waits_for_previous_input_and_does_not_count_as_input_written() {
    let data = Arc::new(Mutex::new(Vec::new()));
    let (entered_tx, entered) = mpsc::channel();
    let (release, release_rx) = mpsc::channel();
    let (done, ended) = mpsc::channel();
    let (queried, query_rx) = mpsc::channel();
    let inner = Sink {
        bytes: data.clone(),
        entered: Some(entered_tx),
        release: Some(release_rx),
        ended: done,
    };
    let trace = data.clone();
    let mut writer = spawn_pane_write_queue_with_mode(
        Box::new(inner),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        move |pid| {
            assert_eq!(pid, 17);
            queried.send(()).unwrap();
            trace.lock().unwrap().push(b'Q');
            Some(0x1f8)
        },
    );
    assert!(writer
        .query_console_mode(17, Arc::new(Wake(AtomicUsize::new(0))))
        .is_err());
    writer
        .establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    let before = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"B").unwrap();
    let before = writer.finish_text_delivery(before).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let wake = Arc::new(Wake(AtomicUsize::new(0)));
    let query = writer.query_console_mode(17, wake.clone()).unwrap();
    assert!(query.poll().is_none());
    assert!(query_rx.try_recv().is_err());
    let after = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"A").unwrap();
    let after = writer.finish_text_delivery(after).unwrap();
    release.send(()).unwrap();
    for t in [before, after] {
        assert_eq!(
            t.wait_timeout(Duration::from_secs(2)),
            Some(Outcome::Written { queued_items: 1 })
        );
    }
    let observed = query.poll().unwrap().unwrap();
    assert_eq!(observed.pid, 17);
    assert_eq!(observed.mode, Some(0x1f8));
    assert!(observed.fresh());
    assert_eq!(*data.lock().unwrap(), b"BQA");
    assert_eq!(wake.0.load(Ordering::Relaxed), 1);
    drop(query);
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn abandoned_unstarted_query_never_calls_the_api_and_keeps_capacity_until_drained() {
    let pool = crate::transport_memory::global();
    let baseline = pool.used.load(Ordering::Acquire);
    let (entered_tx, entered) = mpsc::channel();
    let (release, release_rx) = mpsc::channel();
    let (done, ended) = mpsc::channel();
    let inner = Sink {
        bytes: Arc::new(Mutex::new(Vec::new())),
        entered: Some(entered_tx),
        release: Some(release_rx),
        ended: done,
    };
    let mut writer = spawn_pane_write_queue_with_mode(
        Box::new(inner),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        |_| panic!("abandoned query executed"),
    );
    writer
        .establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    let start = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"B").unwrap();
    let before = writer.finish_text_delivery(start).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let query = writer
        .query_console_mode(17, Arc::new(Wake(AtomicUsize::new(0))))
        .unwrap();
    let held = pool.used.load(Ordering::Acquire);
    drop(query);
    assert_eq!(pool.used.load(Ordering::Acquire), held);
    release.send(()).unwrap();
    assert_eq!(
        before.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
    drop(before);
    assert_eq!(pool.used.load(Ordering::Acquire), baseline);
}

#[test]
fn blocked_queries_are_bounded_and_closing_keeps_unfinished_api_ownership() {
    let pool = crate::transport_memory::global();
    let baseline = pool.used.load(Ordering::Acquire);
    let (entered_tx, entered) = mpsc::channel();
    let (release, release_rx) = mpsc::channel();
    let (done, ended) = mpsc::channel();
    let calls = Arc::new(AtomicUsize::new(0));
    let count = calls.clone();
    let inner = Sink {
        bytes: Arc::new(Mutex::new(Vec::new())),
        entered: None,
        release: None,
        ended: done,
    };
    let release_rx = Mutex::new(release_rx);
    let mut writer = spawn_pane_write_queue_with_mode(
        Box::new(inner),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        move |_| {
            assert_eq!(count.fetch_add(1, Ordering::Relaxed), 0);
            entered_tx.send(()).unwrap();
            release_rx
                .lock()
                .unwrap()
                .recv_timeout(Duration::from_secs(3))
                .unwrap();
            None
        },
    );
    writer
        .establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    let wake = Arc::new(Wake(AtomicUsize::new(0)));
    let mut tickets = Vec::new();
    tickets.push(writer.query_console_mode(17, wake.clone()).unwrap());
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    for _ in 1..crate::native_payload::MAX_ITEMS {
        tickets.push(writer.query_console_mode(17, wake.clone()).unwrap());
    }
    assert!(matches!(
        writer.query_console_mode(17, wake.clone()),
        Err(crate::delivery_ledger::Refusal::Resource)
    ));
    // The existing worker of another pane must still service its bytes.
    let (peer_done, peer_ended) = mpsc::channel();
    let peer = Sink {
        bytes: Arc::new(Mutex::new(Vec::new())),
        entered: None,
        release: None,
        ended: peer_done,
    };
    let mut other = crate::pane::spawn_pane_write_queue_with(Box::new(peer), Arc::new(paste));
    let start = other.begin_text_delivery(128).unwrap();
    other.write_all(b"peer").unwrap();
    let receipt = other.finish_text_delivery(start).unwrap();
    assert_eq!(
        receipt.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    drop(other);
    peer_ended.recv_timeout(Duration::from_secs(2)).unwrap();
    drop(receipt);
    drop(writer);
    assert!(matches!(
        tickets[0].poll(),
        Some(Err(crate::delivery_ledger::Refusal::Closed))
    ));
    drop(tickets);
    assert!(pool.used.load(Ordering::Acquire) > baseline);
    release.send(()).unwrap();
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
    assert_eq!(calls.load(Ordering::Relaxed), 1);
    assert_eq!(pool.used.load(Ordering::Acquire), baseline);
}

#[test]
fn later_query_unavailability_keeps_the_original_pipe_failure_even_after_close() {
    struct Broken(mpsc::Sender<()>);
    impl Write for Broken {
        fn write(&mut self, _: &[u8]) -> io::Result<usize> {
            Err(io::ErrorKind::BrokenPipe.into())
        }
        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }
    impl Drop for Broken {
        fn drop(&mut self) {
            let _ = self.0.send(());
        }
    }
    let (done, ended) = mpsc::channel();
    let mut writer = spawn_pane_write_queue_with_mode(
        Box::new(Broken(done)),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        |_| panic!("query must not run on a broken writer"),
    );
    writer
        .establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    let start = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"B").unwrap();
    let prior = writer.finish_text_delivery(start).unwrap();
    assert!(matches!(
        prior.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Failed { .. })
    ));
    let query = writer
        .query_console_mode(17, Arc::new(Wake(AtomicUsize::new(0))))
        .unwrap();
    assert_eq!(
        query.native_failure(),
        Some((
            crate::delivery_ledger::Stage::PipeWrite,
            io::ErrorKind::BrokenPipe
        ))
    );
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
    assert!(matches!(
        query.poll(),
        Some(Err(crate::delivery_ledger::Refusal::Closed))
    ));
    assert_eq!(
        query.native_failure(),
        Some((
            crate::delivery_ledger::Stage::PipeWrite,
            io::ErrorKind::BrokenPipe
        ))
    );
}
