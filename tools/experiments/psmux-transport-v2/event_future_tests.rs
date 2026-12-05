use super::*;
use crate::transport_identity::Epoch;
use crate::transport_memory::{self, global};
fn fixture() -> (Scope, Intent) {
    let scope = Scope {
        binding: Epoch::fresh().unwrap(),
        backend: Epoch::fresh().unwrap(),
        pane: Epoch::fresh().unwrap(),
    };
    let mut selector = [0; 8];
    selector[0] = b'c';
    (
        scope,
        Intent {
            id: 1,
            origin: None,
            selector,
            selector_len: 1,
            text: transport_memory::copy("public future event").unwrap(),
        },
    )
}
fn frame_memory(bytes: usize) -> Lease {
    global()
        .take(transport_memory::text_quote(bytes).unwrap())
        .unwrap()
}
#[test]
fn future_yank_credit_cannot_be_spent_by_sixty_four_ordinary_events() {
    let (scope, item) = fixture();
    let mut slots = Slots::new();
    let mut future = slots.reserve_future(7, 4096).unwrap();
    assert!(slots.next().is_none());
    for _ in 0..63 {
        slots.push(item.clone(), scope).unwrap();
    }
    assert!(slots.push(item.clone(), scope).is_err());
    let mut yank = item.clone();
    yank.origin = Some((scope.binding.bytes(), 9));
    slots
        .push_reserved(&mut future, yank, scope, frame_memory(4096))
        .unwrap();
    for seq in 1..=64 {
        assert_eq!(slots.next().unwrap().0, seq);
        let memory = slots.take_encoding_memory(seq).unwrap();
        assert_eq!(memory.is_some(), seq == 64);
        assert!(slots.take_encoding_memory(seq).is_err());
        slots.last_admitted(seq).unwrap();
        slots.written(seq).unwrap();
        slots.received(seq).unwrap();
        slots.consumed(seq).unwrap();
    }
    assert!(slots.next().is_none());
    let _next_future = slots.reserve_future(8, 4096).unwrap();
}
#[test]
fn cancelling_wrong_future_cannot_retire_another_gesture_or_spend_sequence() {
    let (scope, item) = fixture();
    let mut slots = Slots::new();
    let future = slots.reserve_future(7, 4096).unwrap();
    assert!(slots.reserve_future(7, 4096).is_err());
    assert!(slots.reserve_future(8, 4096).is_err());
    let mut other = Slots::new();
    let mut foreign = other.reserve_future(7, 4096).unwrap();
    assert!(slots.cancel_future(&foreign).is_err());
    let mut yank = item.clone();
    yank.origin = Some((scope.binding.bytes(), 9));
    assert!(slots
        .push_reserved(&mut foreign, yank, scope, frame_memory(4096))
        .is_err());
    assert!(slots.next().is_none());
    slots.cancel_future(&future).unwrap();
    for _ in 0..64 {
        slots.push(item.clone(), scope).unwrap();
    }
    assert_eq!(slots.next().unwrap().0, 1);
}
#[test]
fn future_byte_budget_and_underfunded_frame_refuse_without_erasing_reservation() {
    let (scope, mut item) = fixture();
    let mut slots = Slots::new();
    assert!(slots.reserve_future(0, 4096).is_err());
    assert!(slots.reserve_future(7, 0).is_err());
    assert!(slots
        .reserve_future(7, crate::wire_record::MAX_ACTION + 1)
        .is_err());
    let mut future = slots
        .reserve_future(7, crate::wire_record::MAX_ACTION)
        .unwrap();
    item.text = transport_memory::copy(&"X".repeat(32768)).unwrap();
    slots.push(item.clone(), scope).unwrap();
    slots.push(item.clone(), scope).unwrap();
    slots.push(item.clone(), scope).unwrap();
    assert!(slots.push(item.clone(), scope).is_err());
    let mut yank = item.clone();
    yank.origin = Some((scope.binding.bytes(), 9));
    assert!(slots
        .push_reserved(&mut future, yank, scope, frame_memory(1))
        .is_err());
    slots.cancel_future(&future).unwrap();
    slots.push(item, scope).unwrap();
}

#[test]
fn prepaid_event_encoding_matches_original_at_a_full_private_pool() {
    let (scope, mut item) = fixture();
    item.origin = Some((scope.binding.bytes(), 9));
    let bytes = event_payload::encoded_len(&item, 1, scope).unwrap();
    let quote = transport_memory::text_quote(bytes).unwrap();
    let pool = transport_memory::Pool::new(2 * quote);
    let all = pool.take(2 * quote).unwrap();
    let mut all = all;
    let piece = all.split(quote).unwrap();
    let encoded = event_payload::encode_prepaid(&item, 1, scope, piece).unwrap();
    let old = event_payload::encode(&item, 1, scope).unwrap();
    assert_eq!(encoded.as_str(), old.as_str());
    assert_eq!(encoded.len(), bytes);
    assert_eq!(
        pool.used.load(std::sync::atomic::Ordering::Acquire),
        2 * quote
    );
    drop(all);
    assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), quote);
    drop(encoded);
    assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), 0);
}
#[test]
fn malformed_event_source_never_uses_a_reserved_frame_to_publish_bad_json() {
    let (scope, mut item) = fixture();
    item.selector[0] = b'"';
    assert!(event_payload::encoded_len(&item, 1, scope).is_err());
    item.selector[0] = b'c';
    item.selector_len = 9;
    assert!(event_payload::encoded_len(&item, 1, scope).is_err());
    item.selector_len = 1;
    item.id = 0;
    assert!(event_payload::encoded_len(&item, 1, scope).is_err());
}

#[test]
fn dropping_future_during_state_lock_cancels_without_reentry_or_stealing_other_slot() {
    let (scope, item) = fixture();
    let lock = std::sync::Mutex::new(Slots::new());
    let permit = lock.lock().unwrap().reserve_future(7, 4096).unwrap();
    let mut held = lock.lock().unwrap();
    drop(permit);
    for _ in 0..64 {
        held.push(item.clone(), scope).unwrap();
    }
    assert!(held.push(item, scope).is_err());
}
