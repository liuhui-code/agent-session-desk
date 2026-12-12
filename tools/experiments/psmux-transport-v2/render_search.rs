// ASD original MIT. Read-only, exact-screen internal format observation.
// No AppState, writer or terminal text snapshot crosses to a worker.
use crate::{format_budget as budget, types::Pane, wire_record::Error};
use std::sync::{Arc, Weak, Mutex, atomic::{AtomicU64, Ordering}};
#[derive(Clone, PartialEq, Eq)]
pub struct Key { pub pattern: Arc<str>, pub regex: bool, pub insensitive: bool }
impl Key {
    pub fn new(pattern: &str, regex: bool, insensitive: bool) -> Option<Self> {
        if pattern.len() > 1024 { budget::refuse(); return None; }
        if !budget::steps(pattern.len() + 1) || !budget::allocation(pattern.len() + 64) { return None; }
        Some(Self { pattern: Arc::from(pattern), regex, insensitive })
    }
}
#[derive(Clone)]
pub struct Stamp { term: Weak<Mutex<vt100::Parser>>, version: Weak<AtomicU64>, value: u64, rows: u16, cols: u16, scrollback: usize }
impl Stamp {
    pub fn new(p: &Pane) -> Option<Self> {
        let parser = crate::format_lock::acquire(&p.term).ok()?;
        Some(Self { term: Arc::downgrade(&p.term), version: Arc::downgrade(&p.data_version),
            value: p.data_version.load(Ordering::Acquire), rows: p.last_rows, cols: p.last_cols, scrollback: parser.screen().scrollback() })
    }
    pub fn view(&self) -> usize { self.scrollback }
    pub fn same_view(&self, other: &Self) -> bool { self.scrollback == other.scrollback }
    pub fn current_view(&self, p: &Pane) -> bool {
        // Main completion must never wait on another observer's parser lock.
        p.term.try_lock().ok().is_some_and(|parser| parser.screen().scrollback() == self.scrollback
            && parser.screen().size() == (self.rows, self.cols))
    }
    pub fn live(&self) -> Result<(), Error> {
        if self.version.upgrade().is_some_and(|version| version.load(Ordering::Acquire) == self.value) { Ok(()) }
        else { Err(crate::format_task::error("target-changed")) }
    }
    pub fn matches(&self, p: &Pane) -> bool {
        self.term.as_ptr() == Arc::as_ptr(&p.term) && self.version.as_ptr() == Arc::as_ptr(&p.data_version)
            && self.rows == p.last_rows && self.cols == p.last_cols && self.live().is_ok()
    }
}
pub struct Snapshot { term: Arc<Mutex<vt100::Parser>>, rows: u16, cols: u16, scrollback: usize }
impl Snapshot {
    pub fn new(p: &Pane, scrollback: usize) -> Self { Self { term: p.term.clone(), rows: p.last_rows, cols: p.last_cols, scrollback } }
    pub fn observe(self, key: &Key, live: impl Fn() -> Result<(), Error>) -> Result<String, Error> {
        crate::format_task_search::observe_at(&self.term, self.rows, self.cols, &key.pattern, key.regex, key.insensitive, Some(self.scrollback), live)
    }
}
