use crate::transport_bind::{self, Bound};
use crate::transport_capability::{self, Features, ALL, BASE};
const REQUEST: &str = r#"{"schema":1,"type":"bind","request_id":1,"features":"bounded-control-v1,checkpoint-v1,event-v1,health-v1","session_name":"owned","pane_id":0,"cols":10,"rows":1}"#;
#[test]
fn borrowed_request_and_exact_golden() {
    let r = transport_bind::parse_request(REQUEST.as_bytes(), Features(ALL)).unwrap();
    assert_eq!(r.id, 1);
    assert_eq!(r.cols, 10);
    assert_eq!(r.rows, 1);
    assert_eq!(r.session, "owned");
    let start = REQUEST.as_ptr() as usize;
    let p = r.session.as_ptr() as usize;
    assert!(p >= start && p + r.session.len() <= start + REQUEST.len());
    assert_eq!(
        transport_bind::encode_request(r).unwrap(),
        REQUEST.as_bytes()
    );
    let b = Bound {
        request: r,
        binding: [1; 16],
        backend: [2; 16],
        pane: [3; 16],
    };
    let bytes = transport_bind::encode_bound(b).unwrap();
    let decoded = transport_bind::parse_bound(&bytes).unwrap();
    assert_eq!(decoded, b);
    let bad = String::from_utf8(bytes).unwrap().replace(
        "03030303030303030303030303030303",
        "00000000000000000000000000000000",
    );
    assert!(transport_bind::parse_bound(bad.as_bytes()).is_err());
}
#[test]
fn selected_features_are_a_real_subset() {
    for f in [BASE, BASE | 16, BASE | 32, ALL] {
        let f = Features(f);
        assert_eq!(
            transport_capability::parse(f.line().unwrap().as_bytes()).unwrap(),
            Some(f)
        );
    }
    let delta = REQUEST.replace("health-v1", "health-v1,line-delta-v1");
    assert!(transport_bind::parse_request(delta.as_bytes(), Features(BASE)).is_err());
    assert!(transport_bind::parse_request(delta.as_bytes(), Features(ALL)).is_ok());
    assert!(!Features(BASE).supports(Features(ALL)));
}
#[test]
fn typed_schema_rejects_aliases_unknown_fields_and_bounds() {
    for bad in [
        REQUEST.replace("\"schema\":1", "\"schema\":2"),
        REQUEST.replace("\"request_id\":1", "\"request_id\":0"),
        REQUEST.replace("\"cols\":10", "\"cols\":501"),
        REQUEST.replace("\"rows\":1", "\"rows\":0"),
        REQUEST.replace("\"pane_id\":0", "\"pane_id\":-0"),
        REQUEST.replace("owned", r"\u006fwned"),
        REQUEST.replace("owned", "other\nline"),
        REQUEST.replace("\"schema\":1", "\"schema\":1,\"secret\":1"),
        REQUEST.replace("\"schema\":1", "\"schema\":1,\"schema\":1"),
    ] {
        assert!(transport_bind::parse_request(bad.as_bytes(), Features(ALL)).is_err());
    }
}
