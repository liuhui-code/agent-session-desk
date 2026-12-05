// ASD original MIT. Original native evidence, independent of gesture identity.
use crate::delivery_ledger::{Outcome, Stage};
use crate::wire_record::Error;
pub fn classify(outcome: Outcome, failed: bool, mouse: bool) -> Result<(&'static str, u64), Error> {
    let error = |reason| Error::new("input", reason, 0, 0);
    match outcome {
        Outcome::Written { queued_items } if !failed => Ok(("input_written", queued_items)),
        Outcome::NoQueuedEvidence if mouse && !failed => Ok(("mode-ignored", 0)),
        Outcome::Failed {
            stage: Stage::ConsoleControl,
            ..
        } => Err(error("control-uncertain")),
        Outcome::Failed {
            stage: Stage::ConsoleWrite,
            ..
        } => Err(error("console-uncertain")),
        _ => Err(error("native-uncertain")),
    }
}
// A known refusal to send the real up cannot rearm a press that was written.
// Only native completion or a mode-defined no-report closes that gesture.
pub fn release_may_retire(reason: &str) -> bool {
    matches!(reason, "input_written" | "mode-ignored")
}
#[cfg(test)]
#[path = "transport_input_outcome_tests.rs"]
mod tests;
