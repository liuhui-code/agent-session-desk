// ASD original MIT. Expansion errors are control flow, never executable text.
use crate::wire_record::Error;
use std::sync::mpsc;
use std::time::Duration;
pub type Reply = Result<String, Error>;
pub fn error(reason: &'static str) -> Error { Error::new("control-format", reason, 0, 0) }
pub fn receive(receiver: mpsc::Receiver<Reply>, timeout: Duration) -> Reply {
    receiver.recv_timeout(timeout).map_err(|error| match error {
        mpsc::RecvTimeoutError::Timeout => self::error("job-timeout"),
        mpsc::RecvTimeoutError::Disconnected => self::error("closed"),
    })?
}
pub fn evaluate(work: impl FnOnce() -> String) -> Reply {
    let scope = crate::format_budget::Scope::enter()?;
    scope.finish(work())
}
pub fn failure(error: Error) -> String {
    crate::control_command::format_failed();
    format!("\u{0001}ERR\u{0001}{}", crate::control_format_result::message(&error))
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn closed_and_timeout_never_return_source_or_choose_a_value() {
        let (tx, rx) = mpsc::channel(); drop(tx);
        assert_eq!(receive(rx, Duration::from_millis(5)).unwrap_err().reason, "closed");
        let (_tx, rx) = mpsc::channel();
        assert_eq!(receive(rx, Duration::ZERO).unwrap_err().reason, "job-timeout");
    }
    #[test]
    fn result_and_error_remain_distinct_even_when_text_looks_like_failure() {
        let (tx, rx) = mpsc::channel();
        tx.send(Ok("\u{0001}ERR\u{0001}literal".into())).unwrap();
        assert_eq!(receive(rx, Duration::ZERO).unwrap(), "\u{0001}ERR\u{0001}literal");
        let (tx, rx) = mpsc::channel(); tx.send(Err(error("resource-limit"))).unwrap();
        assert_eq!(receive(rx, Duration::ZERO).unwrap_err().reason, "resource-limit");
    }
    #[test]
    fn unowned_expansion_still_refuses_failed_or_oversized_values() {
        assert!(evaluate(|| { crate::format_budget::refuse(); "partial".into() }).is_err());
        assert!(evaluate(|| "x".repeat(crate::format_budget::RESULT + 1)).is_err());
        assert_eq!(evaluate(|| "original".into()).unwrap(), "original");
    }
}
