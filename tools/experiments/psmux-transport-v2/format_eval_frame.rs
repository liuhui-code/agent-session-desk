// ASD original MIT. Explicit, restorable evaluator-local flags, not AppState.
// This is a child of format so the original legacy thread-local API stays intact.
pub struct Frame {
    pub pane: Option<usize>,
    pub buffer: Option<usize>,
    pub named_buffer: Option<String>,
    pub client: Option<u64>,
    pub untimed: bool,
    pub sessionless: bool,
    pub asynchronous: bool,
}
pub fn capture() -> Frame {
    let named_buffer = super::NAMED_BUFFER_OVERRIDE.with(|slot| {
        let value = slot.borrow();
        value.as_ref().and_then(|name| {
            crate::format_budget::allocation(name.len()).then(|| name.clone())
        })
    });
    Frame {
        pane: super::PANE_POS_OVERRIDE.get(),
        buffer: super::BUFFER_IDX_OVERRIDE.get(), named_buffer,
        client: super::CLIENT_OVERRIDE.get(),
        untimed: super::NO_STRFTIME.get(), sessionless: super::SESSIONLESS.get(),
        asynchronous: super::FORMAT_ASYNC.get(),
    }
}
impl Frame {
    fn swap(self) -> Self {
        Self {
            pane: super::PANE_POS_OVERRIDE.replace(self.pane),
            buffer: super::BUFFER_IDX_OVERRIDE.replace(self.buffer),
            named_buffer: super::NAMED_BUFFER_OVERRIDE.with(|slot| slot.replace(self.named_buffer)),
            client: super::CLIENT_OVERRIDE.replace(self.client),
            untimed: super::NO_STRFTIME.replace(self.untimed),
            sessionless: super::SESSIONLESS.replace(self.sessionless),
            asynchronous: super::FORMAT_ASYNC.replace(self.asynchronous),
        }
    }
    pub fn run<T>(self, work: impl FnOnce() -> T) -> T {
        struct Restore(Option<Frame>);
        impl Drop for Restore {
            fn drop(&mut self) { if let Some(frame) = self.0.take() { drop(frame.swap()); } }
        }
        let _restore = Restore(Some(self.swap()));
        work()
    }
}
