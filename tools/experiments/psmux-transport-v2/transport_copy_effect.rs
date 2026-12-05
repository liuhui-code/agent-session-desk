// ASD original MIT. Main-thread scoped copy effects; no worker or host API.
use crate::event_source::Source;
use crate::transport_endpoint_state::Shared;
use crate::transport_memory::{global, Lease};
use crate::types::AppState;
use crate::wire_record::Error;
use std::cell::RefCell;
use std::sync::{Arc, Weak};
struct Context {
    source: Arc<Source>,
    shared: Weak<Shared>,
    request: u64,
    event: u64,
    steps: usize,
    failure: Option<Error>,
    _memory: Lease,
}
thread_local! {static ACTIVE:RefCell<Option<Context>>=const{RefCell::new(None)};}
fn bad(reason: &'static str) -> Error {
    Error::new("copy", reason, 0, 0)
}
pub fn reject(error: Error) {
    ACTIVE.with(|v| {
        if let Some(c) = v.borrow_mut().as_mut() {
            if c.failure.is_none() {
                c.failure = Some(error)
            }
        }
    })
}
pub fn active() -> bool {
    ACTIVE.with(|v| v.borrow().is_some())
}
pub fn count(count: usize) -> std::io::Result<usize> {
    ACTIVE.with(|v| {
        let mut v = v.borrow_mut();
        if let Some(c) = v.as_mut() {
            c.steps = c.steps.saturating_add(count);
            if count > 200 || c.steps > 65536 {
                c.failure = Some(bad("interaction-work-limit"));
                return Err(std::io::ErrorKind::Other.into());
            }
        }
        Ok(count)
    })
}
pub fn prepare_yank(app: &mut AppState) -> std::io::Result<Option<Lease>> {
    if !active() {
        return Ok(None);
    }
    let result = crate::transport_copy_capture::allocation(app)
        .and_then(|bytes| global().take(bytes).ok_or_else(|| bad("resource-limit")));
    match result {
        Ok(lease) => Ok(Some(lease)),
        Err(e) => {
            ACTIVE.with(|v| v.borrow_mut().as_mut().unwrap().failure = Some(e));
            Err(std::io::ErrorKind::Other.into())
        }
    }
}
pub fn prepare_end_yank(app: &mut AppState, row: u16, col: u16) -> std::io::Result<Option<Lease>> {
    if !active() {
        return Ok(None);
    }
    let result = crate::transport_copy_capture::end_allocation(app, row, col)
        .and_then(|bytes| global().take(bytes).ok_or_else(|| bad("resource-limit")));
    match result {
        Ok(lease) => Ok(Some(lease)),
        Err(e) => {
            reject(e);
            Err(std::io::ErrorKind::Other.into())
        }
    }
}
// Some means the original legacy/system effect MUST stay suppressed, even
// on failure. An original request can create at most one reliable yank.
pub fn finish_yank(text: &str) -> Option<std::io::Result<()>> {
    ACTIVE.with(|v| {
        let mut context = v.borrow_mut();
        let c = context.as_mut()?;
        let result = (|| {
            if c.event != 0 {
                return Err(bad("duplicate-yank"));
            }
            if text.is_empty() {
                return Ok(());
            }
            let shared = c.shared.upgrade().ok_or_else(|| bad("closed"))?;
            c.event = c.source.user_yank(&shared, c.request, text)?;
            Ok(())
        })();
        Some(match result {
            Ok(()) => Ok(()),
            Err(e) => {
                c.failure = Some(e);
                Err(std::io::ErrorKind::Other.into())
            }
        })
    })
}
struct Reset;
impl Drop for Reset {
    fn drop(&mut self) {
        ACTIVE.with(|v| {
            v.borrow_mut().take();
        });
    }
}
pub fn run(
    source: Arc<Source>,
    shared: &Arc<Shared>,
    request: u64,
    work: impl FnOnce() -> std::io::Result<()>,
) -> Result<u64, Error> {
    if active() {
        return Err(bad("nested-operation"));
    }
    let memory = global()
        .take(std::mem::size_of::<Context>() + 1024)
        .ok_or_else(|| bad("resource-limit"))?;
    ACTIVE.with(|v| {
        *v.borrow_mut() = Some(Context {
            source,
            shared: Arc::downgrade(shared),
            request,
            event: 0,
            steps: 0,
            failure: None,
            _memory: memory,
        })
    });
    let _reset = Reset;
    let result = work();
    ACTIVE.with(|v| {
        let c = v.borrow();
        let c = c.as_ref().unwrap();
        if let Some(e) = &c.failure {
            return Err(e.clone());
        };
        if result.is_err() {
            return Err(bad("native-copy-failed"));
        };
        Ok(c.event)
    })
}
// Only finite synchronous copy commands may run inside this original scope.
// Queuing SendKeysX would lose the origin and regain a legacy clipboard exit.
pub fn allowed_binding(name: &str, count: usize) -> bool {
    count > 0
        && count <= 200
        && matches!(
            name,
            "cancel"
                | "begin-selection"
                | "select-line"
                | "clear-selection"
                | "rectangle-toggle"
                | "cursor-up"
                | "cursor-down"
                | "cursor-left"
                | "cursor-right"
                | "start-of-line"
                | "end-of-line"
                | "back-to-indentation"
                | "history-top"
                | "history-bottom"
                | "page-up"
                | "page-down"
                | "halfpage-up"
                | "halfpage-down"
                | "scroll-up"
                | "scroll-down"
                | "next-word"
                | "next-word-end"
                | "previous-word"
                | "next-space"
                | "next-space-end"
                | "previous-space"
                | "next-paragraph"
                | "previous-paragraph"
                | "copy-selection"
                | "copy-selection-and-cancel"
                | "copy-selection-no-clear"
                | "copy-end-of-line"
                | "copy-end-of-line-and-cancel"
                | "search-again"
                | "search-reverse"
                | "other-end"
        )
}
