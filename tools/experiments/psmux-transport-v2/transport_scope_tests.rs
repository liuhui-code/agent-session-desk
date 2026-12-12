use super::*;
use std::sync::atomic::Ordering;

#[test]
fn native_scope_header_is_fixed_canonical_and_owner_lives_until_last_reference() {
    let seed = Seed::fresh().unwrap();
    let scope = Scope {
        binding: seed.binding,
        backend: seed.backend,
        pane: seed.candidate_pane,
    };
    let header = scope.probe_header();
    assert!(header.starts_with(PREFIX));
    assert_eq!(header.len(), HEADER_BYTES);
    assert_eq!(header.last(), Some(&b'\n'));
    let fields: Vec<&str> = std::str::from_utf8(&header[PREFIX.len()..])
        .unwrap()
        .split_ascii_whitespace()
        .collect();
    assert_eq!(fields.len(), 3);
    for (field, id) in fields
        .iter()
        .zip([scope.binding, scope.backend, scope.pane])
    {
        let expected: String = id
            .bytes()
            .iter()
            .map(|byte| format!("{byte:02x}"))
            .collect();
        assert!(field.len() == 32 && **field == expected);
    }
    let pool = global();
    let before = pool.used.load(Ordering::Acquire);
    let cell = ScopeCell::new().unwrap();
    assert!(cell.get().is_none());
    let retained = pool.used.load(Ordering::Acquire);
    assert!(retained > before);
    cell.store(scope).unwrap();
    assert!(cell.store(scope).is_err());
    assert!(cell.get() == Some(scope));
    let second = cell.clone();
    drop(cell);
    assert_eq!(pool.used.load(Ordering::Acquire), retained);
    drop(second);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn seed_rebind_changes_connection_not_backend_and_scope_needs_capacity_first() {
    let baseline = crate::transport_memory::tests::quiescent_baseline();
    let first = Seed::fresh().unwrap();
    let next = Seed::fresh().unwrap();
    assert!(first.binding != next.binding);
    assert!(first.backend == next.backend);
    assert!(first.candidate_pane != next.candidate_pane);
    let all = global().take(crate::transport_memory::LIMIT - baseline).unwrap();
    assert_eq!(global().used.load(std::sync::atomic::Ordering::Acquire), crate::transport_memory::LIMIT);
    assert!(ScopeCell::new().is_none());
    drop(all);
    assert!(ScopeCell::new().is_some());
}
