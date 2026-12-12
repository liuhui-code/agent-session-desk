use super::*;

#[test]
fn native_capacity_is_shared_by_old_and_new_owners_and_merge_pays_peak() {
    let state = Arc::new(State::new());
    let first = Tracked::copy(&state, b"AA").unwrap();
    let second = Tracked::copy(&state, b"BB").unwrap();
    assert_eq!(state.bytes.load(Ordering::Acquire), 4);
    let (mut bytes, mut hold) = first.into_parts();
    assert!(Tracked::merge_into(&mut bytes, &mut hold, &second));
    assert_eq!(bytes, b"AABB");
    assert_eq!(state.bytes.load(Ordering::Acquire), 6);
    drop(second);
    assert_eq!(state.bytes.load(Ordering::Acquire), 4);
    drop(bytes);
    drop(hold);
    assert_eq!(state.bytes.load(Ordering::Acquire), 0);
    assert_eq!(state.items.load(Ordering::Acquire), 0);
}

#[test]
fn global_rejection_and_quota_rejection_return_original_ownership_without_copy() {
    let baseline = crate::transport_memory::tests::quiescent_baseline();
    let state = Arc::new(State::new());
    let all = global().take(crate::transport_memory::LIMIT - baseline).unwrap();
    assert_eq!(global().used.load(Ordering::Acquire), crate::transport_memory::LIMIT);
    assert!(Tracked::copy(&state, b"refused").is_none());
    let original = String::with_capacity(4096);
    let pointer = original.as_ptr();
    let capacity = original.capacity();
    let returned = Tracked::adopt(&state, original, capacity).err().unwrap();
    assert!(returned.as_ptr() == pointer);
    assert_eq!(state.bytes.load(Ordering::Acquire), 0);
    assert_eq!(state.items.load(Ordering::Acquire), 0);
    drop(all);
    let tiny: Vec<_> = (0..MAX_ITEMS)
        .map(|_| Tracked::copy(&state, b"x").unwrap())
        .collect();
    assert!(Tracked::copy(&state, b"x").is_none());
    drop(tiny);
    assert_eq!(state.items.load(Ordering::Acquire), 0);
    assert!(Tracked::copy(&state, &vec![0; MAX_CHUNK + 1]).is_none());
}

#[test]
fn merge_failure_leaves_both_buffers_and_native_accounting_unchanged() {
    let state = Arc::new(State::new());
    let first = Tracked::copy(&state, b"A").unwrap();
    let more = Tracked::copy(&state, b"B").unwrap();
    let fill = Tracked::adopt(&state, (), MAX_BYTES - 2).ok().unwrap();
    let (mut bytes, mut hold) = first.into_parts();
    assert!(!Tracked::merge_into(&mut bytes, &mut hold, &more));
    assert_eq!(bytes, b"A");
    assert_eq!(more.value, b"B");
    assert_eq!(state.bytes.load(Ordering::Acquire), MAX_BYTES);
    drop(fill);
    drop(more);
    drop(bytes);
    drop(hold);
    assert_eq!(state.bytes.load(Ordering::Acquire), 0);
}

#[test]
fn whole_text_reservation_is_not_charged_twice_and_survives_original_owner() {
    let state = Arc::new(State::new());
    let hold = Hold::new(&state, 128, std::mem::size_of::<Tracked<Vec<u8>>>()).unwrap();
    assert_eq!(state.bytes.load(Ordering::Acquire), 128);
    assert_eq!(state.items.load(Ordering::Acquire), 1);
    let queued = Tracked::reserved(hold, b"\x03").unwrap();
    assert_eq!(queued.value, b"\x03");
    assert_eq!(state.bytes.load(Ordering::Acquire), 128);
    drop(queued);
    assert_eq!(state.bytes.load(Ordering::Acquire), 0);
    assert_eq!(state.items.load(Ordering::Acquire), 0);
    let refused = Hold::new(&state, 2, 64).unwrap();
    assert!(Tracked::reserved(refused, b"too large").is_none());
    assert_eq!(state.bytes.load(Ordering::Acquire), 0);
    assert_eq!(state.items.load(Ordering::Acquire), 0);
}
