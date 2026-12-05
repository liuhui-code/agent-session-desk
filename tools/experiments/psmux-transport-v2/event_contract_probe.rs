// ASD original MIT. Real codec/credit modules, no simulated native completion.
use event_payload::{decode, Intent};
use event_slots::Slots;
use std::sync::atomic::Ordering;
use transport_identity::Epoch;
use transport_scope::Scope;

fn invalid_and_valid_source_payloads() {
    for bad in [
        "YQ=", "A", "====", "YR==", "YWF=", "YQ==AAAA", "AA==", "/w==", "Y?==",
    ] {
        assert!(
            decode(bad.as_bytes()).unwrap().is_none(),
            "invalid base64/UTF8/NUL accepted"
        );
    }
    for data in ["YQ==", "YQ", "Y Q = = \n"] {
        assert_eq!(decode(data.as_bytes()).unwrap().unwrap().as_str(), "a");
    }
    assert_eq!(decode(b"YWE").unwrap().unwrap().as_str(), "aa");
    let oversized = vec![b'A'; 98305];
    assert!(decode(&oversized).unwrap().is_none());
}
fn intent(text: &str) -> Intent {
    let mut selector = [0; 8];
    selector[0] = b'c';
    Intent {
        id: 1,
        origin: None,
        selector,
        selector_len: 1,
        text: transport_memory::copy(text).unwrap(),
    }
}
fn custody_and_actual_write_hold_credit(scope: Scope) {
    let item = intent("public custody fixture");
    let mut slots = Slots::new();
    for _ in 0..64 {
        slots.push(item.clone(), scope).unwrap();
    }
    for seq in 1..=64 {
        assert_eq!(slots.next().unwrap().0, seq);
        slots.last_admitted(seq).unwrap();
    }
    slots.received(64).unwrap();
    assert_eq!(
        slots.push(item.clone(), scope).unwrap_err().reason,
        "capacity"
    );
    slots.consumed(64).unwrap();
    assert_eq!(
        slots.push(item.clone(), scope).unwrap_err().reason,
        "capacity",
        "early consume released active Write owner"
    );
    slots.written(1).unwrap();
    slots.push(item.clone(), scope).unwrap();
    assert_eq!(slots.received(65).unwrap_err().reason, "ack-order");
    assert_eq!(slots.consumed(65).unwrap_err().reason, "ack-order");
    slots.received(1).unwrap();
    slots.consumed(1).unwrap();
    for seq in 2..=64 {
        slots.written(seq).unwrap();
    }
    assert_eq!(slots.next().unwrap().0, 65);
    slots.last_admitted(65).unwrap();
    slots.written(65).unwrap();
    assert!(slots.deadline().is_some());
    slots.received(65).unwrap();
    assert!(slots.deadline().is_none());
    slots.consumed(65).unwrap();
    assert!(!slots.has_queued() && slots.next().is_none());
    for _ in 0..64 {
        slots.push(item.clone(), scope).unwrap();
    }
    assert_eq!(slots.push(item, scope).unwrap_err().reason, "capacity");
}
fn encoded_bytes_bound_queue(scope: Scope) {
    let item = intent(&"A".repeat(32768));
    let size = event_payload::encoded_len(&item, 1, scope).unwrap();
    assert_eq!(event_payload::encode(&item, 1, scope).unwrap().len(), size);
    let mut slots = Slots::new();
    let expected = 256 * 1024 / size;
    assert!(expected > 0 && expected < 64);
    for _ in 0..expected {
        slots.push(item.clone(), scope).unwrap();
    }
    assert_eq!(slots.push(item, scope).unwrap_err().reason, "capacity");
    println!(
        "encoded byte credit: {} items, {} bytes each, 256KiB total bound",
        expected, size
    );
}
fn scoped_yank_encoding(scope: Scope) {
    let mut item = intent("public original yank");
    item.origin = Some((scope.binding.bytes(), 17));
    let encoded = event_payload::encode(&item, 1, scope).unwrap();
    assert!(
        encoded.contains("\"source\":\"user_yank\"")
            && encoded.contains("\"audience\":\"origin_binding\"")
            && encoded.contains("\"request_id\":17")
    );
    item.origin = Some(([0; 16], 17));
    assert!(event_payload::encode(&item, 1, scope).is_err());
    item.origin = Some((scope.binding.bytes(), 0));
    assert!(event_payload::encode(&item, 1, scope).is_err());
}
fn main() {
    let pool = transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    invalid_and_valid_source_payloads();
    let scope = Scope {
        binding: Epoch::fresh().unwrap(),
        backend: Epoch::fresh().unwrap(),
        pane: Epoch::fresh().unwrap(),
    };
    scoped_yank_encoding(scope);
    custody_and_actual_write_hold_credit(scope);
    encoded_bytes_bound_queue(scope);
    assert_eq!(
        pool.used.load(Ordering::Acquire),
        before,
        "event owner leaked capacity"
    );
    println!("payload validation, FIFO, 64 owners/256KiB, early ACK/write, cumulative/future receipts and final lease release passed");
}
