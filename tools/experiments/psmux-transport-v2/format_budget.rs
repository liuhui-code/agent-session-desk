// ASD original MIT. Scoped producer admission; no global allocator replacement.
use crate::transport_memory::{global, Lease};
use crate::wire_record::Error;
use std::cell::RefCell;
pub const TEMP: usize = 2 * 1024 * 1024;
pub const STRING: usize = 64 * 1024;
pub const RESULT: usize = 8192;
pub const DEPTH: usize = 32;
pub const WORK: usize = 65_536;
struct State { memory: Lease, failure: Option<Error>, depth: usize, work: usize, native_reserved: bool }
thread_local! { static ACTIVE: RefCell<Option<State>> = const { RefCell::new(None) }; }
pub struct Scope { owner: bool }
fn bad(reason: &'static str) -> Error { Error::new("control-format", reason, 0, 0) }
pub fn active() -> bool { ACTIVE.with(|slot| slot.borrow().is_some()) }
pub fn current_error() -> Option<Error> { ACTIVE.with(|slot| slot.borrow().as_ref().and_then(|s| s.failure.clone())) }
pub fn failed() -> bool { ACTIVE.with(|slot| slot.borrow().as_ref().is_some_and(|s| s.failure.is_some())) }
pub fn refuse() {
    ACTIVE.with(|slot| {
        if let Some(state) = slot.borrow_mut().as_mut() {
            state.failure.get_or_insert_with(|| bad("resource-limit"));
        }
    });
}
pub fn busy() {
    ACTIVE.with(|slot| {
        if let Some(state) = slot.borrow_mut().as_mut() {
            state.failure.get_or_insert_with(|| bad("busy"));
        }
    });
}
pub fn fail(error: Error) {
    ACTIVE.with(|slot| {
        if let Some(state) = slot.borrow_mut().as_mut() { state.failure.get_or_insert(error); }
    });
}
impl Scope {
    // Internal observation replies keep their original job's prepaid 256KiB
    // scratch owner. They are not public CONTROL results (which stay <=8KiB).
    pub fn finish_value(self, value: String) -> Result<String, Error> {
        let error = ACTIVE.with(|slot| slot.borrow().as_ref().and_then(|s| s.failure.clone()));
        if let Some(error) = error { drop(value); return Err(error); }
        if value.len() > STRING || value.capacity() > STRING {
            drop(value); return Err(bad("resource-limit"));
        }
        Ok(value)
    }
    // Internal multi-field results retain their entire producer envelope even
    // on failure, until the caller drops the fields/frame assembly references.
    pub fn retain_render(self) -> Result<(Lease, Option<Error>), Error> {
        if !self.owner { return Err(bad("nested-render")); }
        let state = ACTIVE.with(|slot| slot.borrow_mut().take()).ok_or_else(|| bad("missing-owner"))?;
        Ok((state.memory, state.failure))
    }
    pub fn enter() -> Result<Self, Error> {
        ACTIVE.with(|slot| {
            let mut slot = slot.borrow_mut();
            if slot.is_some() { return Ok(Self { owner: false }); }
            let memory = global().take(std::mem::size_of::<State>() + 128)
                .ok_or_else(|| bad("resource-limit"))?;
            *slot = Some(State { memory, failure: None, depth: 0, work: 0, native_reserved: false });
            Ok(Self { owner: true })
        })
    }
    // Dynamic CONTROL's original 2MiB owner already prepays the retained cache
    // and this <=8KiB value. This scope covers evaluator temporaries only.
    pub fn finish(self, value: String) -> Result<String, Error> {
        ACTIVE.with(|slot| {
            let slot = slot.borrow();
            if let Some(error) = slot.as_ref().and_then(|s| s.failure.clone()) { drop(value); return Err(error); }
            if value.len() > RESULT { drop(value); return Err(bad("result-limit")); }
            Ok(value)
        })
    }
    pub fn finish_control(self, mut value: String) -> Result<String, Error> {
        let error = ACTIVE.with(|slot| slot.borrow().as_ref().and_then(|s| s.failure.clone()));
        if let Some(error) = error { drop(value); return Err(error); }
        if value.len() > RESULT { drop(value); return Err(bad("result-limit")); }
        if !self.owner { drop(value); return Err(bad("nested-result")); }
        if value.capacity() > RESULT {
            if !allocation(value.len()) { drop(value); return Err(bad("resource-limit")); }
            let mut compact = String::new();
            if compact.try_reserve_exact(value.len()).is_err() {
                drop(value); return Err(bad("resource-limit"));
            }
            compact.push_str(&value);
            value = compact;
        }
        let quote = value.capacity() + std::mem::size_of::<String>() + 128;
        if !workspace(quote) { drop(value); return Err(bad("resource-limit")); }
        let Some(mut state) = ACTIVE.with(|slot| slot.borrow_mut().take()) else {
            drop(value); return Err(bad("missing-owner"));
        };
        let Some(memory) = state.memory.split(quote) else {
            drop(value); drop(state); return Err(bad("resource-limit"));
        };
        // Original CONTROL parse scope lives through the full response write,
        // or its still-owned Main request on EOF. Transfer only live capacity;
        // dead evaluator scratch cannot starve another pane's result budget.
        if let Err(memory) = crate::control_command::retain_result(memory) {
            drop(value); drop(memory); drop(state); return Err(bad("expired"));
        }
        drop(state);
        Ok(value)
    }
}
impl Drop for Scope {
    fn drop(&mut self) {
        if self.owner { ACTIVE.with(|slot| { slot.borrow_mut().take(); }); }
    }
}
pub struct Depth(bool);
pub fn steps(count: usize) -> bool {
    ACTIVE.with(|slot| {
        let mut slot = slot.borrow_mut();
        let Some(state) = slot.as_mut() else { return true };
        if state.failure.is_some() { return false; }
        if let Some(next) = state.work.checked_add(count).filter(|n| *n <= WORK) {
            state.work = next; true
        } else { state.failure = Some(bad("work-limit")); false }
    })
}
pub fn enter() -> Option<Depth> {
    ACTIVE.with(|slot| {
        let mut slot = slot.borrow_mut();
        let Some(state) = slot.as_mut() else { return Some(Depth(false)) };
        if state.failure.is_some() { return None; }
        if state.depth >= DEPTH {
            state.failure = Some(bad("depth-limit")); return None;
        }
        state.depth += 1;
        Some(Depth(true))
    })
}
impl Drop for Depth {
    fn drop(&mut self) {
        if self.0 {
            ACTIVE.with(|slot| {
                if let Some(state) = slot.borrow_mut().as_mut() { state.depth = state.depth.saturating_sub(1); }
            });
        }
    }
}
// A cumulative conservative envelope includes old/new strings, temporary
// projections and allocator growth, and stays leased until the original scope
// exits. No request is admitted by a check of only its eventual output size.
pub fn allocation(bytes: usize) -> bool {
    charge(bytes.checked_mul(4).and_then(|n| n.checked_add(128)), bytes <= STRING)
}
pub fn workspace(bytes: usize) -> bool { charge(bytes.checked_add(128), true) }
fn charge(cost: Option<usize>, valid: bool) -> bool {
    ACTIVE.with(|slot| {
        let mut slot = slot.borrow_mut();
        let Some(state) = slot.as_mut() else { return true };
        if state.failure.is_some() { return false; }
        let ok = valid && cost.is_some_and(|cost| {
            state.memory.bytes().checked_add(cost).is_some_and(|n| n <= TEMP)
                && state.memory.grow(cost)
        });
        if !ok { state.failure = Some(bad("resource-limit")); }
        ok
    })
}

// Native observations are sequential in one worker. Reuse one admitted peak
// workspace for the job; never add 1.5MiB for each variable in a format.
pub fn native_workspace() -> bool {
    if ACTIVE.with(|slot| slot.borrow().as_ref().is_some_and(|s| s.native_reserved)) { return !failed(); }
    if !active() || !workspace(crate::format_process::BYTES) { return false; }
    ACTIVE.with(|slot| { if let Some(s) = slot.borrow_mut().as_mut() { s.native_reserved = true; } });
    true
}
