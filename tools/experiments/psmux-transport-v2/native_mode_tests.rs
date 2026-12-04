use super::*;

#[test]
fn mode_is_an_observation_with_the_existing_two_second_freshness() {
    let now = Instant::now();
    for mode in [None, Some(0), Some(0x1f8), Some(0x3f0)] {
        assert!(Observation {
            pid: 17,
            mode,
            at: now
        }
        .fresh());
        assert!(!Observation {
            pid: 17,
            mode,
            at: now - FRESH
        }
        .fresh());
        assert!(Observation {
            pid: 17,
            mode,
            at: now
        }
        .fresh_for(Some(17)));
        for pid in [None, Some(18)] {
            assert!(!Observation {
                pid: 17,
                mode,
                at: now
            }
            .fresh_for(pid));
        }
    }
}
#[test]
fn a_delayed_result_cannot_replace_a_newer_valid_observation() {
    let now = Instant::now();
    let old = Observation {
        pid: 17,
        mode: Some(0),
        at: now - Duration::from_millis(10),
    };
    for mode in [None, Some(0x3f0)] {
        let newest = old.latest(Some((now, mode)));
        assert_eq!(newest.mode, mode);
        assert_eq!(newest.at, now);
    }
    assert_eq!(old.latest(Some((now - FRESH, None))).mode, Some(0));
    assert_eq!(old.latest(None).at, old.at);
}
#[test]
fn scoped_unknown_is_not_legacy_and_nested_or_unwinding_scopes_restore() {
    assert_eq!(snapshot(), None);
    with_snapshot(Some(None), || {
        assert_eq!(snapshot(), Some(None));
        with_snapshot(Some(Some(0x3f0)), || {
            assert_eq!(snapshot(), Some(Some(0x3f0)))
        });
        assert_eq!(snapshot(), Some(None));
        assert!(
            std::panic::catch_unwind(|| with_snapshot(Some(Some(1)), || panic!("fixture")))
                .is_err()
        );
        assert_eq!(snapshot(), Some(None));
        std::thread::spawn(|| assert_eq!(snapshot(), None))
            .join()
            .unwrap();
    });
    assert_eq!(snapshot(), None);
}
