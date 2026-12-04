use super::*;
use crate::native_payload::{Tracked, MAX_BYTES};
use std::sync::atomic::Ordering;

#[test]
fn full_paste_pays_both_parts_before_any_payload_and_keeps_workspace_until_last_owner() {
    let state = Arc::new(State::new());
    let before = global().used.load(Ordering::Acquire);
    let mut operation = Reservation::new(&state, MAX_CHUNK, 128).unwrap();
    let paid = global().used.load(Ordering::Acquire);
    assert!(paid >= before + MAX_CHUNK + 12 + WORKSPACE);
    let first = Tracked::reserved(operation.take().unwrap(), &vec![b'X'; MAX_CHUNK]).unwrap();
    let second = Tracked::reserved(operation.take().unwrap(), b"012345678901").unwrap();
    assert!(operation.take().is_none());
    assert_eq!(global().used.load(Ordering::Acquire), paid);
    drop(first);
    drop(operation);
    assert!(global().used.load(Ordering::Acquire) >= before + 12 + WORKSPACE);
    drop(second);
    assert_eq!(global().used.load(Ordering::Acquire), before);
}

#[test]
fn second_part_refusal_rolls_back_first_part_and_scratch_before_side_effects() {
    let state = Arc::new(State::new());
    let fill = Tracked::adopt(&state, (), MAX_BYTES - MAX_CHUNK)
        .ok()
        .unwrap();
    let before = global().used.load(Ordering::Acquire);
    assert!(Reservation::new(&state, MAX_CHUNK, 128).is_none());
    assert_eq!(global().used.load(Ordering::Acquire), before);
    drop(fill);
    assert!(Reservation::new(&state, MAX_CHUNK, 128).is_some());
    for n in [0, MAX_CHUNK + 1] {
        assert!(Reservation::new(&state, n, 128).is_none());
    }
}
