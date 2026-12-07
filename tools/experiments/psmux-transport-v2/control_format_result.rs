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
pub fn failure(response: &Sender<String>, error: Error) {
    // Existing fixed CONTROL sentinel maps to one complete %error block.
    // No input, format text, URL, process or shell command is logged/replayed.
    crate::control_command::format_failed();
    let message = if error.reason == "busy" { "terminal format pane busy" }
        else { "terminal format resource limit" };
    let _ = response.send(format!("\u{0001}ERR\u{0001}{}", message));
}
pub fn send(response: &Sender<String>, work: impl FnOnce() -> String) {
    match evaluate(work) {
        Ok(value) => { let _ = response.send(value); }
        Err(error) => failure(response, error),
    }
}
