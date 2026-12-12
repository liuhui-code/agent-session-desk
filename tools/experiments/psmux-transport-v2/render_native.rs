// ASD original MIT. Internal native/search decoration never waits on Main.
// Shared four-worker scheduler, two-background admission; no fake CONTROL source.
use crate::{format_budget as budget, format_native::{Kind, ResultValue}, format_task_topology::Stamp};
use crate::{reply_flow::Permit, transport_memory::{global, Lease}, types::{AppState, Pane}};
use crate::wire_record::Error;
use std::sync::{Arc, Weak, Mutex, mpsc, atomic::{AtomicBool, Ordering}};
use std::time::{Instant, Duration};
const CACHE: usize = 512 * 1024;
const JOB: usize = 768 * 1024;
const ITEMS: usize = 64;
const TEXT: usize = 128 * 1024;
const TTL: Duration = Duration::from_secs(1);
#[derive(Clone, PartialEq, Eq)]
enum Observation { Native(Kind), Search(crate::render_search::Key) }
impl Observation {
    fn same(&self, other: &Self) -> bool {
        if let (Self::Search(a), Self::Search(b)) = (self, other) {
            if !budget::steps(a.pattern.len().min(b.pattern.len()) + 1) { return false; }
        }
        self == other
    }
}
enum Snapshot { Native(crate::format_native::Snapshot), Search(crate::render_search::Snapshot) }
#[derive(Clone)]
struct Source { session: usize, window: usize, pane: Stamp, screen: Option<crate::render_search::Stamp> }
impl Source {
    fn capture(app: &AppState, wi: usize, pane: &Pane, search: bool) -> Option<Self> {
        if app.windows.len() > crate::format_task_topology::MAX { return None; }
        Some(Self { session: app.session_id, window: app.windows.get(wi)?.id, pane: Stamp::new(pane), screen: if search { Some(crate::render_search::Stamp::new(pane)?) } else { None } })
    }
    fn matches(&self, p: &Pane) -> bool { self.pane.matches(p) && self.screen.as_ref().is_none_or(|screen| screen.matches(p)) }
    fn same_view(&self, other: &Self) -> bool {
        match (&self.screen, &other.screen) {
            (None, None) => true, (Some(a), Some(b)) => a.same_view(b), _ => false,
        }
    }
    fn key(&self) -> (usize, (usize, usize)) { (self.window, self.pane.key()) }
    fn locate(&self, app: &AppState, exact_view: bool) -> Option<(usize, usize)> {
        if self.session != app.session_id || app.windows.len() > crate::format_task_topology::MAX { return None; }
        let wi = app.windows.iter().position(|w| w.id == self.window)?;
        let w = &app.windows[wi];
        let pos = crate::format_task_topology::locate(w, self.pane.id).ok()?;
        let tiled = crate::tree::count_panes(&w.root);
        let p = if pos < tiled { crate::tree::get_nth_pane(&w.root, pos) }
            else { w.floating.get(pos - tiled).map(|fp| &fp.pane) }?;
        (self.matches(p) && (!exact_view || self.screen.as_ref().is_none_or(|screen| screen.current_view(p)))).then_some((wi, pos))
    }
}
struct Entry { source: Source, kind: Observation, text: String, at: Instant, pending: Weak<Ticket> }
struct Cache { entries: Vec<Entry>, cursor: usize }
struct Life { alive: AtomicBool, dirty: AtomicBool, cache: Mutex<Cache>, send: mpsc::SyncSender<Reply>, _memory: Lease }
pub struct Owner { life: Option<Arc<Life>>, receive: Option<Mutex<mpsc::Receiver<Reply>>> }
impl Owner {
    pub fn new() -> Self {
        let disabled = || Self { life: None, receive: None };
        let Some(memory) = global().take(CACHE) else { return disabled(); };
        let mut entries = Vec::new();
        if entries.try_reserve_exact(ITEMS).is_err() { return disabled(); }
        let (send, receive) = mpsc::sync_channel(2);
        Self { life: Some(Arc::new(Life { alive: AtomicBool::new(true), dirty: AtomicBool::new(false), cache: Mutex::new(Cache { entries, cursor: 0 }), send, _memory: memory })), receive: Some(Mutex::new(receive)) }
    }
}
impl Drop for Owner {
    fn drop(&mut self) { if let Some(life) = &self.life { life.alive.store(false, Ordering::Release); } }
}
struct Ticket { owner: Arc<Life>, source: Source, kind: Observation, deadline: Instant, cancelled: AtomicBool }
impl Ticket {
    fn live(&self) -> Result<(), Error> {
        if !self.owner.alive.load(Ordering::Acquire) || self.cancelled.load(Ordering::Acquire) { return Err(crate::format_task::error("closed")); }
        if Instant::now() >= self.deadline { return Err(crate::format_task::error("job-timeout")); }
        if let Some(screen) = &self.source.screen { screen.live()?; }
        Ok(())
    }
}
pub struct Job { ticket: Arc<Ticket>, snapshot: Snapshot, slot: Permit, memory: Lease }
struct Reply { ticket: Arc<Ticket>, result: Result<ResultValue, Error>, _slot: Permit, _memory: Lease }
impl Job {
    pub fn run(self: Box<Self>) {
        let Job { ticket, snapshot, slot, memory } = *self;
        let result = (|| {
            ticket.live()?;
            let _permit = crate::format_task::native_slot(Some(ticket.source.pane.key())).ok_or_else(|| crate::format_task::error("busy"))?;
            let scope = budget::Scope::enter()?;
            let value = match snapshot {
                Snapshot::Native(value) => value.observe(ticket.deadline, || ticket.live())?,
                Snapshot::Search(value) => {
                    let Observation::Search(key) = &ticket.kind else { return Err(crate::format_task::error("invalid-observation")); };
                    let text = value.observe(key, || ticket.live())?;
                    ResultValue { text, hint: None, settle: false }
                }
            };
            // Native scratch retires here; the job keeps the captured/result
            // allocations paid until Main consumes or drops the actual reply.
            scope.finish_value(String::new())?;
            ticket.live()?;
            Ok(value)
        })();
        let send = ticket.owner.send.clone();
        let _ = send.try_send(Reply { ticket, result, _slot: slot, _memory: memory });
    }
}
fn invalidate(life: &Life, entry: &mut Entry) {
    let changed = !entry.text.is_empty();
    entry.text = String::new();
    if changed { life.dirty.store(true, Ordering::Release); }
}
fn copied(text: &str) -> String { crate::format_text::copy(text) }
fn read_inner(app: &AppState, wi: usize, p: &Pane, kind: Observation) -> String {
    if !budget::steps(1) { return String::new(); }
    let Some(life) = &app.render_native_owner.life else { return String::new(); };
    // Shell integration or cached dead/no-PID metadata needs no native job.
    if let Observation::Native(kind) = &kind {
        match crate::format_native::immediate(p, *kind) {
            Ok(Some(text)) => return text, Err(_) => return String::new(), _ => {}
        }
    }
    let Some(source) = Source::capture(app, wi, p, matches!(kind, Observation::Search(_))) else { return String::new(); };
    // Caller selected p from this same immutable window borrow. Cache hits
    // compare that exact pane stamp; do not walk the full tree for every format.
    let Ok(mut cache) = life.cache.try_lock() else { return String::new(); };
    if !budget::steps(cache.entries.len() + 1) { return String::new(); }
    let mut index = cache.entries.iter().position(|e| e.source.key() == source.key() && e.kind.same(&kind));
    if let Some(at) = index {
        if cache.entries[at].source.session != source.session || !cache.entries[at].source.matches(p) || !cache.entries[at].source.same_view(&source) {
            invalidate(life, &mut cache.entries[at]);
            if let Some(ticket) = cache.entries[at].pending.upgrade() { ticket.cancelled.store(true, Ordering::Release); return String::new(); }
            cache.entries.remove(at); index = None;
        }
    }
    let last = index.map(|at| copied(&cache.entries[at].text)).unwrap_or_default();
    if budget::failed() { return String::new(); }
    if index.is_some_and(|at| cache.entries[at].pending.strong_count() != 0 || cache.entries[at].at.elapsed() < TTL) { return last; }
    let Some(slot) = crate::format_task::background_slot() else { return last; };
    let Some(memory) = global().take(JOB) else { return last; };
    let snapshot = match &kind {
        Observation::Native(kind) => match crate::format_native::capture_pane(p, *kind) {
            Ok(crate::format_task_rpc::Value::Native(value)) => Snapshot::Native(*value),
            Ok(crate::format_task_rpc::Value::Text(Some(value))) => return value,
            _ => return last,
        },
        Observation::Search(_) => {
            let Some(screen) = &source.screen else { return last; };
            Snapshot::Search(crate::render_search::Snapshot::new(p, screen.view()))
        },
    };
    if index.is_none() && cache.entries.len() == ITEMS {
        if !budget::steps(ITEMS) { return last; }
        let old = cache.entries.iter().enumerate().filter(|(_,e)| e.pending.strong_count() == 0).min_by_key(|(_,e)| e.at).map(|(i,_)| i);
        if let Some(at) = old { invalidate(life, &mut cache.entries[at]); cache.entries.remove(at); } else { return last; }
    }
    let ticket = Arc::new(Ticket { owner: life.clone(), source: source.clone(), kind: kind.clone(), deadline: Instant::now() + Duration::from_secs(3), cancelled: AtomicBool::new(false) });
    let pending = Arc::downgrade(&ticket);
    if crate::format_task::native_background(Box::new(Job { ticket, snapshot, slot, memory })).is_err() { return last; }
    if let Some(at) = index { cache.entries[at].pending = pending; cache.entries[at].at = Instant::now(); }
    else { cache.entries.push(Entry { source, kind, text: String::new(), at: Instant::now(), pending }); }
    last
}
pub fn read(app: &AppState, wi: usize, p: &Pane, kind: Kind) -> String {
    let Ok(scope) = budget::Scope::enter() else { return String::new(); };
    let value = read_inner(app, wi, p, Observation::Native(kind));
    scope.finish_value(value).unwrap_or_default()
}
pub fn search(app: &AppState, wi: usize, p: &Pane, pattern: &str, regex: bool, insensitive: bool) -> String {
    if pattern.is_empty() { return String::new(); }
    let Ok(scope) = budget::Scope::enter() else { return String::new(); };
    let Some(key) = crate::render_search::Key::new(pattern, regex, insensitive) else { return String::new(); };
    let value = read_inner(app, wi, p, Observation::Search(key));
    scope.finish_value(value).unwrap_or_default()
}
fn apply(app: &AppState, reply: Reply) -> bool {
    let Some(life) = &app.render_native_owner.life else { return false; };
    if !Arc::ptr_eq(life, &reply.ticket.owner) || reply.ticket.live().is_err() { return false; }
    let Some((wi,pos)) = reply.ticket.source.locate(app, true) else { return false; };
    let Ok(mut cache) = life.cache.try_lock() else { return false; };
    let Some(at) = cache.entries.iter().position(|e| e.kind == reply.ticket.kind && e.pending.ptr_eq(&Arc::downgrade(&reply.ticket))) else { return false; };
    let Ok(value) = reply.result else { return false; };
    if value.text.len() > budget::STRING || value.text.capacity() > budget::STRING { return false; }
    let used: usize = cache.entries.iter().map(|e| e.text.capacity()).sum();
    if used - cache.entries[at].text.capacity() + value.text.capacity() > TEXT { return false; }
    if let Some(hint) = &value.hint {
        if crate::format_native::finish(app, wi, Some(pos), hint, value.settle).is_err() { return false; }
    }
    let entry = &mut cache.entries[at]; let changed = entry.text != value.text;
    entry.text = value.text; entry.at = Instant::now(); changed
}
pub fn drain(app: &AppState) -> (usize, bool) {
    let Some(receive) = &app.render_native_owner.receive else { return (0,false); };
    let Ok(receive) = receive.try_lock() else { return (0,false); };
    let mut count = 0;
    let mut dirty = app.render_native_owner.life.as_ref().is_some_and(|life| life.dirty.swap(false, Ordering::AcqRel));
    for _ in 0..2 {
        let Ok(reply) = receive.try_recv() else { break; };
        count += 1; dirty |= apply(app, reply);
    }
    (count,dirty)
}
pub fn poll(app: &AppState) {
    let Some(life) = &app.render_native_owner.life else { return; };
    let Ok(mut cache) = life.cache.try_lock() else { return; };
    // Bounded observation, not a 64-pane full topology scan on each tick.
    for _ in 0..2 {
        if cache.entries.is_empty() { return; }
        cache.cursor %= cache.entries.len(); let at = cache.cursor; cache.cursor += 1;
        if cache.entries[at].source.locate(app, false).is_none() {
            if let Some(ticket) = cache.entries[at].pending.upgrade() { ticket.cancelled.store(true, Ordering::Release); }
            invalidate(life, &mut cache.entries[at]);
        }
    }
}

#[cfg(test)]
impl Owner {
    pub(crate) fn test_stats(&self) -> (usize,usize,usize) {
        self.life.as_ref().map(|life| {
            let cache = life.cache.lock().unwrap();
            (cache.entries.len(), cache.entries.iter().map(|e| e.text.capacity()).sum(),
                cache.entries.iter().filter(|e| e.pending.strong_count() != 0).count())
        }).unwrap_or_default()
    }
}
