// ASD original MIT. Complete CONTROL format results, never a success prefix.
use crate::format_budget::Scope;
use crate::wire_record::Error;
use std::sync::mpsc::Sender;
pub fn evaluate(work: impl FnOnce() -> String) -> Result<String, Error> {
    // Non-CONTROL legacy callers keep their original contract until their
    // separate sender/consumer lifetime is adapted. Never invent that owner.
    if !crate::control_command::main_owned() { return Ok(work()); }
    let scope = Scope::enter()?;
    scope.finish_control(work())
}
pub fn message(error: &Error) -> &'static str {
    match error.reason {
        "busy" => "terminal format pane busy",
        "target-changed" => "terminal format target changed",
        "job-timeout" => "terminal format request timed out",
        "shell-output-limit" => "terminal format shell output limit",
        "shell-unavailable" | "shell-read" | "shell-wait" => "terminal format helper failed",
        "native-unsupported" | "native-observation" => "terminal format process observation unavailable",
        "closed" => "terminal format connection closed",
        "evaluation-failed" => "terminal format evaluation failed",
        _ => "terminal format resource limit",
    }
}
pub fn failure(response: &Sender<String>, error: Error) {
    // Existing fixed CONTROL sentinel maps to one complete %error block.
    // No input, format text, URL, process or shell command is logged/replayed.
    crate::control_command::format_failed();
    let prefix = if crate::control_command::legacy_owned() { "ERROR: " } else { "\u{0001}ERR\u{0001}" };
    let _ = response.send(format!("{}{}", prefix, message(&error)));
}
pub fn send(response: &Sender<String>, work: impl FnOnce() -> String) {
    match evaluate(work) {
        Ok(value) => { let _ = response.send(value); }
        Err(error) => failure(response, error),
    }
}
