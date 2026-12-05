use crate::transport_input::parse;
use base64::{engine::general_purpose::STANDARD, Engine};

fn raw(action: &str, args: &str, text: &[u8]) -> Vec<u8> {
    format!(r#"{{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"copy","payload_b64":"{}","view_epoch":1,"view_seq":7,"copy_action":"{}"{}}}"#,STANDARD.encode(text),action,args).into_bytes()
}
#[test]
fn twelve_actions_are_literal_state_operations_with_bounded_arguments() {
    for (action, args) in [
        ("enter", ""),
        ("exit", ""),
        ("move", ",\"copy_dx\":-500,\"copy_dy\":200"),
        ("anchor", ""),
        ("clear", ""),
        ("rectangle", ""),
        ("select-line", ""),
        ("scroll", ",\"copy_lines\":200,\"copy_up\":false"),
        ("page", ",\"copy_up\":true"),
        ("search-next", ""),
        ("search-previous", ""),
    ] {
        let input = parse(&raw(action, args, b""), [1; 16], 2, 1).unwrap();
        assert!(input.copy.is_some());
        assert!(input.text.is_empty());
    }
    let text = "界e\u{301}🙂 ; run-shell not-a-command";
    let input = parse(
        &raw("search", ",\"copy_forward\":false", text.as_bytes()),
        [1; 16],
        2,
        1,
    )
    .unwrap();
    assert_eq!(input.text, text);
    assert!(input.copy.is_some());
}
#[test]
fn unknown_actions_nulls_extra_arguments_and_bad_payloads_are_rejected() {
    for (action, args, text) in [
        ("yank", "", b"".as_slice()),
        ("enter;run-shell", "", b""),
        ("move", ",\"copy_dx\":501,\"copy_dy\":0", b""),
        ("move", ",\"copy_dx\":0,\"copy_dy\":-201", b""),
        ("move", ",\"copy_dx\":0", b""),
        ("enter", ",\"copy_up\":false", b""),
        ("exit", "", b"unexpected"),
        ("scroll", ",\"copy_up\":true,\"copy_lines\":201", b""),
        ("scroll", ",\"copy_up\":true,\"copy_lines\":0", b""),
        ("page", ",\"copy_up\":null", b""),
        ("search", ",\"copy_forward\":true", b""),
        ("search", ",\"copy_forward\":true", b"\xff"),
        ("search", ",\"copy_forward\":null", b"x"),
    ] {
        assert!(
            parse(&raw(action, args, text), [1; 16], 2, 1).is_err(),
            "{action}"
        );
    }
    let data = String::from_utf8(raw("enter", "", b"")).unwrap();
    for bad in [
        data.replace("\"copy_action\":\"enter\"", "\"copy_action\":null"),
        data.replace("\"view_seq\":7", "\"view_seq\":0"),
        data.replace("\"operation\":\"copy\"", "\"operation\":\"text\""),
    ] {
        assert!(parse(bad.as_bytes(), [1; 16], 2, 1).is_err());
    }
}

#[test]
fn interaction_payload_and_signed_grid_coordinates_are_not_command_strings() {
    for (action, args, text) in [
        ("text", "", "/public 界".as_bytes()),
        ("key", "", b"BTab".as_slice()),
        (
            "pointer-down",
            ",\"copy_x\":0,\"copy_y\":0,\"copy_gesture\":3",
            b"",
        ),
        (
            "pointer-drag",
            ",\"copy_x\":-1,\"copy_y\":199,\"copy_gesture\":1",
            b"",
        ),
        (
            "pointer-up",
            ",\"copy_x\":499,\"copy_y\":-1,\"copy_gesture\":1",
            b"",
        ),
        (
            "drag-begin",
            ",\"copy_dx\":1,\"copy_dy\":2,\"copy_x\":4,\"copy_y\":3,\"copy_gesture\":3",
            b"",
        ),
    ] {
        assert!(
            parse(&raw(action, args, text), [1; 16], 2, 1).is_ok(),
            "{action}"
        );
    }
    for (action, args, text) in [
        ("key", "", b"execute".as_slice()),
        ("text", "", b"".as_slice()),
        ("pointer-up", ",\"copy_x\":500,\"copy_y\":0", b""),
        ("pointer-down", ",\"copy_x\":-1,\"copy_y\":0", b""),
        (
            "drag-begin",
            ",\"copy_dx\":-1,\"copy_dy\":0,\"copy_x\":4,\"copy_y\":3",
            b"",
        ),
        (
            "move",
            ",\"copy_dx\":0,\"copy_dy\":0,\"copy_x\":1,\"copy_y\":0",
            b"",
        ),
        ("text", ",\"copy_x\":null", b"x"),
    ] {
        assert!(
            parse(&raw(action, args, text), [1; 16], 2, 1).is_err(),
            "{action}"
        );
    }
}

#[test]
fn pointer_requires_original_request_gesture_and_nonpointer_cannot_borrow_it() {
    for (action, args) in [
        ("pointer-down", ",\"copy_x\":0,\"copy_y\":0"),
        ("pointer-drag", ",\"copy_x\":0,\"copy_y\":0"),
        ("pointer-up", ",\"copy_x\":0,\"copy_y\":0"),
        (
            "drag-begin",
            ",\"copy_dx\":0,\"copy_dy\":0,\"copy_x\":0,\"copy_y\":0",
        ),
    ] {
        assert!(
            parse(&raw(action, args, b""), [1; 16], 2, 1).is_err(),
            "{action} without gesture"
        );
    }
    for (action, args) in [
        (
            "pointer-down",
            ",\"copy_x\":0,\"copy_y\":0,\"copy_gesture\":2",
        ),
        (
            "pointer-drag",
            ",\"copy_x\":0,\"copy_y\":0,\"copy_gesture\":3",
        ),
        (
            "pointer-up",
            ",\"copy_x\":0,\"copy_y\":0,\"copy_gesture\":4",
        ),
        ("enter", ",\"copy_gesture\":1"),
        (
            "pointer-up",
            ",\"copy_x\":0,\"copy_y\":0,\"copy_gesture\":null",
        ),
        (
            "pointer-up",
            ",\"copy_x\":0,\"copy_y\":0,\"copy_gesture\":1.5",
        ),
    ] {
        assert!(
            parse(&raw(action, args, b""), [1; 16], 2, 1).is_err(),
            "{action} invalid gesture"
        );
    }
}
