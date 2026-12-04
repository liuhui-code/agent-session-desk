use super::*;

#[test]
fn swallowed_io_failure_still_fails_only_its_dispatch_with_static_kind() {
    let result = run(|| {
        record(Phase::Enqueue, ErrorKind::BrokenPipe);
        let _ = io::<()>(Err(std::io::Error::new(
            ErrorKind::Other,
            "private synthetic cause",
        )));
        Ok(7)
    });
    assert_eq!(
        result,
        Err(Failure {
            phase: Phase::Enqueue,
            kind: ErrorKind::BrokenPipe
        })
    );
    assert!(!format!("{result:?}").contains("private"));
    assert_eq!(run(|| Ok(9)), Ok(9));
    record(Phase::Admission, ErrorKind::WouldBlock);
    assert_eq!(run(|| Ok(11)), Ok(11));
}
#[test]
fn observation_does_not_leak_between_threads_or_after_unwind() {
    assert_eq!(
        run(|| {
            std::thread::spawn(|| record(Phase::Native, ErrorKind::BrokenPipe))
                .join()
                .unwrap();
            Ok(3)
        }),
        Ok(3)
    );
    let _ = std::panic::catch_unwind(|| run::<()>(|| panic!("public fixture unwind")));
    assert_eq!(run(|| Ok(4)), Ok(4));
}
#[test]
fn nested_dispatch_cannot_replace_or_erase_the_outer_first_error() {
    let result = run(|| {
        record(Phase::Admission, ErrorKind::WouldBlock);
        assert!(run(|| Ok(())).is_err());
        Ok(())
    });
    assert_eq!(
        result,
        Err(Failure {
            phase: Phase::Admission,
            kind: ErrorKind::WouldBlock
        })
    );
    assert_eq!(run(|| Ok(())), Ok(()));
}
