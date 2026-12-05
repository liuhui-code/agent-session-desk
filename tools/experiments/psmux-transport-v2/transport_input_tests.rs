use super::*;
use crate::transport_memory::global;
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

#[test]
fn mouse_command_retains_press_identity_geometry_and_modifiers() {
    let data = br#"{"schema":1,"type":"input","request_id":7,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"mouse","payload_b64":"","view_epoch":3,"view_seq":9,"mouse":{"action":"press","button":2,"modifiers":5,"x":190,"y":68,"gesture":7}}"#;
    let input = parse(data, [1; 16], 6, 1).unwrap();
    assert!(matches!(input.operation, Operation::Mouse));
    let m = input.mouse.unwrap();
    assert_eq!(
        (
            m.event.button,
            m.event.modifiers,
            m.event.x,
            m.event.y,
            m.event.gesture
        ),
        (2, 5, 190, 68, 7)
    );
    assert_eq!((m.epoch, m.seq), (3, 9));
    assert!(input.text.is_empty());
}

#[test]
fn mouse_rejects_noncanonical_or_mixed_requests_before_native_ownership() {
    let good = r#"{"schema":1,"type":"input","request_id":7,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"mouse","payload_b64":"","view_epoch":3,"view_seq":9,"mouse":{"action":"press","button":2,"modifiers":5,"x":190,"y":68,"gesture":7}}"#;
    for (from, to) in [
        ("\"gesture\":7", "\"gesture\":6"),
        ("\"x\":190", "\"x\":500"),
        ("\"x\":190", "\"x\":-1"),
        ("\"y\":68", "\"y\":200"),
        ("\"button\":2", "\"button\":3"),
        ("\"modifiers\":5", "\"modifiers\":8"),
        ("\"action\":\"press\"", "\"action\":\"release\""),
        ("\"action\":\"press\"", "\"action\":\"hover\""),
        ("\"payload_b64\":\"\"", "\"payload_b64\":\"eA==\""),
        ("\"view_epoch\":3", "\"view_epoch\":0"),
        ("\"view_seq\":9", "\"view_seq\":9,\"cols\":1"),
        ("\"mouse\":{", "\"mouse\":{\"raw\":1,"),
        ("\"operation\":\"mouse\"", "\"operation\":\"text\""),
        ("\"gesture\":7", "\"gesture\":7,\"gesture\":7"),
    ] {
        assert!(
            parse(good.replace(from, to).as_bytes(), [1; 16], 6, 1).is_err(),
            "accepted invalid mouse field"
        );
    }
    for (action, button, gesture) in [
        ("release", 0, 6),
        ("drag", 2, 6),
        ("hover", 3, 0),
        ("wheel-up", 3, 0),
        ("wheel-down", 3, 0),
    ] {
        let raw = good
            .replace("\"press\"", &format!("\"{action}\""))
            .replace("\"button\":2", &format!("\"button\":{button}"))
            .replace("\"gesture\":7", &format!("\"gesture\":{gesture}"));
        assert!(parse(raw.as_bytes(), [1; 16], 6, 1).is_ok());
    }
}

#[test]
fn connection_prepaid_payload_and_metadata_work_without_new_global_quota() {
    let baseline = global().used.load(std::sync::atomic::Ordering::Acquire);
    let capacity = capacity::Capacity::new().unwrap();
    let paid = global().used.load(std::sync::atomic::Ordering::Acquire);
    let pressure = global()
        .take(crate::transport_memory::LIMIT - paid)
        .unwrap();
    let data = payload("界🐈".as_bytes());
    let input = parse_prepaid(&data, [1; 16], 2, 1, &capacity).unwrap();
    assert_eq!(input.text, "界🐈");
    assert_eq!(capacity.usage().0, 1);
    let owner = capacity.clone();
    drop(capacity);
    drop(input);
    assert_eq!(owner.usage(), (0, 0));
    drop(pressure);
    assert!(global().used.load(std::sync::atomic::Ordering::Acquire) > baseline);
    drop(owner);
    assert_eq!(
        global().used.load(std::sync::atomic::Ordering::Acquire),
        baseline
    );
}

#[test]
fn wheel_reuses_real_coordinates_and_modifiers_but_is_not_a_press() {
    let raw=r#"{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"wheel","payload_b64":"","view_epoch":1,"view_seq":2,"mouse":{"action":"wheel-up","button":3,"modifiers":7,"x":4,"y":2,"gesture":0}}"#;
    let input=parse(raw.as_bytes(),[1;16],2,1).unwrap();
    assert!(matches!(input.operation,Operation::Wheel));
    let mouse=input.mouse.unwrap();assert_eq!(mouse.event.modifiers,7);assert_eq!(mouse.event.x,4);
    for bad in [raw.replace("wheel-up","press"),raw.replace("\"gesture\":0","\"gesture\":3"),raw.replace("\"payload_b64\":\"\"","\"payload_b64\":\"WA==\"")] {
        assert!(parse(bad.as_bytes(),[1;16],2,1).is_err());
    }
}
