use super::*;
#[test]
fn borrowed_escaping_preserves_legacy_bytes_and_unicode() {
    let value = "\\\"\n\r\t\u{c}界e\u{301}🙂";
    let escaped = format!("{}", Escaped(value));
    assert_eq!(escaped, "\\\\\\\"\\n\\r\\t\\u000c界e\u{301}🙂");
    assert_eq!(
        serde_json::from_str::<String>(&format!("\"{escaped}\"")).unwrap(),
        value
    );
    let mut bounded = CaptureText::new();
    bounded.push_str("{\"value\":\"");
    escaped_into(&mut bounded, value);
    bounded.push_str("\"}");
    let mut legacy = String::from("{\"value\":\"");
    escaped_into(&mut legacy, value);
    legacy.push_str("\"}");
    assert_eq!(&*bounded.finish().unwrap(), legacy);
}

#[test]
fn lowercase_matches_the_original_unicode_projection_and_obeys_the_pool() {
    let input = "İßẞ界ABC\"";
    let out = lowercase(input);
    assert_eq!(&*out, input.to_lowercase());
    drop(out);
    let pool = crate::transport_memory::global();
    let used = pool.used.load(std::sync::atomic::Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - used).unwrap();
    let out = lowercase(input);
    assert!(out.failed() && out.is_empty());
    drop(pressure);
}
