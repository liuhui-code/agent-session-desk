// ASD original MIT. Finite temporary work for original fast-layout production.
use crate::{snapshot_memory::Budget, types::AppState};
use std::{cell::RefCell, io};
const NODES: usize = 512;
const DEPTH: usize = 32;
const CELLS: usize = 100000;
const WORK: usize = 4 * 1024 * 1024;
struct State { memory: Budget, nodes: usize, depth: usize, cells: usize, work: usize, failed: bool }
thread_local! { static ACTIVE: RefCell<Option<State>> = const { RefCell::new(None) }; }
fn resource() -> io::Error { io::Error::from(io::ErrorKind::OutOfMemory) }
fn with<T>(absent: impl FnOnce() -> T, present: impl FnOnce(&mut State) -> T) -> T {
    ACTIVE.with(|slot| match slot.borrow_mut().as_mut() { Some(state) => present(state), None => absent() })
}
fn failed() -> bool { with(|| false, |s| s.failed) }
fn steps(s: &mut State, n: usize) -> bool {
    if s.failed { return false; }
    if let Some(n) = s.work.checked_add(n).filter(|n| *n <= WORK) { s.work = n; true }
    else { s.failed = true; false }
}
pub fn run<T>(capture: impl FnOnce() -> io::Result<T>) -> io::Result<T> {
    if ACTIVE.with(|slot| slot.borrow().is_some()) {
        let result = capture(); return if result.is_err() { result } else if failed() { Err(resource()) } else { result };
    }
    let mut memory = Budget::new();
    // The known bounded native call stack, path Vec and colour-format scratch.
    // Snapshots and returned CaptureText keep independent real capacity owners.
    memory.storage(65536).map_err(|_| resource())?;
    struct Restore;
    impl Drop for Restore { fn drop(&mut self) { ACTIVE.with(|slot| drop(slot.take())); } }
    ACTIVE.with(|slot| *slot.borrow_mut() = Some(State { memory, nodes: 0, depth: 0, cells: 0, work: 0, failed: false }));
    let _restore = Restore;
    let result = crate::preview_capture::observe(capture);
    if result.is_err() { result } else if failed() { Err(resource()) } else { result }
}
pub fn windows(n: usize) -> bool { with(|| true, |s| { if n > 256 { s.failed = true; false } else { steps(s, n) } }) }
pub struct Node(bool);
impl Drop for Node { fn drop(&mut self) { if self.0 { with(|| (), |s| s.depth -= 1); } } }
pub fn node() -> Option<Node> {
    if crate::preview_capture::failed() { return None; }
    with(|| Some(Node(false)), |s| {
        if !steps(s, 1) || s.nodes == NODES || s.depth == DEPTH { s.failed = true; return None; }
        s.nodes += 1; s.depth += 1; Some(Node(true))
    })
}
pub fn cells(n: usize) -> bool {
    with(|| true, |s| {
        if !steps(s, n) { return false; }
        if let Some(total) = s.cells.checked_add(n).filter(|n| *n <= CELLS) { s.cells = total; true }
        else { s.failed = true; false }
    })
}
pub fn work(n: usize) -> bool { with(|| true, |s| steps(s, n)) }
pub fn push<T>(values: &mut Vec<T>, value: T) -> bool {
    if !ACTIVE.with(|slot| slot.borrow().is_some()) { values.push(value); return true; }
    with(|| unreachable!(), |s| {
        if !steps(s, 1) { return false; }
        if s.memory.push(values, value).is_ok() { true } else { s.failed = true; false }
    })
}
pub fn publish(app: &mut AppState) {
    app.copy_pos_published = if app.mode.in_copy() { app.copy_anchor.and(app.copy_pos) } else { None };
}
pub fn observe<T>(app: &mut AppState, capture: impl FnOnce(&mut AppState) -> T) -> io::Result<T> {
    if !crate::legacy_state::tree_safe(app) { return Err(resource()); }
    crate::preview_capture::observe(|| Ok(capture(app)))
}

pub fn shape(sizes: usize, children: usize) -> bool {
    with(|| true, |s| {
        if sizes > NODES || children > NODES { s.failed = true; return false; }
        steps(s, sizes + children)
    })
}

// Automatic refresh shares the push deadline: a busy live parser must not
// publish its old copy snapshot and then clear the only dirty signal.
pub fn refresh(app: &mut AppState) {
    if let Err(error) = observe(app, crate::copy_mode::tick_auto_refresh) {
        if error.kind() == io::ErrorKind::WouldBlock { crate::legacy_state::defer_push(); }
    }
}
