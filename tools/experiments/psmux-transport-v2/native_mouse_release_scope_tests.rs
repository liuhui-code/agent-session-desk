use crate::delivery_ledger::{CompletionWake, Outcome, Refusal};
use crate::native_mouse_release::Scope;
use crate::pane::{spawn_pane_write_queue_with_mouse, PaneInputSink, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc};
use std::time::Duration;
struct Wake;
impl CompletionWake for Wake {
    fn wake(&self) {}
}
struct Sink(mpsc::Sender<()>);
impl Write for Sink {
    fn write(&mut self, b: &[u8]) -> io::Result<usize> {
        Ok(b.len())
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}
impl Drop for Sink {
    fn drop(&mut self) {
        let _ = self.0.send(());
    }
}
fn paste(_: u32, _: &str, _: &std::sync::atomic::AtomicBool) -> PasteInjectResult {
    panic!("paste")
}
fn scope(id: u64) -> Scope {
    Scope::new([1; 16], id, 0).unwrap()
}
fn writer() -> (Box<dyn PaneInputSink>, mpsc::Receiver<()>) {
    let (tx, rx) = mpsc::channel();
    let mut w = spawn_pane_write_queue_with_mouse(
        Box::new(Sink(tx)),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        |_| Some(0x208),
        |_| panic!("no input in scope tests"),
    );
    w.establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    (w, rx)
}
#[test]
fn protected_mode_query_cannot_interleave_an_open_input_operation() {
    let (mut w, end) = writer();
    let mut lease = w
        .reserve_mouse_release(scope(1), 17, Arc::new(Wake))
        .unwrap();
    let start = w.begin_text_delivery(128).unwrap();
    assert!(matches!(
        w.query_mouse_release(&mut lease, scope(1)),
        Err(Refusal::Resource)
    ));
    let ticket = w.finish_text_delivery(start).unwrap();
    assert_eq!(
        ticket.wait_timeout(Duration::from_secs(2)),
        Some(Outcome::NoQueuedEvidence)
    );
    w.query_mouse_release(&mut lease, scope(1)).unwrap();
    drop(lease);
    drop(ticket);
    drop(w);
    end.recv_timeout(Duration::from_secs(2)).unwrap();
}
#[test]
fn foreign_scope_and_writer_do_not_consume_the_original_release() {
    let (mut a, ea) = writer();
    let (mut b, eb) = writer();
    let mut lease = a
        .reserve_mouse_release(scope(1), 17, Arc::new(Wake))
        .unwrap();
    assert!(matches!(
        lease.take_main(scope(2)),
        Err(Refusal::WrongWriter)
    ));
    assert!(matches!(
        lease.take_protocol(scope(2)),
        Err(Refusal::WrongWriter)
    ));
    assert!(matches!(
        b.query_mouse_release(&mut lease, scope(1)),
        Err(Refusal::WrongWriter)
    ));
    assert!(matches!(
        b.begin_mouse_release(&mut lease, scope(1)),
        Err(Refusal::WrongWriter)
    ));
    let _main = lease.take_main(scope(1)).unwrap();
    let protocol = lease.take_protocol(scope(1)).unwrap();
    assert_eq!(protocol.buffer.len(), 4096);
    assert!(matches!(
        lease.take_protocol(scope(1)),
        Err(Refusal::Unavailable)
    ));
    a.query_mouse_release(&mut lease, scope(1)).unwrap();
    drop(lease);
    drop(protocol);
    drop(a);
    drop(b);
    ea.recv_timeout(Duration::from_secs(2)).unwrap();
    eb.recv_timeout(Duration::from_secs(2)).unwrap();
}
#[test]
fn unused_closed_writer_reservations_never_query_or_inject_and_remain_bounded() {
    let pool = crate::transport_memory::global();
    let base = pool.used.load(std::sync::atomic::Ordering::Acquire);
    let (mut w, end) = writer();
    let mut leases: Vec<_> = (1..=crate::input_admission::MAX_RELEASES)
        .map(|i| {
            w.reserve_mouse_release(scope(i as u64), 17, Arc::new(Wake))
                .unwrap()
        })
        .collect();
    assert!(matches!(
        w.reserve_mouse_release(scope(100), 17, Arc::new(Wake)),
        Err(Refusal::Resource)
    ));
    drop(w);
    end.recv_timeout(Duration::from_secs(2)).unwrap();
    assert!(matches!(
        leases[0].take_main(scope(1)),
        Err(Refusal::Closed)
    ));
    assert!(pool.used.load(std::sync::atomic::Ordering::Acquire) > base);
    drop(leases);
    let until = std::time::Instant::now() + Duration::from_secs(2);
    while pool.used.load(std::sync::atomic::Ordering::Acquire) != base
        && std::time::Instant::now() < until
    {
        std::thread::yield_now();
    }
    assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), base);
}
#[test]
fn stale_preparation_is_not_renewed_and_known_tracker_failure_remains_visible() {
    let (mut w, end) = writer();
    let mut lease = w
        .reserve_mouse_release(scope(1), 17, Arc::new(Wake))
        .unwrap();
    let _main = lease.take_main(scope(1)).unwrap();
    w.query_mouse_release(&mut lease, scope(1)).unwrap();
    let until = std::time::Instant::now() + Duration::from_secs(2);
    while lease.mode().is_none() && std::time::Instant::now() < until {
        std::thread::yield_now();
    }
    assert!(lease.mode().unwrap().is_ok());
    std::thread::sleep(crate::native_mode::FRESH + Duration::from_millis(20));
    assert!(matches!(
        w.begin_mouse_release(&mut lease, scope(1)),
        Err(Refusal::Unavailable)
    ));
    assert!(matches!(
        w.query_mouse_release(&mut lease, scope(1)),
        Err(Refusal::Unavailable)
    ));
    w.end_delivery_tracking().unwrap();
    assert_eq!(lease.prior_failure(), Some(Outcome::ClosedUncertain));
    assert!(matches!(
        w.begin_mouse_release(&mut lease, scope(1)),
        Err(Refusal::Closed)
    ));
    drop(lease);
    drop(w);
    end.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn partial_reservation_failure_returns_every_quota_before_any_input() {
    use std::sync::atomic::Ordering;
    let pool = crate::transport_memory::global();
    let (mut w, end) = writer();
    drop(
        w.reserve_mouse_release(scope(1), 17, Arc::new(Wake))
            .unwrap(),
    );
    let current = pool.used.load(Ordering::Acquire);
    let pressure = pool
        .take(crate::transport_memory::LIMIT - current - 4096)
        .unwrap();
    let occupied = pool.used.load(Ordering::Acquire);
    assert!(matches!(
        w.reserve_mouse_release(scope(2), 17, Arc::new(Wake)),
        Err(Refusal::Resource)
    ));
    assert_eq!(pool.used.load(Ordering::Acquire), occupied);
    drop(pressure);
    let mut lease = w
        .reserve_mouse_release(scope(3), 17, Arc::new(Wake))
        .unwrap();
    let _main = lease.take_main(scope(3)).unwrap();
    assert!(matches!(
        lease.take_main(scope(3)),
        Err(Refusal::Unavailable)
    ));
    let protocol = lease.take_protocol(scope(3)).unwrap();
    assert!(protocol.owner.bytes() >= crate::native_mouse_release::PROTOCOL_BYTES);
    assert!(protocol.buffer.iter().all(|b| *b == 0));
    drop(lease);
    drop(protocol);
    drop(w);
    end.recv_timeout(Duration::from_secs(2)).unwrap();
}

#[test]
fn dropping_a_started_query_reservation_keeps_only_actual_inflight_work_until_it_ends() {
    use std::sync::atomic::Ordering;
    let pool = crate::transport_memory::global();
    let base = pool.used.load(Ordering::Acquire);
    let (tx, end) = mpsc::channel();
    let (entered_tx, entered) = mpsc::channel();
    let (resume, wait) = mpsc::channel();
    let wait = std::sync::Mutex::new(wait);
    let mut w = spawn_pane_write_queue_with_mouse(
        Box::new(Sink(tx)),
        Arc::new(paste),
        |_| panic!("key"),
        |_| panic!("interrupt"),
        move |_| {
            entered_tx.send(()).unwrap();
            wait.lock()
                .unwrap()
                .recv_timeout(Duration::from_secs(3))
                .unwrap();
            Some(0x208)
        },
        |_| panic!("no native input after caller close"),
    );
    w.establish_transport_epoch(crate::transport_identity::Epoch::fresh().unwrap())
        .unwrap();
    let mut lease = w
        .reserve_mouse_release(scope(1), 17, Arc::new(Wake))
        .unwrap();
    w.query_mouse_release(&mut lease, scope(1)).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let allocated = pool.used.load(Ordering::Acquire);
    drop(lease);
    drop(w);
    let active = pool.used.load(Ordering::Acquire);
    assert!(active > base && active < allocated);
    resume.send(()).unwrap();
    end.recv_timeout(Duration::from_secs(2)).unwrap();
    let until = std::time::Instant::now() + Duration::from_secs(2);
    while pool.used.load(Ordering::Acquire) != base && std::time::Instant::now() < until {
        std::thread::yield_now();
    }
    assert_eq!(pool.used.load(Ordering::Acquire), base);
}

#[test]
fn binding_gesture_slots_keep_release_owners_until_explicit_result_retirement() {
    use crate::transport_mouse_gestures::Gestures;
    let (mut w, end) = writer();
    let mut gestures = Gestures::new([1; 16]);
    for id in [1, 2] {
        let s = Scope::new([1; 16], id, (id - 1) as u8).unwrap();
        let owner = w.reserve_mouse_release(s, 17, Arc::new(Wake)).unwrap();
        gestures.install(s, owner).unwrap();
        gestures.press_result(s, true).unwrap();
    }
    let third = Scope::new([1; 16], 3, 2).unwrap();
    let owner = w.reserve_mouse_release(third, 17, Arc::new(Wake)).unwrap();
    assert!(gestures.install(third, owner).is_err());
    let first = Scope::new([1; 16], 1, 0).unwrap();
    let resource = gestures.take_release(first).unwrap();
    assert!(gestures.motion(first).is_err());
    let owner = w.reserve_mouse_release(third, 17, Arc::new(Wake)).unwrap();
    assert!(gestures.install(third, owner).is_err());
    drop(resource);
    gestures.release_result(first).unwrap();
    let owner = w.reserve_mouse_release(third, 17, Arc::new(Wake)).unwrap();
    gestures.install(third, owner).unwrap();
    gestures.close();
    let owner = w.reserve_mouse_release(first, 17, Arc::new(Wake)).unwrap();
    assert!(gestures.install(first, owner).is_err());
    drop(w);
    end.recv_timeout(Duration::from_secs(2)).unwrap();
}
