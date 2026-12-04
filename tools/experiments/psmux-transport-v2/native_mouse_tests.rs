use super::*;
#[test]
fn exact_record_count_is_required_and_legacy_boolean_is_unchanged() {
    for expected in [1, 13, 32] {
        for count in [0, 1, expected, expected + 1] {
            for success in [false, true] {
                let a = Attempt { called: true, success, records: count };
                assert_eq!(a.legacy(), success);
                assert_eq!(a.complete(expected), success && count == expected);
            }
        }
    }
    assert!(!Attempt::not_called().complete(1));
    assert!(!Attempt::not_called().legacy());
}
#[test]
fn finite_jobs_preserve_original_record_fields_or_sequence() {
    let a = Job::record(42, -12, 7, 0x00780000, 4).unwrap();
    assert_eq!(a.expected(), 1);
    assert!(matches!(a.input, Input::Record { col: -12, row: 7, buttons: 0x00780000, flags: 4 }));
    let b = Job::sequence(42, b"\x1b[<64;5;9M").unwrap();
    assert_eq!(b.expected(), 10);
    assert_eq!(b.sequence_bytes().unwrap(), b"\x1b[<64;5;9M");
    assert!(Job::record(0, 0, 0, 0, 0).is_none());
    for data in [&b""[..], &b"x"[0..1], &[0; 33][..], &[0xff][..]] {
        assert!(Job::sequence(42, data).is_none());
    }
}
