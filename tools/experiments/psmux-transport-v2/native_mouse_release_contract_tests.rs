use crate::delivery_ledger::{CompletionWake, Outcome};
use crate::native_mouse::{dispatch, Job};
use crate::native_mouse_release::Scope;
use crate::pane::{spawn_pane_write_queue_with_mouse, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc};
use std::time::Duration;
struct Wake;
impl CompletionWake for Wake {
    fn wake(&self) {}
}
struct Sink {
    entered: Option<mpsc::Sender<()>>,
    release: Option<mpsc::Receiver<()>>,
    end: mpsc::Sender<()>,
}
impl Write for Sink {
    fn write(&mut self, b: &[u8]) -> io::Result<usize> {
        if let Some(tx) = self.entered.take() {
            tx.send(()).unwrap();
        }
        if let Some(rx) = self.release.take() {
            rx.recv_timeout(Duration::from_secs(4)).unwrap();
        }
        Ok(b.len())
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}
impl Drop for Sink {
    fn drop(&mut self) {
        let _ = self.end.send(());
    }
}
fn paste(_: u32, _: &str, _: &std::sync::atomic::AtomicBool) -> PasteInjectResult {
    panic!("paste")
}
fn scope() -> Scope {
    Scope::new([1; 16], 7, 0).unwrap()
}
fn job() -> Job {
    Job::record(17, 3, 4, 0, 0).unwrap()
}
#[test]
fn reserved_release_crosses_full_native_receipt_and_main_admission_without_new_quota_admission() {
    let (tx, entered) = mpsc::channel();
    let (release, rx) = mpsc::channel();
    let (end, ended) = mpsc::channel();
    let mut writer = spawn_pane_write_queue_with_mouse(
        Box::new(Sink {
            entered: Some(tx),
            release: Some(rx),
            end,
        }),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        |pid| {
            assert_eq!(pid, 17);
            Some(0x208)
        },
        |_| crate::native_mouse::Attempt {
            called: true,
            success: true,
            records: 1,
        },
    );
    writer
        .establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    let mut protected = writer
        .reserve_mouse_release(scope(), 17, Arc::new(Wake))
        .unwrap();
    let first = writer.begin_text_delivery(128).unwrap();
    writer.write_all(b"B").unwrap();
    let first = writer.finish_text_delivery(first).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let mut receipts = vec![first];
    for _ in 0..30 {
        let start = writer.begin_mouse_delivery().unwrap();
        writer.write_all(b"P").unwrap();
        assert!(dispatch(&mut *writer, job(), || panic!("bypass")));
        receipts.push(writer.finish_text_delivery(start).unwrap());
    }
    assert!(writer.begin_mouse_delivery().is_err());
    let main_slots: Vec<_> = (0..4)
        .map(|_| crate::input_admission::ordinary().unwrap())
        .collect();
    assert!(crate::input_admission::ordinary().is_none());
    let _main = protected.take_main(scope()).unwrap();
    writer.query_mouse_release(&mut protected, scope()).unwrap();
    assert!(protected.mode().is_none());
    release.send(()).unwrap();
    let until = std::time::Instant::now() + Duration::from_secs(2);
    while protected.mode().is_none() && std::time::Instant::now() < until {
        std::thread::yield_now();
    }
    assert_eq!(protected.mode().unwrap().unwrap().mode, Some(0x208));
    let (start, mode) = writer.begin_mouse_release(&mut protected, scope()).unwrap();
    assert_eq!(mode.pid, 17);
    assert!(dispatch(&mut *writer, job(), || panic!("release bypass")));
    let completed = writer.finish_text_delivery(start).unwrap();
    assert_eq!(
        completed.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::Written { queued_items: 1 })
    );
    for ticket in receipts {
        assert!(matches!(
            ticket.wait_timeout(Duration::from_secs(2)),
            Some(Outcome::Written { .. })
        ));
    }
    drop(completed);
    drop(main_slots);
    drop(protected);
    drop(writer);
    ended.recv_timeout(Duration::from_secs(2)).unwrap();
}
