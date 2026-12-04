use super::*;
#[test]
fn original_result_and_failure_are_observed_once_without_error_text() {
    let (_, s) = run(|| {
        assert_eq!(record(Ok::<_, u8>(12)), Ok(12));
        assert_eq!(record(Err::<u8, _>(7)), Err(7));
    })
    .unwrap();
    assert_eq!(
        s,
        Summary {
            calls: 2,
            failures: 1
        }
    );
    assert_eq!(record(Err::<u8, _>(3)), Err(3));
    assert_eq!(run(|| ()).unwrap().1, Summary::default());
}
#[test]
fn nested_observer_cannot_hide_outer_calls_and_unwind_restores_scope() {
    let (_, s) = run(|| {
        assert!(run(|| panic!("nested work must not execute")).is_err());
        let _ = record(Ok::<_, ()>(()));
    })
    .unwrap();
    assert_eq!(s.calls, 1);
    let _ = std::panic::catch_unwind(|| run(|| panic!("public synthetic failure")));
    assert!(run(|| ()).is_ok());
}
