use super::*;

#[test]
fn a_full_pool_refuses_typed_storage_and_releases_after_snapshot_drop() {
    let pool = Pool::new(128);
    let held = pool.take(128).unwrap();
    let mut budget = Budget::in_pool(pool.clone(), 128);
    assert!(budget.text("not allocated").is_err());
    assert_eq!(pool.used.load(Ordering::Acquire), 128);
    drop(held);
    let text = budget.text("owned").unwrap();
    assert_eq!(text, "owned");
    drop(text);
    drop(budget);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

#[test]
fn vector_and_string_growth_keep_old_capacity_charged_until_reallocation_finishes() {
    let pool = Pool::new(64);
    let mut budget = Budget::in_pool(pool.clone(), 64);
    let mut values = Vec::<u64>::new();
    for n in 0..4 {
        budget.push(&mut values, n).unwrap();
    }
    assert_eq!(pool.used.load(Ordering::Acquire), 32);
    assert!(budget.push(&mut values, 4).is_err()); // old32+new64 cannot fit
    assert_eq!(values, [0, 1, 2, 3]);
    drop(values);
    drop(budget);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
    let mut budget = Budget::in_pool(pool.clone(), 64);
    let mut text = budget.text(&"x".repeat(24)).unwrap();
    assert!(budget.append(&mut text, "y").is_err()); // old24+new48 cannot fit
    assert_eq!(text.len(), 24);
    drop(text);
    drop(budget);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}
