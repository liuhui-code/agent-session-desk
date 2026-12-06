// ASD original MIT. Actual control parser: no RPC, OS or layout stand-ins.
use super::*;
fn request(extra: &str) -> Vec<u8> {
    format!(r#"{{"schema":1,"type":"view_resync","request_id":7,"binding":"01000000000000000000000000000000","view_epoch":2,"seq":5{extra}}}"#).into_bytes()
}
#[test]
fn resync_uses_exact_binding_and_positive_abandoned_view() {
    let data = request("");
    assert!(matches!(
        parse(&data, [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], 6),
        Ok(Control::Resync {
            id: 7,
            epoch: 2,
            seq: 5
        })
    ));
    assert!(parse(&data, [2; 16], 6).is_err());
    assert!(parse(&data, [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], 7).is_err());
    for (from, to) in [
        ("\"seq\":5", "\"seq\":0"),
        ("\"view_epoch\":2", "\"view_epoch\":0"),
    ] {
        assert!(parse(
            String::from_utf8(data.clone())
                .unwrap()
                .replace(from, to)
                .as_bytes(),
            [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
            6
        )
        .is_err());
    }
}
#[test]
fn resync_rejects_unknown_and_duplicate_control_fields() {
    let binding = [1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0];
    for extra in [
        ",\"seq\":6",
        ",\"nonce\":4",
        ",\"untrusted\":true",
        ",\"program_clipboard\":true",
    ] {
        assert!(parse(&request(extra), binding, 6).is_err());
    }
}
#[test]
fn recovery_feature_requires_a_line_baseline_protocol() {
    use crate::transport_capability::{Features, BASE};
    assert!(!Features(BASE | 8192).valid());
    let f = Features(BASE | 32 | 8192);
    assert!(f.valid());
    let mut names = String::new();
    f.append(&mut names).unwrap();
    assert_eq!(Features::parse(names.as_bytes()).unwrap(), f);
    assert!(!Features(BASE | 32).supports(f));
}
