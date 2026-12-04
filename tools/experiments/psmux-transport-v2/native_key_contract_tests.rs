use crate::delivery_ledger::{Outcome, Stage};
use crate::native_key::{dispatch, Attempt, Job, Key};
use crate::pane::{spawn_pane_write_queue_with_console, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc, Mutex};
use std::time::Duration;

struct Sink {
    data: Arc<Mutex<Vec<u8>>>,
    entered: Option<mpsc::Sender<()>>,
    release: Option<mpsc::Receiver<()>>,
    ended: mpsc::Sender<()>,
}
impl Write for Sink {
    fn write(&mut self, data: &[u8]) -> io::Result<usize> {
        if let Some(tx) = self.entered.take() {
            tx.send(()).unwrap();
        }
        if let Some(rx) = self.release.take() {
            rx.recv_timeout(Duration::from_secs(3))
                .map_err(|_| io::ErrorKind::TimedOut)?;
        }
        self.data.lock().unwrap().extend_from_slice(data);
        Ok(data.len())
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
fn fallback(_: u32, _: &str, _: &std::sync::atomic::AtomicBool) -> PasteInjectResult {
    PasteInjectResult {
        consumed: 0,
        complete: false,
    }
}
fn job() -> Job {
    Job::new(1, Key::Character('c'), true, false, true, b"F").unwrap()
}

#[test]
fn console_job_waits_behind_previous_bytes_and_completion_waits_for_actual_api() {
    let data = Arc::new(Mutex::new(Vec::new()));
    let (tx, entered) = mpsc::channel();
    let (release, rx) = mpsc::channel();
    let (done, ended) = mpsc::channel();
    let inner = Sink {
        data: data.clone(),
        entered: Some(tx),
        release: Some(rx),
        ended: done,
    };
    let events = data.clone();
    let (called, saw_call) = mpsc::channel();
    let mut writer =
        spawn_pane_write_queue_with_console(Box::new(inner), Arc::new(fallback), move |_| {
            called.send(()).unwrap();
            events.lock().unwrap().extend_from_slice(b"N");
            Attempt {
                called: true,
                success: true,
                records: 2,
            }
        });
    let first = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"B").unwrap();
    let first = writer.finish_text_delivery(first).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let key = writer.begin_text_delivery(128).unwrap();
    assert!(dispatch(&mut *writer, job(), || panic!(
        "Main bypassed FIFO"
    )));
    let key = writer.finish_text_delivery(key).unwrap();
    assert!(saw_call.try_recv().is_err());
    assert_eq!(key.try_result(), None);
    let after = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"A").unwrap();
    let after = writer.finish_text_delivery(after).unwrap();
    release.send(()).unwrap();
    assert_eq!(
        first.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(
        key.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(
        after.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    assert_eq!(*data.lock().unwrap(), b"BNA");
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn only_known_empty_console_results_fall_back_and_uncertainty_does_not_poison_pipe() {
    for (attempt, expected, success) in [
        (Attempt::not_called(), b"FA".as_slice(), true),
        (
            Attempt {
                called: true,
                success: true,
                records: 0,
            },
            b"FA",
            true,
        ),
        (
            Attempt {
                called: true,
                success: true,
                records: 2,
            },
            b"A",
            true,
        ),
        (
            Attempt {
                called: true,
                success: true,
                records: 1,
            },
            b"A",
            false,
        ),
        (
            Attempt {
                called: true,
                success: false,
                records: 0,
            },
            b"A",
            false,
        ),
        (
            Attempt {
                called: true,
                success: false,
                records: 1,
            },
            b"A",
            false,
        ),
    ] {
        let data = Arc::new(Mutex::new(Vec::new()));
        let (done, ended) = mpsc::channel();
        let inner = Sink {
            data: data.clone(),
            entered: None,
            release: None,
            ended: done,
        };
        let mut writer =
            spawn_pane_write_queue_with_console(Box::new(inner), Arc::new(fallback), move |_| {
                attempt
            });
        let start = writer.begin_text_delivery(128).unwrap();
        assert!(dispatch(&mut *writer, job(), || panic!("direct path")));
        let ticket = writer.finish_text_delivery(start).unwrap();
        let result = ticket.wait_timeout(Duration::from_secs(2));
        if success {
            assert_eq!(result, Some(Outcome::Written { queued_items: 1 }));
        } else {
            assert!(matches!(
                result,
                Some(Outcome::Failed {
                    stage: Stage::ConsoleWrite,
                    ..
                })
            ));
        }
        let next = writer.begin_text_delivery(128).unwrap();
        writer.write_all(b"A").unwrap();
        let next = writer.finish_text_delivery(next).unwrap();
        assert_eq!(
            next.wait_timeout(Duration::from_secs(2)),
            Some(Outcome::Written { queued_items: 1 })
        );
        assert_eq!(*data.lock().unwrap(), expected);
        drop(writer);
        ended.recv_timeout(Duration::from_secs(2)).unwrap();
    }
}

#[test]
fn blocked_console_api_keeps_ownership_while_an_independent_pane_progresses() {
    use std::sync::atomic::Ordering;
    let pool = crate::transport_memory::global();
    let baseline = pool.used.load(Ordering::Acquire);
    let data = Arc::new(Mutex::new(Vec::new()));
    let (done, ended) = mpsc::channel();
    let inner = Sink {
        data,
        entered: None,
        release: None,
        ended: done,
    };
    let (tx, entered) = mpsc::channel();
    let (release, rx) = mpsc::channel();
    let mut writer =
        spawn_pane_write_queue_with_console(Box::new(inner), Arc::new(fallback), move |_| {
            tx.send(()).unwrap();
            rx.recv_timeout(Duration::from_secs(3)).unwrap();
            Attempt {
                called: true,
                success: true,
                records: 2,
            }
        });
    let start = writer.begin_text_delivery(128).unwrap();
    assert!(dispatch(&mut *writer, job(), || panic!("Main API")));
    let ticket = writer.finish_text_delivery(start).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    assert_eq!(ticket.try_result(), None);
    let (done2, ended2) = mpsc::channel();
    let inner2 = Sink {
        data: Arc::new(Mutex::new(Vec::new())),
        entered: None,
        release: None,
        ended: done2,
    };
    let mut peer =
        spawn_pane_write_queue_with_console(Box::new(inner2), Arc::new(fallback), |_| {
            panic!("unexpected peer console call")
        });
    let p = peer.begin_text_delivery(128).unwrap();
    peer.write_all(b"peer").unwrap();
    assert_eq!(
        peer.finish_text_delivery(p)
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
    drop(ticket);
    assert_eq!(pool.used.load(Ordering::Acquire), baseline);
}
