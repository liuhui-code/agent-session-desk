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

#[test]
fn prepaid_lease_partition_keeps_full_pool_and_returns_only_its_piece() {
    let pool = Pool::new(128);
    let mut owner = pool.take(128).unwrap();
    let child = owner.split(48).unwrap();
    assert_eq!(owner.bytes(), 80);
    assert_eq!(child.bytes(), 48);
    assert_eq!(pool.used.load(Ordering::Acquire), 128);
    assert!(pool.take(1).is_none());
    assert!(owner.split(81).is_none());
    assert_eq!(owner.bytes(), 80);
    assert_eq!(pool.used.load(Ordering::Acquire), 128);
    drop(owner);
    assert_eq!(pool.used.load(Ordering::Acquire), 48);
    let other = pool.take(80).unwrap();
    assert!(pool.take(1).is_none());
    drop(child);
    assert_eq!(pool.used.load(Ordering::Acquire), 80);
    drop(other);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}
#[test]
fn prepaid_partition_is_same_pool_and_can_adopt_without_a_second_claim() {
    let pool = Pool::new(1024);
    let mut owner = pool.take(1024).unwrap();
    let text = "public future frame";
    let mut value = String::new();
    value.try_reserve_exact(text.len()).unwrap();
    value.push_str(text);
    let quoted = value.capacity() + std::mem::size_of::<Text>() + 2 * std::mem::size_of::<usize>();
    let piece = owner.split(quoted).unwrap();
    assert!(Arc::ptr_eq(&piece.pool, &owner.pool));
    let retained = adopt(&pool, value, [Some(piece), None]).unwrap();
    assert_eq!(retained.as_str(), text);
    assert_eq!(pool.used.load(Ordering::Acquire), 1024);
    drop(owner);
    assert_eq!(pool.used.load(Ordering::Acquire), quoted);
    drop(retained);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

#[test]
fn future_text_adopts_its_prepaid_piece_at_full_pool_without_new_quota() {
    let pool = Pool::new(1024);
    let mut all = pool.take(1024).unwrap();
    let text = "public future 界";
    let quote = text_quote(text.len()).unwrap();
    let piece = all.split(quote).unwrap();
    let retained = copy_prepaid(text, piece).unwrap();
    assert_eq!(retained.as_str(), text);
    assert_eq!(
        match &retained.value {
            Value::Owned(s) => s.capacity(),
            _ => 0,
        },
        text.len()
    );
    assert_eq!(pool.used.load(Ordering::Acquire), 1024);
    assert_eq!(pool.high.load(Ordering::Acquire), 1024);
    drop(all);
    assert_eq!(pool.used.load(Ordering::Acquire), quote);
    drop(retained);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}
#[test]
fn underfunded_future_text_is_refused_and_only_its_owner_retires() {
    let pool = Pool::new(1024);
    let mut all = pool.take(1024).unwrap();
    let text = "public future 界";
    let quote = text_quote(text.len()).unwrap();
    let piece = all.split(quote - 1).unwrap();
    assert!(copy_prepaid(text, piece).is_none());
    assert_eq!(pool.used.load(Ordering::Acquire), 1024 - (quote - 1));
    assert_eq!(all.bytes(), 1024 - (quote - 1));
    assert!(text_quote(usize::MAX).is_none());
    drop(all);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

// Match the real server's already-initialized process-lifetime workers.
// This is a bounded wait on actual outstanding permits, not a zero-counter reset.
pub(crate) fn quiescent_baseline() -> usize {
    use std::time::{Duration, Instant};
    assert!(crate::format_task::initialize());
    let until = Instant::now() + Duration::from_secs(5);
    loop {
        let first = crate::format_task::background_slot();
        let second = crate::format_task::background_slot();
        if first.is_some() && second.is_some() {
            std::thread::yield_now();
            let bytes = super::global().used.load(std::sync::atomic::Ordering::Acquire);
            drop((first, second));
            return bytes;
        }
        drop((first, second));
        assert!(Instant::now() < until, "original format jobs did not retire");
        std::thread::sleep(Duration::from_millis(1));
    }
}

#[test]
fn low_priority_admission_preserves_headroom_in_the_same_atomic_pool() {
    let pool=Pool::new(1024);
    let low=pool.take_below(192,256).unwrap();
    assert!(pool.take_below(65,256).is_none());
    let edge=pool.take_below(64,256).unwrap();
    assert!(pool.take_below(1,256).is_none());
    assert!(pool.take_below(usize::MAX,256).is_none());
    assert_eq!(pool.used.load(Ordering::Acquire),256);
    let foreground=pool.take(768).unwrap();
    assert!(pool.take_below(1,2048).is_none(),"lower-priority ceiling bypassed actual pool limit");
    drop((foreground,low,edge));assert_eq!(pool.used.load(Ordering::Acquire),0);
}
