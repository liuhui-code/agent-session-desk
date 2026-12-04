// ASD original MIT. Observe the existing router, never invent a new signal path.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Attempt {
    generated: Option<bool>,
    state_ready: bool,
}
impl Attempt {
    pub fn skipped(state_ready: bool) -> Self {
        Self {
            generated: None,
            state_ready,
        }
    }
    pub fn signal(success: bool, state_ready: bool) -> Self {
        Self {
            generated: Some(success),
            state_ready,
        }
    }
    // The original bool reports GenerateConsoleCtrlEvent, not mode restoration
    // or whether a deliberately skipped broadcast should be followed by ETX.
    pub fn legacy(self) -> bool {
        self.generated == Some(true)
    }
    pub fn may_write_etx(self) -> bool {
        self.state_ready && self.generated != Some(false)
    }
}
pub struct Queued {
    pub pid: u32,
    pub receipt: crate::delivery_ledger::Reporter,
}
// true is ownership, not a delivery receipt. An unsupported legacy writer
// leaves its original router + ETX call site untouched; refusal cannot bypass.
pub fn dispatch(writer: &mut dyn crate::pane::PaneInputSink, pid: u32) -> bool {
    !matches!(
        writer.queue_interrupt(pid),
        Err(crate::native_key::Admission::Unsupported)
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn only_confirmed_routing_allows_the_original_single_etx() {
        for ready in [false, true] {
            assert_eq!(Attempt::skipped(ready).may_write_etx(), ready);
            assert!(!Attempt::skipped(ready).legacy());
            for success in [false, true] {
                let a = Attempt::signal(success, ready);
                assert_eq!(a.legacy(), success);
                assert_eq!(a.may_write_etx(), ready && success);
            }
        }
    }
}
