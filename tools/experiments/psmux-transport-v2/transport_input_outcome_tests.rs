use super::*;
use crate::delivery_ledger::{Outcome, Stage};
#[test]
fn no_report_mouse_is_not_a_native_failure_even_without_gesture_identity() {
    assert_eq!(
        classify(Outcome::NoQueuedEvidence, false, true).unwrap(),
        ("mode-ignored", 0)
    );
    assert_eq!(
        classify(Outcome::NoQueuedEvidence, false, false)
            .unwrap_err()
            .reason,
        "native-uncertain"
    );
}
#[test]
fn started_failures_never_become_mode_ignored_or_written() {
    let written = Outcome::Written { queued_items: 1 };
    assert_eq!(
        classify(written, false, true).unwrap(),
        ("input_written", 1)
    );
    assert_eq!(
        classify(written, true, true).unwrap_err().reason,
        "native-uncertain"
    );
    for (stage, reason) in [
        (Stage::ConsoleControl, "control-uncertain"),
        (Stage::ConsoleWrite, "console-uncertain"),
    ] {
        let outcome = Outcome::Failed {
            stage,
            kind: std::io::ErrorKind::Other,
        };
        assert_eq!(classify(outcome, false, true).unwrap_err().reason, reason);
    }
}

#[test]
fn a_real_release_retires_only_written_or_confirmed_mode_no_report() {
    assert!(release_may_retire("input_written"));
    assert!(release_may_retire("mode-ignored"));
    for refusal in [
        "mode-stale",
        "native-capacity",
        "native-unsupported",
        "input-disabled",
        "expired",
    ] {
        assert!(!release_may_retire(refusal));
    }
}
