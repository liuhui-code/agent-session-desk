use super::*;

#[test]
fn measured_projection_uses_exact_prepaid_capacity_and_refuses_overrun() {
    let mut out = CaptureText::exact(17).unwrap();
    assert_eq!(out.buffer.text.capacity(), 17);
    out.push_str("01234567890123456");
    let shared = out.finish().unwrap().into_shared().unwrap();
    assert_eq!(shared.as_str(), "01234567890123456");
    let mut out = CaptureText::exact(17).unwrap();
    out.push_str("012345678901234567");
    assert!(out.finish().is_err());
    assert!(CaptureText::exact(MAX_LAYOUT + 1).is_err());
}

#[test]
fn completed_capture_transfers_its_payload_lease_without_a_second_full_buffer() {
    use std::sync::atomic::Ordering;
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let mut capture = CaptureText::new();
    capture.push_str(&"x".repeat(65536));
    let capture = capture.finish().unwrap();
    let used = pool.used.load(Ordering::Acquire);
    let held = pool
        .take(crate::transport_memory::LIMIT - used - 1024)
        .unwrap();
    let shared = capture
        .into_shared()
        .expect("moving encoded bytes required a second payload allocation");
    assert_eq!(shared.len(), 65536);
    assert!(shared.charged_bytes() <= used - before + 1024);
    drop((held, shared));
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn capture_refuses_before_growing_past_limit_and_never_publishes_its_prefix() {
    let pool = Pool::new(2048);
    let mut text = CaptureText::in_pool(pool.clone(), 16);
    text.push_str("{\"owned\":\"");
    text.push_str("a very long synthetic value");
    assert!(text.failed());
    assert!(text.len() <= 16);
    assert!(pool.used.load(Ordering::Acquire) <= 16);
    assert!(text.finish().is_err());
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

#[test]
fn growth_charges_old_and_new_buffers_and_does_not_poison_released_capacity() {
    let pool = Pool::new(300);
    let mut text = CaptureText::in_pool(pool.clone(), 512);
    text.push_str("first owned allocation");
    assert_eq!(pool.used.load(Ordering::Acquire), 256);
    text.push_str(&"x".repeat(280));
    assert!(text.failed());
    assert_eq!(pool.high.load(Ordering::Acquire), 256);
    assert!(text.finish().is_err());
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
    let mut next = CaptureText::in_pool(pool.clone(), 256);
    next.push_str("available after cancellation");
    assert!(next.finish().is_ok());
}

#[test]
fn complete_unicode_capture_stays_leased_until_its_final_consumer_drops() {
    use std::fmt::Write;
    let pool = Pool::new(4096);
    let mut text = CaptureText::in_pool(pool.clone(), 1024);
    write!(
        &mut text,
        "{{\"text\":\"{}\",\"width\":{}}}",
        "界e\u{301}🙂", 5
    )
    .unwrap();
    let complete = text.finish().unwrap();
    assert_eq!(&*complete, "{\"text\":\"界e\u{301}🙂\",\"width\":5}");
    assert!(pool.used.load(Ordering::Acquire) > 0);
    drop(complete);
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}

#[test]
fn reusable_json_edits_latch_failure_then_clear_or_release_without_leaking_capacity() {
    let pool = Pool::new(256);
    let mut out = CaptureText::in_pool(pool.clone(), 32);
    out.push_str("{\"value\":\"界\"}");
    assert_eq!(out.pop(), Some('}'));
    out.push_str(",\"n\":1}");
    assert_eq!(&*out, "{\"value\":\"界\",\"n\":1}");
    out.push_str(&"x".repeat(64));
    assert!(out.failed());
    assert_eq!(out.pop(), None);
    out.clear();
    out.push_str("{}");
    assert!(!out.failed());
    assert_eq!(&*out, "{}");
    assert!(pool.used.load(Ordering::Acquire) > 0);
    out.release();
    assert!(out.is_empty());
    assert_eq!(pool.used.load(Ordering::Acquire), 0);
}
