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
