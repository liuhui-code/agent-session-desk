use super::*;
fn payload(text: &[u8]) -> Vec<u8> {
    format!(r#"{{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"text","payload_b64":"{}"}}"#,STANDARD.encode(text)).into_bytes()
}
#[test]
fn text_preserves_unicode_and_c0_including_etx_without_clipboard_rules() {
    let bytes = b"\x00\x03\r\t\x1b\xf0\x9f\x90\x88";
    let r = parse(&payload(bytes), [1; 16], 2, 1).unwrap();
    assert_eq!(r.text.as_bytes(), bytes);
    assert_eq!(
        parse(&payload(&vec![b'a'; 65536]), [1; 16], 2, 1)
            .unwrap()
            .text
            .len(),
        65536
    );
    assert!(parse(&payload(&vec![b'a'; 65537]), [1; 16], 2, 1).is_err());
}
#[test]
fn schema_identity_sequence_and_canonical_utf8_are_required_before_native() {
    let data = payload(b"public");
    assert!(parse(&data, [2; 16], 2, 1).is_err());
    assert!(parse(&data, [1; 16], 3, 1).is_err());
    assert!(parse(&data, [1; 16], 2, 2).is_err());
    for bad in [b"".as_slice(), b"\xff"] {
        assert!(parse(&payload(bad), [1; 16], 2, 1).is_err());
    }
    for (a, b) in [
        ("cHVibGlj", "cHVibGl="),
        ("\"operation\":\"text\"", "\"operation\":\"paste\""),
        ("\"schema\":1", "\"schema\":1,\"schema\":1"),
    ] {
        let bad = String::from_utf8(data.clone()).unwrap().replace(a, b);
        assert!(parse(bad.as_bytes(), [1; 16], 2, 1).is_err());
    }
}
