use super::*;

#[test]
fn real_os_provider_creates_nonzero_opaque_epochs_without_constant_fixtures() {
    let first = Epoch::fresh().expect("OS epoch source available");
    let second = Epoch::fresh().unwrap();
    assert_ne!(first.bytes(), [0; 16]);
    assert_ne!(first, second);
    assert_eq!(format!("{first:?}"), "Epoch(redacted)");
    assert_eq!(std::mem::size_of::<Option<Epoch>>(), 16);
}

#[test]
fn backend_slot_publishes_only_success_and_reuses_one_epoch_across_connections() {
    let slot = Slot::new();
    assert!(slot.get(|| Epoch::from_bytes([0; 16])).is_err());
    assert!(slot.0.lock().unwrap().is_none());
    assert!(slot.get(|| Err(error("entropy-unavailable"))).is_err());
    assert!(slot.0.lock().unwrap().is_none());
    let epoch = Epoch::fresh().unwrap();
    assert_eq!(slot.get(|| Ok(epoch)).unwrap(), epoch);
    assert_eq!(
        slot.get(|| panic!("cached backend attempted entropy again"))
            .unwrap(),
        epoch
    );
}

#[test]
fn concurrent_backend_initialization_never_creates_multiple_lifetimes() {
    use std::sync::{
        atomic::{AtomicUsize, Ordering},
        Arc,
    };
    let slot = Arc::new(Slot::new());
    let calls = Arc::new(AtomicUsize::new(0));
    let mut jobs = Vec::new();
    for _ in 0..8 {
        let slot = slot.clone();
        let calls = calls.clone();
        jobs.push(std::thread::spawn(move || {
            slot.get(|| {
                calls.fetch_add(1, Ordering::SeqCst);
                Epoch::fresh()
            })
            .unwrap()
        }));
    }
    let first = jobs.pop().unwrap().join().unwrap();
    for job in jobs {
        assert_eq!(job.join().unwrap(), first)
    }
    assert_eq!(calls.load(Ordering::SeqCst), 1);
}
