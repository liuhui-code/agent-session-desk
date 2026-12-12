// ASD original MIT. One scoped owner for the original typed preview graph.
// Reuse the snapshot pool/allocator policy; no output, parser or worker clone.
use crate::{snapshot_memory::Budget, transport_memory::SharedText};
use std::{cell::RefCell, rc::Rc, fmt, io};
const STRING: usize = crate::format_budget::STRING;
const CELLS: usize = crate::wire_json::MAX_RUNS as usize;
// Fixed VT cells store <=32B; 4MiB admits 100000 cells plus metadata,
// while remaining finite independently of the 8MiB live graph ceiling.
const WORK: usize = 4 * 1024 * 1024;
const NODES: usize = 512;
const DEPTH: usize = 32;
struct State { memory: Budget, failed: bool, work: usize, cells: usize, nodes: usize, depth: usize }
type Shared = Rc<RefCell<State>>;
thread_local! { static ACTIVE: RefCell<Option<Shared>> = const { RefCell::new(None) }; }
fn resource() -> io::Error { io::Error::from(io::ErrorKind::OutOfMemory) }
fn with<T>(absent: impl FnOnce() -> T, present: impl FnOnce(&mut State) -> T) -> T {
    ACTIVE.with(|slot| match slot.borrow().as_ref() { Some(state) => present(&mut state.borrow_mut()), None => absent() })
}
impl State {
    fn result<T>(&mut self, result: Result<T, ()>) -> Option<T> {
        match result { Ok(value) => Some(value), Err(()) => { self.failed = true; None } }
    }
    fn steps(&mut self, n: usize) -> bool {
        if self.failed { return false; }
        if let Some(next) = self.work.checked_add(n).filter(|n| *n <= WORK) { self.work = next; true }
        else { self.failed = true; false }
    }
}
pub struct Owned<T> { value: T, _memory: Shared }
impl<T> fmt::Debug for Owned<T> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result { f.write_str("OwnedTypedLayout") }
}
impl<T> Owned<T> {
    pub fn value(&self) -> &T { &self.value }
    // The only production escape is already independently leased JSON. The
    // closure retires all typed fields before their original graph quote.
    pub fn encode(self, encode: impl FnOnce(T) -> io::Result<SharedText>) -> io::Result<SharedText> {
        let Self { value, _memory } = self;
        let result = encode(value);
        drop(_memory);
        result
    }
}
pub fn capture<T>(capture: impl FnOnce() -> io::Result<T>) -> io::Result<Owned<T>> {
    let previous = ACTIVE.with(|slot| slot.borrow().clone());
    let memory = match &previous {
        Some(memory) => memory.clone(),
        None => {
            let mut memory = Budget::new();
            // Quote TLS owner/Rc control block and bounded per-cell colour
            // temporaries before the first heap allocation. Permanent fields
            // are charged separately and keep this same owner.
            memory.storage(4096 + std::mem::size_of::<State>() + 64).map_err(|_| resource())?;
            Rc::new(RefCell::new(State { memory, failed: false, work: 0, cells: 0, nodes: 0, depth: 0 }))
        }
    };
    struct Restore(Option<Shared>);
    impl Drop for Restore { fn drop(&mut self) { ACTIVE.with(|slot| *slot.borrow_mut() = self.0.take()); } }
    let _restore = Restore(ACTIVE.with(|slot| slot.replace(Some(memory.clone()))));
    let result = capture();
    if memory.borrow().failed { drop(result); return Err(resource()); }
    result.map(|value| Owned { value, _memory: memory })
}
pub fn active() -> bool { ACTIVE.with(|slot| slot.borrow().is_some()) }
pub fn failed() -> bool { with(|| false, |s| s.failed) }
pub fn work(n: usize) -> bool { with(|| true, |s| s.steps(n)) }
pub fn windows(n: usize) -> bool {
    with(|| true, |s| { if n > crate::format_task_topology::MAX { s.failed = true; false } else { s.steps(n) } })
}
pub struct Node(Option<Shared>);
impl Drop for Node {
    fn drop(&mut self) { if let Some(state) = &self.0 { state.borrow_mut().depth -= 1; } }
}
pub fn node() -> Option<Node> {
    ACTIVE.with(|slot| {
        let source = slot.borrow();
        let Some(memory) = source.as_ref() else { return Some(Node(None)); };
        let mut state = memory.borrow_mut();
        if !state.steps(1) { return None; }
        if state.nodes == NODES || state.depth == DEPTH { state.failed = true; return None; }
        state.nodes += 1; state.depth += 1;
        Some(Node(Some(memory.clone())))
    })
}
pub fn cells(n: usize) -> bool {
    with(|| true, |s| {
        if !s.steps(n) { return false; }
        if let Some(next) = s.cells.checked_add(n).filter(|n| *n <= CELLS) { s.cells = next; true }
        else { s.failed = true; false }
    })
}
pub fn vector<T>(capacity: usize) -> Vec<T> {
    if active() { Vec::new() } else { Vec::with_capacity(capacity) }
}
pub fn push<T>(values: &mut Vec<T>, value: T) -> bool {
    if !active() { values.push(value); return true; }
    with(|| unreachable!(), |s| {
        if !s.steps(1) { return false; }
        let result = s.memory.push(values, value); s.result(result).is_some()
    })
}
pub fn copy_slice<T: Copy>(values: &[T]) -> Vec<T> {
    if !active() { return values.to_vec(); }
    let mut out = Vec::new();
    for value in values { if !push(&mut out, *value) { break; } }
    out
}
pub fn text(value: &str) -> String {
    with(|| value.to_owned(), |s| {
        if value.len() > STRING { s.failed = true; return String::new(); }
        if !s.steps(value.len() + 1) { return String::new(); }
        let result = s.memory.text(value); s.result(result).unwrap_or_default()
    })
}
pub fn optional_text(value: &Option<String>) -> Option<String> { value.as_deref().map(text) }
pub fn append(out: &mut String, value: &str) {
    if !active() { out.push_str(value); return; }
    with(|| unreachable!(), |s| {
        if out.len().checked_add(value.len()).is_none_or(|n| n > STRING) { s.failed = true; return; }
        if !s.steps(value.len() + 1) { return; }
        let result = s.memory.append(out, value); s.result(result);
    });
}
pub fn color(value: vt100::Color) -> String {
    if !active() { return crate::util::color_to_name(value).into_owned(); }
    // The pinned u8 RGB/index formatter allocates at most 32 bytes. Reserve
    // its owned result and allocator envelope before calling it.
    let admitted = with(|| false, |s| {
        if !s.steps(1) { return false; }
        let result = s.memory.storage(64); s.result(result).is_some()
    });
    if !admitted { return String::new(); }
    crate::util::color_to_name(value).into_owned()
}
