use super::*;
#[test]
fn only_a_complete_native_pair_can_retire_as_written() {
    assert_eq!(
        Attempt {
            called: true,
            success: true,
            records: 2
        }
        .classify(),
        Decision::Complete
    );
    for (success, records) in [(true, 1), (true, 3), (false, 0), (false, 1), (false, 2)] {
        assert_eq!(
            Attempt {
                called: true,
                success,
                records
            }
            .classify(),
            Decision::Uncertain
        );
    }
    assert_eq!(Attempt::not_called().classify(), Decision::Empty);
    assert_eq!(
        Attempt {
            called: true,
            success: true,
            records: 0
        }
        .classify(),
        Decision::Empty
    );
}

#[test]
fn legacy_boolean_is_preserved_without_using_it_as_v2_completion() {
    for called in [false, true] {
        for success in [false, true] {
            for records in 0..4 {
                let a = Attempt {
                    called,
                    success,
                    records,
                };
                assert_eq!(a.legacy(), called && success && records >= 1);
            }
        }
    }
}

#[test]
fn successful_partial_pair_resumes_only_the_unwritten_record() {
    let mut seen = Vec::new();
    let result = write_pair(|offset, length| {
        seen.push((offset, length));
        Attempt {
            called: true,
            success: true,
            records: 1,
        }
    });
    assert_eq!(result.classify(), Decision::Complete);
    assert_eq!(seen, vec![(0, 2), (1, 1)]);
}

#[test]
fn pair_zero_failure_and_invalid_count_never_restart_or_spin() {
    for results in [
        vec![Attempt {
            called: true,
            success: true,
            records: 0,
        }],
        vec![Attempt {
            called: true,
            success: false,
            records: 0,
        }],
        vec![Attempt {
            called: true,
            success: false,
            records: 1,
        }],
        vec![Attempt {
            called: true,
            success: true,
            records: 3,
        }],
        vec![
            Attempt {
                called: true,
                success: true,
                records: 1,
            },
            Attempt {
                called: true,
                success: true,
                records: 0,
            },
        ],
        vec![
            Attempt {
                called: true,
                success: true,
                records: 1,
            },
            Attempt {
                called: true,
                success: false,
                records: 1,
            },
        ],
    ] {
        let mut seen = Vec::new();
        let mut it = results.iter();
        let result = write_pair(|offset, length| {
            seen.push((offset, length));
            *it.next().expect("extra API attempt")
        });
        assert!(it.next().is_none());
        assert_eq!(seen.len(), results.len());
        if seen.len() == 2 {
            assert_eq!(seen[1], (1, 1));
        }
        assert_eq!(
            result.classify(),
            if results[0].success && results[0].records == 0 {
                Decision::Empty
            } else {
                Decision::Uncertain
            }
        );
    }
}
