use crate::delivery_ledger::{Outcome, Refusal, Stage};
use crate::pane::{spawn_pane_write_queue_with, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc, Mutex};
use std::time::Duration;

struct Controlled {
    started: Option<mpsc::Sender<()>>,
    release: Option<mpsc::Receiver<()>>,
    ended: mpsc::Sender<()>,
    data: Arc<Mutex<Vec<u8>>>,
    failure: bool,
    flush_failure: bool,
}
impl Write for Controlled {
    fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
        if let Some(started) = self.started.take() {
            started.send(()).unwrap();
        }
        if let Some(release) = self.release.take() {
            release.recv_timeout(Duration::from_secs(3)).unwrap();
        }
        if self.failure {
            return Err(io::Error::new(
                io::ErrorKind::BrokenPipe,
                "private synthetic sink details",
            ));
        }
        self.data.lock().unwrap().extend_from_slice(bytes);
        Ok(bytes.len())
    }
    fn flush(&mut self) -> io::Result<()> {
        if self.flush_failure {
            Err(io::Error::from(io::ErrorKind::Other))
        } else {
            Ok(())
        }
    }
}
impl Drop for Controlled {
    fn drop(&mut self) {
        let _ = self.ended.send(());
    }
}
struct Release(Option<mpsc::Sender<()>>);
impl Release {
    fn unblock(&mut self) {
        if let Some(tx) = self.0.take() {
            let _ = tx.send(());
        }
    }
}
impl Drop for Release {
    fn drop(&mut self) {
        self.unblock()
    }
}

#[test]
fn actual_queue_receipt_waits_for_underlying_write_not_server_acceptance() {
    let (started, saw_start) = mpsc::channel();
    let (release, wait_release) = mpsc::channel();
    let mut release = Release(Some(release));
    let (ended, saw_end) = mpsc::channel();
    let data = Arc::new(Mutex::new(Vec::new()));
    let inner = Controlled {
        started: Some(started),
        release: Some(wait_release),
        ended,
        data: data.clone(),
        failure: false,
        flush_failure: false,
    };
    let mut writer = spawn_pane_write_queue_with(
        Box::new(inner),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    let start = writer.begin_delivery().unwrap();
    writer.write_all(b"owned input").unwrap();
    let ticket = writer.finish_delivery(start).unwrap();
    saw_start.recv_timeout(Duration::from_secs(3)).unwrap();
    assert_eq!(
        ticket.wait_timeout(Duration::from_millis(2)),
        None,
        "queued bytes were falsely acknowledged as native write"
    );
    let mut peer = spawn_pane_write_queue_with(
        Box::new(io::sink()),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    let p = peer.begin_delivery().unwrap();
    peer.write_all(b"independent pane").unwrap();
    assert_eq!(
        peer.finish_delivery(p)
            .unwrap()
            .wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(
        ticket.try_result(),
        None,
        "peer progress falsely completed the blocked writer"
    );
    drop(peer);
    release.unblock();
    assert_eq!(
        ticket.wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(*data.lock().unwrap(), b"owned input");
    assert!(
        saw_end.try_recv().is_err(),
        "inner writer was dropped before its pane owner"
    );
    drop(writer);
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
}

#[test]
fn a_receipt_cannot_migrate_to_another_writer_after_input_was_accepted() {
    let inject = Arc::new(
        |_: u32, _: &str, _: &std::sync::atomic::AtomicBool| PasteInjectResult {
            consumed: 0,
            complete: false,
        },
    );
    let mut original = spawn_pane_write_queue_with(Box::new(io::sink()), inject.clone());
    let mut other = spawn_pane_write_queue_with(Box::new(io::sink()), inject);
    let start = original.begin_delivery().unwrap();
    original.write_all(b"only original").unwrap();
    assert!(matches!(
        other.finish_delivery(start),
        Err(Refusal::WrongWriter)
    ));
    assert!(
        matches!(original.begin_delivery(), Err(Refusal::Closed)),
        "accepted input lost its fence but original writer became authorized again"
    );
    let untouched = other.begin_delivery().unwrap();
    let ticket = other.finish_delivery(untouched).unwrap();
    assert_eq!(
        ticket.wait_timeout(Duration::from_secs(3)),
        Some(Outcome::NoQueuedEvidence)
    );
}

#[test]
fn closing_owner_revokes_pending_receipt_without_claiming_native_cancellation() {
    let (started, saw_start) = mpsc::channel();
    let (release, wait_release) = mpsc::channel();
    let mut release = Release(Some(release));
    let (ended, saw_end) = mpsc::channel();
    let data = Arc::new(Mutex::new(Vec::new()));
    let inner = Controlled {
        started: Some(started),
        release: Some(wait_release),
        ended,
        data: data.clone(),
        failure: false,
        flush_failure: false,
    };
    let mut writer = spawn_pane_write_queue_with(
        Box::new(inner),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    let start = writer.begin_delivery().unwrap();
    writer.write_all(b"accepted once").unwrap();
    let ticket = writer.finish_delivery(start).unwrap();
    saw_start.recv_timeout(Duration::from_secs(3)).unwrap();
    drop(writer);
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
    assert!(
        saw_end.try_recv().is_err(),
        "blocking native API was falsely treated as cancelled"
    );
    release.unblock();
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
    assert_eq!(*data.lock().unwrap(), b"accepted once");
    assert_eq!(ticket.try_result(), Some(Outcome::ClosedUncertain));
}

#[test]
fn native_write_and_flush_errors_are_not_reported_as_queue_success() {
    for (failure, flush_failure, stage, kind) in [
        (true, false, Stage::PipeWrite, io::ErrorKind::BrokenPipe),
        (false, true, Stage::Flush, io::ErrorKind::Other),
    ] {
        let (ended, saw_end) = mpsc::channel();
        let inner = Controlled {
            started: None,
            release: None,
            ended,
            data: Arc::new(Mutex::new(Vec::new())),
            failure,
            flush_failure,
        };
        let mut writer = spawn_pane_write_queue_with(
            Box::new(inner),
            Arc::new(|_, _, _| PasteInjectResult {
                consumed: 0,
                complete: false,
            }),
        );
        let start = writer.begin_delivery().unwrap();
        writer.write_all(b"not agent acceptance").unwrap();
        let ticket = writer.finish_delivery(start).unwrap();
        let result = ticket.wait_timeout(Duration::from_secs(3));
        assert_eq!(result, Some(Outcome::Failed { stage, kind }));
        assert!(!format!("{result:?}").contains("private synthetic"));
        assert!(matches!(writer.begin_delivery(), Err(Refusal::Closed)));
        assert!(
            saw_end.try_recv().is_err(),
            "transient write failure dropped the pane's input pipe"
        );
        let mut peer = spawn_pane_write_queue_with(
            Box::new(io::sink()),
            Arc::new(|_, _, _| PasteInjectResult {
                consumed: 0,
                complete: false,
            }),
        );
        let p = peer.begin_delivery().unwrap();
        peer.write_all(b"other pane").unwrap();
        assert_eq!(
            peer.finish_delivery(p)
                .unwrap()
                .wait_timeout(Duration::from_secs(3)),
            Some(Outcome::Written { queued_items: 1 })
        );
        drop(writer);
        saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
    }
}

#[test]
fn queued_injection_and_partial_pipe_fallback_keep_order_and_never_repeat_prefix() {
    let (ended, saw_end) = mpsc::channel();
    let data = Arc::new(Mutex::new(Vec::new()));
    let injected = data.clone();
    let injector = Arc::new(
        move |_: u32, text: &str, _: &std::sync::atomic::AtomicBool| {
            assert_eq!(text, "xy");
            injected.lock().unwrap().extend_from_slice(b"\x1b[200~x");
            PasteInjectResult {
                consumed: 7,
                complete: false,
            }
        },
    );
    let inner = Controlled {
        started: None,
        release: None,
        ended,
        data: data.clone(),
        failure: false,
        flush_failure: false,
    };
    let mut writer = spawn_pane_write_queue_with(Box::new(inner), injector);
    let start = writer.begin_delivery().unwrap();
    writer.write_all(b"A").unwrap();
    assert!(writer
        .queue_inject_paste(crate::pane::InjectPaste {
            pid: 1,
            text: "xy".into(),
            normalize: true
        })
        .is_ok());
    writer.write_all(b"B").unwrap();
    assert_eq!(
        writer
            .finish_delivery(start)
            .unwrap()
            .wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Written { queued_items: 3 })
    );
    assert_eq!(*data.lock().unwrap(), b"A\x1b[200~xy\x1b[201~B");
    drop(writer);
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
}

#[test]
fn partial_injection_with_failed_fallback_flush_cannot_be_acknowledged_written() {
    let (ended, saw_end) = mpsc::channel();
    let inner = Controlled {
        started: None,
        release: None,
        ended,
        data: Arc::new(Mutex::new(Vec::new())),
        failure: false,
        flush_failure: true,
    };
    let mut writer = spawn_pane_write_queue_with(
        Box::new(inner),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 7,
            complete: false,
        }),
    );
    let start = writer.begin_delivery().unwrap();
    assert!(writer
        .queue_inject_paste(crate::pane::InjectPaste {
            pid: 1,
            text: "xy".into(),
            normalize: true
        })
        .is_ok());
    let result = writer
        .finish_delivery(start)
        .unwrap()
        .wait_timeout(Duration::from_secs(3));
    assert_eq!(
        result,
        Some(Outcome::Failed {
            stage: Stage::PasteRemainder,
            kind: io::ErrorKind::Other
        })
    );
    drop(writer);
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
}

#[test]
fn partial_native_write_failure_is_uncertain_and_never_replayed() {
    struct Partial {
        calls: usize,
        data: Arc<Mutex<Vec<u8>>>,
        ended: mpsc::Sender<()>,
    }
    impl Write for Partial {
        fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
            self.calls += 1;
            if self.calls > 1 {
                return Err(io::Error::from(io::ErrorKind::BrokenPipe));
            }
            self.data.lock().unwrap().extend_from_slice(&bytes[..2]);
            Ok(2)
        }
        fn flush(&mut self) -> io::Result<()> {
            Ok(())
        }
    }
    impl Drop for Partial {
        fn drop(&mut self) {
            let _ = self.ended.send(());
        }
    }
    let data = Arc::new(Mutex::new(Vec::new()));
    let (ended, saw_end) = mpsc::channel();
    let inner = Partial {
        calls: 0,
        data: data.clone(),
        ended,
    };
    let mut writer = spawn_pane_write_queue_with(
        Box::new(inner),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    let start = writer.begin_delivery().unwrap();
    writer.write_all(b"input").unwrap();
    let ticket = writer.finish_delivery(start).unwrap();
    assert_eq!(
        ticket.wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Failed {
            stage: Stage::PipeWrite,
            kind: io::ErrorKind::BrokenPipe
        })
    );
    assert!(matches!(writer.begin_delivery(), Err(Refusal::Closed)));
    assert_eq!(*data.lock().unwrap(), b"in");
    drop(writer);
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
    assert_eq!(*data.lock().unwrap(), b"in");
}

#[test]
fn ordered_detach_revokes_old_guard_and_new_scope_keeps_same_inner_writer() {
    let (ended, saw_end) = mpsc::channel();
    let data = Arc::new(Mutex::new(Vec::new()));
    let inner = Controlled {
        started: None,
        release: None,
        ended,
        data: data.clone(),
        failure: false,
        flush_failure: false,
    };
    let mut writer = spawn_pane_write_queue_with(
        Box::new(inner),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    let old = writer.begin_delivery().unwrap();
    writer.write_all(b"old").unwrap();
    writer.end_delivery_tracking().unwrap();
    let fresh = writer.begin_delivery().unwrap();
    assert!(matches!(
        writer.finish_delivery(old),
        Err(Refusal::WrongWriter)
    ));
    writer.write_all(b"fresh").unwrap();
    assert_eq!(
        writer
            .finish_delivery(fresh)
            .unwrap()
            .wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(*data.lock().unwrap(), b"oldfresh");
    writer.end_delivery_tracking().unwrap();
    assert!(saw_end.try_recv().is_err());
    drop(writer);
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
}

#[test]
fn real_native_failure_is_not_cleared_by_starting_a_new_tracking_scope() {
    let (ended, saw_end) = mpsc::channel();
    let inner = Controlled {
        started: None,
        release: None,
        ended,
        data: Arc::new(Mutex::new(Vec::new())),
        failure: true,
        flush_failure: false,
    };
    let mut writer = spawn_pane_write_queue_with(
        Box::new(inner),
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    let first = writer.begin_delivery().unwrap();
    writer.write_all(b"input").unwrap();
    assert!(matches!(
        writer
            .finish_delivery(first)
            .unwrap()
            .wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Failed {
            stage: Stage::PipeWrite,
            ..
        })
    ));
    writer.end_delivery_tracking().unwrap();
    let fresh = writer.begin_delivery().unwrap();
    assert_eq!(
        writer
            .finish_delivery(fresh)
            .unwrap()
            .wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Failed {
            stage: Stage::PipeWrite,
            kind: io::ErrorKind::BrokenPipe
        })
    );
    drop(writer);
    saw_end.recv_timeout(Duration::from_secs(3)).unwrap();
}
