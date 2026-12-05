use super::*;
use crate::transport_input::mouse::{Action, Raw};
fn event(action: Action) -> Raw {
    Raw {
        action,
        button: 0,
        modifiers: 7,
        x: 4,
        y: 2,
        gesture: 1,
    }
}
#[test]
fn encoding_respects_tracking_mode_and_all_modifiers() {
    let press = event(Action::Press);
    assert!(encode(press, Tracking::None, Encoding::Sgr)
        .unwrap()
        .is_none());
    let bytes = encode(press, Tracking::PressRelease, Encoding::Sgr)
        .unwrap()
        .unwrap();
    assert_eq!(bytes.bytes(), b"\x1b[<28;5;3M");
    let up = event(Action::Release);
    assert!(encode(up, Tracking::Press, Encoding::Sgr)
        .unwrap()
        .is_none());
    assert_eq!(
        encode(up, Tracking::PressRelease, Encoding::Sgr)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[<28;5;3m"
    );
    let drag = event(Action::Drag);
    assert!(encode(drag, Tracking::PressRelease, Encoding::Sgr)
        .unwrap()
        .is_none());
    assert_eq!(
        encode(drag, Tracking::ButtonMotion, Encoding::Sgr)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[<60;5;3M"
    );
    let hover = Raw {
        action: Action::Hover,
        button: 3,
        gesture: 0,
        ..press
    };
    assert!(encode(hover, Tracking::ButtonMotion, Encoding::Sgr)
        .unwrap()
        .is_none());
    assert_eq!(
        encode(hover, Tracking::AnyMotion, Encoding::Sgr)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[<63;5;3M"
    );
}
#[test]
fn legacy_and_utf8_coordinates_are_exact_or_explicitly_refused() {
    let press = event(Action::Press);
    assert_eq!(
        encode(press, Tracking::PressRelease, Encoding::Default)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[M<%#"
    );
    let up = event(Action::Release);
    assert_eq!(
        encode(up, Tracking::PressRelease, Encoding::Default)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[M?%#"
    );
    let far = Raw {
        x: 499,
        y: 199,
        modifiers: 0,
        ..press
    };
    assert_eq!(
        encode(far, Tracking::PressRelease, Encoding::Default).err(),
        Some("mouse-coordinate-unrepresentable")
    );
    assert_eq!(
        encode(far, Tracking::PressRelease, Encoding::Utf8)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[M \xc8\x94\xc3\xa8"
    );
    let wheel = Raw {
        action: Action::WheelDown,
        button: 3,
        gesture: 0,
        modifiers: 0,
        ..press
    };
    assert_eq!(
        encode(wheel, Tracking::PressRelease, Encoding::Sgr)
            .unwrap()
            .unwrap()
            .bytes(),
        b"\x1b[<65;5;3M"
    );
}
