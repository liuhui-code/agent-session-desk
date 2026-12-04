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
        ("\"operation\":\"text\"", "\"operation\":\"unknown\""),
        ("\"schema\":1", "\"schema\":1,\"schema\":1"),
    ] {
        let bad = String::from_utf8(data.clone()).unwrap().replace(a, b);
        assert!(parse(bad.as_bytes(), [1; 16], 2, 1).is_err());
    }
}

#[test]
fn named_key_can_reach_the_original_mode_aware_handler() {
    let data = String::from_utf8(payload(b"BTab"))
        .unwrap()
        .replace("\"operation\":\"text\"", "\"operation\":\"keys\"");
    assert!(parse(data.as_bytes(), [1; 16], 2, 1).is_ok());
}

#[test]
fn paste_preserves_source_bytes_for_native_mode_and_newline_selection() {
    let data = String::from_utf8(payload("public 界🐈\r\nsecond\n".as_bytes()))
        .unwrap()
        .replace("\"operation\":\"text\"", "\"operation\":\"paste\"");
    let input = parse(data.as_bytes(), [1; 16], 2, 1).unwrap();
    assert_eq!(input.text, "public 界🐈\r\nsecond\n");
    assert!(matches!(input.operation, Operation::Paste));
    for n in [65536, 65537] {
        let raw = String::from_utf8(payload(&vec![b'P'; n]))
            .unwrap()
            .replace("\"operation\":\"text\"", "\"operation\":\"paste\"");
        assert_eq!(parse(raw.as_bytes(), [1; 16], 2, 1).is_ok(), n == 65536);
    }
}

#[test]
fn key_tokens_are_finite_canonical_and_do_not_parse_commands() {
    for op in ["key", "keys"] {
        for name in [
            "BTab",
            "Enter",
            "C-S-c",
            "C-Space",
            "M-Escape",
            "C-M-S-Left",
            "C-/",
            "S--",
            "F12",
        ] {
            let data = String::from_utf8(payload(name.as_bytes()))
                .unwrap()
                .replace(
                    "\"operation\":\"text\"",
                    &format!("\"operation\":\"{}\"", op),
                );
            let input = parse(data.as_bytes(), [1; 16], 2, 1).unwrap();
            assert_eq!(input.text, name);
            assert!(match input.operation {
                Operation::Key => op == "key",
                Operation::Keys => op == "keys",
                _ => false,
            });
        }
        for name in [
            "",
            "Enter\nkill-server",
            "Enter Tab",
            "F13",
            "C-C-c",
            "M-C-c",
            "S-M-c",
            "界",
            "C-",
        ] {
            let data = String::from_utf8(payload(name.as_bytes()))
                .unwrap()
                .replace(
                    "\"operation\":\"text\"",
                    &format!("\"operation\":\"{}\"", op),
                );
            assert!(parse(data.as_bytes(), [1; 16], 2, 1).is_err());
        }
    }
}

#[test]
fn viewport_is_an_empty_ordered_operation_not_terminal_text() {
    let data=br#"{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"resize","payload_b64":"","cols":191,"rows":69,"view_epoch":4,"view_seq":7}"#;
    let r = parse(data, [1; 16], 2, 1).expect("valid viewport must not be rejected as empty text");
    assert!(r.text.is_empty());
    assert_eq!(r.encoded, data.len());
}

#[test]
fn viewport_rejects_null_partial_payload_and_non_resize_fields() {
    let good = r#"{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"resize","payload_b64":"","cols":191,"rows":69,"view_epoch":4,"view_seq":7}"#;
    for (a, b) in [
        ("\"cols\":191", "\"cols\":501"),
        ("\"rows\":69", "\"rows\":0"),
        ("\"cols\":191", "\"cols\":null"),
        ("\"view_seq\":7", "\"view_seq\":0"),
        ("\"payload_b64\":\"\"", "\"payload_b64\":\"eA==\""),
        ("\"operation\":\"resize\"", "\"operation\":\"text\""),
    ] {
        assert!(parse(good.replace(a, b).as_bytes(), [1; 16], 2, 1).is_err());
    }
    assert!(parse(
        good.replace(",\"view_seq\":7", "").as_bytes(),
        [1; 16],
        2,
        1
    )
    .is_err());
}

#[test]
fn copy_state_enter_is_empty_payload_and_uses_current_baseline() {
    let raw=br#"{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"copy","payload_b64":"","copy_action":"enter","view_epoch":1,"view_seq":7}"#;
    let input = parse(raw, [1; 16], 2, 1).expect("valid copy state operation rejected");
    assert!(input.text.is_empty());
}
