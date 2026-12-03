use super::*;

#[test]
fn shared_storage_is_charged_once_until_the_last_owner_finishes() {
    let pool = Pool::new(1024);
    let one = copy_in(&pool, "owned synthetic text").unwrap();
    let amount = pool.used.load(Ordering::Acquire);
    assert!(amount > one.len());
    let two = one.clone();
    assert_eq!(pool.used.load(Ordering::Acquire), amount);
    drop(one);
    assert_eq!(two.as_str(), "owned synthetic text");
    assert_eq!(pool.used.load(Ordering::Acquire), amount);
    drop(two);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

#[test]
fn full_or_overflowed_pool_refuses_without_losing_existing_ownership() {
    let pool = Pool::new(1024);
    let text = copy_in(&pool, "unchanged").unwrap();
    let used = pool.used.load(Ordering::Acquire);
    let rest = pool.take(1024 - used).unwrap();
    assert!(copy_in(&pool, "refused").is_none());
    assert!(pool.take(usize::MAX).is_none());
    assert_eq!(text.as_str(), "unchanged");
    assert_eq!(pool.used.load(Ordering::Acquire), 1024);
    drop(rest);
    assert!(copy_in(&pool, "available again").is_some());
    drop(text);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

#[test]
fn diagnostic_formatting_never_includes_the_retained_text() {
    let pool = Pool::new(1024);
    let text = copy_in(&pool, "private synthetic form body").unwrap();
    let diagnostic = format!("{text:?}");
    assert!(diagnostic.contains("bytes"));
    assert!(!diagnostic.contains("private"));
}

#[test]
fn mutable_leases_reject_overflow_and_over_release_without_corrupting_other_owners() {
    let pool = Pool::new(128);
    let mut owner = pool.take(32).unwrap();
    let other = pool.take(16).unwrap();
    assert!(owner.grow(64));
    assert!(owner.release(16));
    assert_eq!(owner.bytes(), 80);
    assert_eq!(pool.used.load(Ordering::Acquire), 96);
    assert!(!owner.grow(usize::MAX));
    assert!(!owner.release(81));
    assert_eq!(pool.used.load(Ordering::Acquire), 96);
    drop(owner);
    assert_eq!(pool.used.load(Ordering::Acquire), 16);
    drop(other);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}
