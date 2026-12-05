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
    reserved: bool,
    host: bool,
    future: Option<Box<crate::event_source::future::YankReservation>>,
    capture: Option<Lease>,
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
// Restrict only: a disabled original gesture cannot regain host authority when
// global policy changes before its real release. Legacy helpers stay suppressed.
pub fn host_policy(enabled:bool) {
    ACTIVE.with(|v|{if let Some(c)=v.borrow_mut().as_mut(){c.host &= enabled;}});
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
    let result = crate::transport_copy_capture::allocation(app).and_then(capture_memory);
    match result {
        Ok(lease) => Ok(Some(lease)),
        Err(e) => {
            ACTIVE.with(|v| v.borrow_mut().as_mut().unwrap().failure = Some(e));
            Err(std::io::ErrorKind::Other.into())
        }
    }
}
fn capture_memory(bytes: usize) -> Result<Lease, Error> {
    ACTIVE.with(|v| {
        let mut value = v.borrow_mut();
        let c = value.as_mut().ok_or_else(|| bad("missing-context"))?;
        if c.reserved {
            c.capture.take().and_then(|mut lease| lease.split(bytes))
        } else {
            global().take(bytes)
        }.ok_or_else(|| bad("resource-limit"))
    })
}
pub fn prepare_end_yank(app: &mut AppState, row: u16, col: u16) -> std::io::Result<Option<Lease>> {
    if !active() {
        return Ok(None);
    }
    let result = crate::transport_copy_capture::end_allocation(app, row, col)
        .and_then(capture_memory);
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
            if text.is_empty() || !c.host {
                return Ok(());
            }
            let shared = c.shared.upgrade().ok_or_else(|| bad("closed"))?;
            c.event = if c.reserved {
                c.future.take().ok_or_else(|| bad("duplicate-yank"))?.publish(c.request, text)?
            } else {
                c.source.user_yank(&shared, c.request, text)?
            };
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
    run_owned(source, shared, request, None, None, work)
}
pub fn reserve_context() -> Result<Lease, Error> {
    global().take(std::mem::size_of::<Context>() + 1024).ok_or_else(|| bad("resource-limit"))
}
pub fn run_prepaid_context(
    source: Arc<Source>, shared: &Arc<Shared>, request: u64, memory: Lease,
    work: impl FnOnce() -> std::io::Result<()>,
) -> Result<u64, Error> {
    run_owned(source, shared, request, None, Some(memory), work)
}
pub fn run_reserved(
    source: Arc<Source>,
    shared: &Arc<Shared>,
    request: u64,
    prepaid: crate::transport_copy_gesture::Prepaid,
    work: impl FnOnce() -> std::io::Result<()>,
) -> Result<u64, Error> {
    run_owned(source, shared, request, Some(prepaid), None, work)
}
fn run_owned(
    source: Arc<Source>,
    shared: &Arc<Shared>,
    request: u64,
    prepaid: Option<crate::transport_copy_gesture::Prepaid>,
    memory: Option<Lease>,
    work: impl FnOnce() -> std::io::Result<()>,
) -> Result<u64, Error> {
    if active() {
        return Err(bad("nested-operation"));
    }
    const _: () = assert!(std::mem::size_of::<Context>() + 1024 <= crate::transport_copy_gesture::CONTEXT_BYTES);
    let (memory, future, capture, reserved, host) = if let Some(p) = prepaid {
        let host=p.future.is_some();
        (p.context, p.future, Some(p.capture), true, host)
    } else {
        (match memory { Some(memory) => memory, None => reserve_context()? }, None, None, false, true)
    };
    ACTIVE.with(|v| {
        *v.borrow_mut() = Some(Context {
            source,
            shared: Arc::downgrade(shared),
            request,
            event: 0,
            steps: 0,
            failure: None,
            reserved,
            host,
            future,
            capture,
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
