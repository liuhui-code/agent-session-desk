// Public synthetic bytes only. A native call can block after queue acceptance.
use crate::delivery_ledger::{Outcome, Stage};
use crate::pane::{spawn_pane_write_queue_with, PaneInputSink, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc};
use std::time::Duration;

struct Sink {
    entered: Option<mpsc::Sender<()>>,
    unblock: mpsc::Receiver<()>,
    ended: mpsc::Sender<usize>,
    progress: mpsc::Sender<usize>,
    bytes: usize,
}
impl Write for Sink {
    fn write(&mut self, data: &[u8]) -> io::Result<usize> {
        if let Some(tx) = self.entered.take() {
            let _ = tx.send(());
            self.unblock
                .recv_timeout(Duration::from_secs(3))
                .map_err(|_| io::Error::from(io::ErrorKind::TimedOut))?;
        }
        self.bytes += data.len();
        let _ = self.progress.send(self.bytes);
        Ok(data.len())
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}
impl Drop for Sink {
    fn drop(&mut self) {
        let _ = self.ended.send(self.bytes);
    }
}
struct Fixture {
    writer: Option<Box<dyn PaneInputSink>>,
    entered: mpsc::Receiver<()>,
    unblock: Option<mpsc::Sender<()>>,
    ended: mpsc::Receiver<usize>,
    progress: mpsc::Receiver<usize>,
}
impl Fixture {
    fn new() -> Self {
        let (tx, entered) = mpsc::channel();
        let (unblock, rx) = mpsc::channel();
        let (done, ended) = mpsc::channel();
        let (progress, seen) = mpsc::channel();
        let inner = Sink {
            entered: Some(tx),
            unblock: rx,
            ended: done,
            progress,
            bytes: 0,
        };
        let writer = spawn_pane_write_queue_with(
            Box::new(inner),
            Arc::new(|_, _, _| PasteInjectResult {
                consumed: 0,
                complete: false,
            }),
        );
        Self {
            writer: Some(writer),
            entered,
            unblock: Some(unblock),
            ended,
            progress: seen,
        }
    }
    fn release(&mut self) {
        if let Some(tx) = self.unblock.take() {
            let _ = tx.send(());
        }
    }
}
impl Drop for Fixture {
    fn drop(&mut self) {
        drop(self.writer.take());
        self.release();
        let _ = self.ended.recv_timeout(Duration::from_secs(2));
    }
}

#[test]
fn tracked_native_payload_budget_includes_blocked_write_and_refuses_before_copying_more() {
    let mut f = Fixture::new();
    let block = vec![b'X'; 64 * 1024];
    let start = f.writer.as_mut().unwrap().begin_delivery().unwrap();
    f.writer.as_mut().unwrap().write_all(&block).unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    for _ in 0..3 {
        f.writer.as_mut().unwrap().write_all(&block).unwrap();
    }
    let held = crate::transport_memory::global()
        .used
        .load(std::sync::atomic::Ordering::Acquire);
    assert!(
        held >= 4 * 64 * 1024,
        "in-flight native payload was not retained in pool"
    );
    let result = f.writer.as_mut().unwrap().write_all(&block);
    assert!(
        result.is_err(),
        "blocked native writer accepted >256KiB retained payload"
    );
    assert_eq!(
        crate::transport_memory::global()
            .used
            .load(std::sync::atomic::Ordering::Acquire),
        held
    );
    let ticket = f.writer.as_mut().unwrap().finish_delivery(start).unwrap();
    f.release();
    assert!(matches!(
        ticket.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Failed {
            stage: Stage::QueueAdmission,
            ..
        })
    ));
    for _ in 0..4 {
        if f.progress.recv_timeout(Duration::from_secs(2)).unwrap() == 4 * 64 * 1024 {
            break;
        }
    }
    // A resource refusal is not a licence to fall back/replay after the
    // native consumer creates space. Only an explicit new scope may proceed.
    assert!(f.writer.as_mut().unwrap().write_all(b"fallback").is_err());
    f.writer.as_mut().unwrap().end_delivery_tracking().unwrap();
    let next = f.writer.as_mut().unwrap().begin_delivery().unwrap();
    f.writer.as_mut().unwrap().write_all(b"Z").unwrap();
    assert!(matches!(
        f.writer
            .as_mut()
            .unwrap()
            .finish_delivery(next)
            .unwrap()
            .wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { .. })
    ));
    drop(f.writer.take());
    assert_eq!(
        f.ended.recv_timeout(Duration::from_secs(2)).unwrap(),
        4 * 64 * 1024 + 1
    );
}

#[test]
fn queued_paste_owns_one_paid_string_and_refusal_cannot_fall_back_to_pipe() {
    let mut f = Fixture::new();
    let block = vec![b'P'; 64 * 1024];
    let start = f.writer.as_mut().unwrap().begin_delivery().unwrap();
    f.writer.as_mut().unwrap().write_all(&block).unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let paste = || crate::pane::InjectPaste {
        pid: 1,
        text: String::from_utf8(block.clone()).unwrap(),
        normalize: true,
    };
    for _ in 0..3 {
        assert!(f
            .writer
            .as_mut()
            .unwrap()
            .queue_inject_paste(paste())
            .is_ok())
    }
    let job = paste();
    let original = job.text.as_ptr();
    let returned = f
        .writer
        .as_mut()
        .unwrap()
        .queue_inject_paste(job)
        .err()
        .unwrap();
    assert!(returned.text.as_ptr() == original);
    // Exercise the actual paste remainder against the same refusing writer.
    assert!(!crate::input::write_paste_remainder(
        &mut **f.writer.as_mut().unwrap(),
        &returned.text,
        0,
        true
    ));
    let ticket = f.writer.as_mut().unwrap().finish_delivery(start).unwrap();
    f.release();
    let expected = 4 * 64 * 1024 + 3 * 12;
    let mut total = 0;
    for _ in 0..32 {
        total = f.progress.recv_timeout(Duration::from_secs(2)).unwrap();
        if total == expected {
            break;
        }
    }
    assert_eq!(total, expected);
    assert!(matches!(
        ticket.try_result(),
        Some(Outcome::Failed {
            stage: Stage::QueueAdmission,
            ..
        })
    ));
    drop(f.writer.take());
    assert_eq!(
        f.ended.recv_timeout(Duration::from_secs(2)).unwrap(),
        expected
    );
}

#[test]
fn scope_replacement_cannot_refund_native_work_still_blocked_and_peer_keeps_progressing() {
    let mut f = Fixture::new();
    let block = vec![b'Q'; 64 * 1024];
    let old = f.writer.as_mut().unwrap().begin_delivery().unwrap();
    f.writer.as_mut().unwrap().write_all(&block).unwrap();
    let old = f.writer.as_mut().unwrap().finish_delivery(old).unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    f.writer.as_mut().unwrap().end_delivery_tracking().unwrap();
    let fresh = f.writer.as_mut().unwrap().begin_delivery().unwrap();
    for _ in 0..3 {
        f.writer.as_mut().unwrap().write_all(&block).unwrap()
    }
    assert!(f.writer.as_mut().unwrap().write_all(&block).is_err());
    assert_eq!(old.try_result(), Some(Outcome::ClosedUncertain));
    let fresh = f.writer.as_mut().unwrap().finish_delivery(fresh).unwrap();
    let mut peer = Fixture::new();
    peer.release();
    let p = peer.writer.as_mut().unwrap().begin_delivery().unwrap();
    peer.writer.as_mut().unwrap().write_all(b"peer").unwrap();
    assert!(matches!(
        peer.writer
            .as_mut()
            .unwrap()
            .finish_delivery(p)
            .unwrap()
            .wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { .. })
    ));
    f.release();
    for _ in 0..4 {
        if f.progress.recv_timeout(Duration::from_secs(2)).unwrap() == 4 * 64 * 1024 {
            break;
        }
    }
    assert!(matches!(
        fresh.try_result(),
        Some(Outcome::Failed {
            stage: Stage::QueueAdmission,
            ..
        })
    ));
    assert_eq!(old.try_result(), Some(Outcome::ClosedUncertain));
    drop(f.writer.take());
    assert_eq!(
        f.ended.recv_timeout(Duration::from_secs(2)).unwrap(),
        4 * 64 * 1024
    );
}

#[test]
fn older_native_failure_wins_over_new_scope_admission_failure_before_worker_rebinds() {
    struct Failed(mpsc::Sender<()>);
    impl Write for Failed {
        fn write(&mut self, _: &[u8]) -> io::Result<usize> {
            Err(io::ErrorKind::BrokenPipe.into())
        }
        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }
    impl Drop for Failed {
        fn drop(&mut self) {
            let _ = self.0.send(());
        }
    }
    struct Cleanup {
        writer: Option<Box<dyn PaneInputSink>>,
        release: Option<mpsc::Sender<()>>,
        done: mpsc::Receiver<()>,
    }
    impl Drop for Cleanup {
        fn drop(&mut self) {
            drop(self.writer.take());
            if let Some(tx) = self.release.take() {
                let _ = tx.send(());
            }
            let _ = self.done.recv_timeout(Duration::from_secs(2));
        }
    }
    let (started, seen) = mpsc::channel();
    let (release, wait) = mpsc::channel();
    let wait = std::sync::Mutex::new(wait);
    let injector = Arc::new(move |_, _: &str, _: &std::sync::atomic::AtomicBool| {
        let _ = started.send(());
        let _ = wait.lock().unwrap().recv_timeout(Duration::from_secs(3));
        PasteInjectResult {
            consumed: 0,
            complete: false,
        }
    });
    let (ended, done) = mpsc::channel();
    let writer = spawn_pane_write_queue_with(Box::new(Failed(ended)), injector);
    let mut own = Cleanup {
        writer: Some(writer),
        release: Some(release),
        done,
    };
    let writer = own.writer.as_mut().unwrap();
    let old = writer.begin_delivery().unwrap();
    writer.write_all(b"fail").unwrap();
    assert!(matches!(
        writer
            .finish_delivery(old)
            .unwrap()
            .wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Failed {
            stage: Stage::PipeWrite,
            ..
        })
    ));
    writer.end_delivery_tracking().unwrap();
    assert!(writer
        .queue_inject_paste(crate::pane::InjectPaste {
            pid: 1,
            text: "hold".into(),
            normalize: true
        })
        .is_ok());
    seen.recv_timeout(Duration::from_secs(2)).unwrap();
    let fresh = writer.begin_delivery().unwrap();
    let observed = crate::input_observation::run(|| writer.write_all(&vec![0; 64 * 1024 + 1]));
    assert_eq!(
        observed.unwrap_err(),
        crate::input_observation::Failure {
            phase: crate::input_observation::Phase::Native,
            kind: io::ErrorKind::BrokenPipe,
        },
        "source connection lost the known native first cause"
    );
    let ticket = writer.finish_delivery(fresh).unwrap();
    assert!(
        matches!(
            ticket.try_result(),
            Some(Outcome::Failed {
                stage: Stage::PipeWrite,
                ..
            })
        ),
        "later admission masked the prior native failure"
    );
}

#[test]
fn dropping_writer_and_receipt_cannot_refund_a_native_call_still_in_progress() {
    let baseline = crate::transport_memory::tests::quiescent_baseline();
    let mut f = Fixture::new();
    let start = f.writer.as_mut().unwrap().begin_delivery().unwrap();
    f.writer
        .as_mut()
        .unwrap()
        .write_all(&vec![b'C'; 64 * 1024])
        .unwrap();
    let ticket = f.writer.as_mut().unwrap().finish_delivery(start).unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    drop(f.writer.take());
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
    drop(ticket);
    assert!(
        crate::transport_memory::global()
            .used
            .load(std::sync::atomic::Ordering::Acquire)
            >= baseline + 64 * 1024
    );
    f.release();
    assert_eq!(
        f.ended.recv_timeout(Duration::from_secs(2)).unwrap(),
        64 * 1024
    );
    assert_eq!(
        crate::transport_memory::global()
            .used
            .load(std::sync::atomic::Ordering::Acquire),
        baseline
    );
}

#[test]
fn prepaid_text_is_one_write_and_cannot_report_success_for_an_extra_write() {
    let mut f = Fixture::new();
    let start = f.writer.as_mut().unwrap().begin_text_delivery(128).unwrap();
    f.writer
        .as_mut()
        .unwrap()
        .write_all(b"public first")
        .unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    assert!(f
        .writer
        .as_mut()
        .unwrap()
        .write_all(b"must not write")
        .is_err());
    let ticket = f
        .writer
        .as_mut()
        .unwrap()
        .finish_text_delivery(start)
        .unwrap();
    assert!(matches!(
        ticket.try_result(),
        Some(Outcome::Failed {
            stage: Stage::QueueAdmission,
            ..
        })
    ));
    f.release();
    assert_eq!(f.progress.recv_timeout(Duration::from_secs(2)).unwrap(), 12);
    drop(f.writer.take());
    assert_eq!(f.ended.recv_timeout(Duration::from_secs(2)).unwrap(), 12);
}

#[test]
fn legacy_native_queue_pays_blocked_and_queued_bytes_without_a_delivery_tracker() {
    use std::sync::atomic::Ordering;
    let mut f = Fixture::new();
    let baseline = crate::transport_memory::global().used.load(Ordering::Acquire);
    let block = vec![b'L'; 64 * 1024];
    f.writer.as_mut().unwrap().write_all(&block).unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    for _ in 0..3 { f.writer.as_mut().unwrap().write_all(&block).unwrap(); }
    let held = crate::transport_memory::global().used.load(Ordering::Acquire);
    assert!(held >= baseline + 256 * 1024, "legacy payload escaped native budget");
    assert!(f.writer.as_mut().unwrap().write_all(&block).is_err(),
        "legacy queue retained more than 256KiB");
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), held);
    f.release();
    let mut total = 0;
    while total < 256 * 1024 { total = f.progress.recv_timeout(Duration::from_secs(2)).unwrap(); }
    // A later independent legacy write can proceed once space is available.
    f.writer.as_mut().unwrap().write_all(b"Z").unwrap();
    assert_eq!(f.progress.recv_timeout(Duration::from_secs(2)).unwrap(), 256 * 1024 + 1);
    drop(f.writer.take());
    assert_eq!(f.ended.recv_timeout(Duration::from_secs(2)).unwrap(), 256 * 1024 + 1);
}

#[test]
fn legacy_inject_paste_prepays_retained_string_and_native_workspace_without_a_tracker() {
    use std::sync::atomic::Ordering;
    let mut f = Fixture::new();
    f.writer.as_mut().unwrap().write_all(b"hold").unwrap();
    f.entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let before = crate::transport_memory::global().used.load(Ordering::Acquire);
    let mut text = String::with_capacity(4096);
    text.push('X');
    let capacity = text.capacity();
    assert!(f.writer.as_mut().unwrap().queue_inject_paste(crate::pane::InjectPaste {
        pid: 1, text, normalize: true,
    }).is_ok());
    let held = crate::transport_memory::global().used.load(Ordering::Acquire) - before;
    assert!(held >= capacity + crate::native_paste_budget::WORKSPACE,
        "unscoped injection omitted its retained workspace: {}", held);
}

include!("native_byte_batch_contract_tests.rs");
