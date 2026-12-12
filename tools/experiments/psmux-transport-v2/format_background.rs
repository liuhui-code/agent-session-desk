// ASD original MIT. Internal render helpers share the four fixed format workers.
// No CONTROL impersonation, unbounded result backlog or per-refresh thread.
use crate::control_subscription::Context;
use crate::reply_flow::Permit;
use crate::transport_memory::{global, Lease};
use crate::types::{AppState, ShellEntry};
use crate::wire_record::Error;
use std::collections::HashMap;
use std::sync::{Arc, Weak, Mutex, mpsc, atomic::{AtomicBool, AtomicU64, Ordering}};
use std::time::{Duration, Instant};
const TEXT: usize = 128 * 1024;
const VALUE: usize = 65536;
const CACHE: usize = 512 * 1024;
const JOB: usize = 768 * 1024;
struct Life {
    alive: AtomicBool, pending: Mutex<[Weak<Ticket>; 2]>, failed: AtomicU64,
    // Includes bounded map/table, old/new keys/values and Main's read projection.
    _memory: Lease,
}
pub struct Owner(Option<Arc<Life>>);
impl Owner {
    pub fn new() -> Self {
        Self(global().take(CACHE).map(|memory| Arc::new(Life { alive: AtomicBool::new(true),
            pending: Mutex::new(std::array::from_fn(|_| Weak::new())), failed: AtomicU64::new(0), _memory: memory })))
    }
}
impl Drop for Owner { fn drop(&mut self) { if let Some(owner) = &self.0 { owner.alive.store(false, Ordering::Release); } } }
struct Source { session: usize, context: Option<Context> }
impl Source {
    fn capture(app: &AppState) -> Option<Self> {
        let context = Context::capture(app);
        if context.is_none() && !app.windows.is_empty() { return None; }
        Some(Self { session: app.session_id, context })
    }
    fn valid(&self, app: &AppState) -> bool {
        self.session == app.session_id && match &self.context {
            Some(context) => context.valid(app), None => app.windows.is_empty(),
        }
    }
}
struct Ticket { owner: Arc<Life>, command: String, source: Source, deadline: Instant, cancelled: AtomicBool }
impl Ticket {
    fn live(&self) -> Result<(), Error> {
        let reason = if !self.owner.alive.load(Ordering::Acquire) || self.cancelled.load(Ordering::Acquire) { "closed" }
            else if Instant::now() >= self.deadline { "job-timeout" } else { return Ok(()) };
        Err(Error::new("control-format", reason, 0, 0))
    }
}
pub struct Job { ticket: Arc<Ticket>, send: mpsc::SyncSender<Reply>, slot: Permit, memory: Lease }
pub struct Reply { ticket: Arc<Ticket>, value: Result<String, Error>, _slot: Permit, _memory: Lease }
#[cfg(test)]
impl Reply { pub(crate) fn failure_reason(&self) -> Option<&'static str> { self.value.as_ref().err().map(|e| e.reason) } }
impl Job {
    pub fn run(self: Box<Self>) {
        let value = crate::format_shell::bounded(&self.ticket.command, || self.ticket.live());
        let result = Reply { ticket: self.ticket, value, _slot: self.slot, _memory: self.memory };
        // The two outstanding background permits stay in these replies until
        // Main consumes them. A full/closed channel never waits on a worker.
        let _ = self.send.try_send(result);
    }
}
fn safe(cache: &HashMap<String, ShellEntry>) -> bool {
    cache.len() <= 64 && cache.capacity() <= 128 && cache.iter().all(|(k,v)| k.capacity() <= VALUE && v.value.capacity() <= VALUE)
        && cache.iter().map(|(k,v)| k.capacity() + v.value.capacity()).sum::<usize>() <= TEXT
}
fn fits(cache: &HashMap<String, ShellEntry>, key: &str, value: usize) -> bool {
    if !safe(cache) || key.len() > VALUE || value > VALUE { return false; }
    let used: usize = cache.iter().map(|(k,v)| k.capacity() + v.value.capacity()).sum();
    match cache.get_key_value(key) {
        Some((_, old)) => used - old.value.capacity() + value <= TEXT,
        None => cache.len() < 64 && used + key.len() + value <= TEXT,
    }
}
fn prune(cache: &mut HashMap<String, ShellEntry>, pending: &[Weak<Ticket>; 2], key: &str, ttl: Duration) {
    cache.retain(|name, entry| name == key || entry.at.elapsed() < ttl
        || pending.iter().filter_map(Weak::upgrade).any(|ticket| ticket.command == *name));
}
fn copy(value: &str) -> Option<String> {
    if value.len() > VALUE { return None; }
    let mut text = String::new(); text.try_reserve_exact(value.len()).ok()?; text.push_str(value);
    (text.capacity() <= VALUE).then_some(text)
}
// All production cache writes use the same lifetime lease and pre-copy check.
// One-shot CONTROL evaluation stays synchronous in its original worker; this
// only refreshes the best-effort shared command TTL cache.
pub fn remember(app: &AppState, key: &str, value: &str) -> bool {
    let Some(owner) = &app.format_cache_owner.0 else { return false; };
    let Ok(mut cache) = app.format_shell_cache.try_lock() else { return false; };
    if !safe(&cache) || key.len() > VALUE || value.len() > VALUE { return false; }
    let Ok(pending) = owner.pending.try_lock() else { return false; };
    prune(&mut cache, &pending, key, Duration::from_secs(app.status_interval.max(1)));
    if !fits(&cache, key, value.len()) { return false; }
    let Some(key_owned) = copy(key) else { return false; };
    let Some(value_owned) = copy(value) else { return false; };
    for ticket in pending.iter().filter_map(Weak::upgrade) {
        if ticket.command == key { ticket.cancelled.store(true, Ordering::Release); }
    }
    cache.insert(key_owned, ShellEntry { at: Instant::now(), value: value_owned, running: false });
    true
}
pub fn read(app: &AppState, command: &str) -> String {
    let Some(owner) = &app.format_cache_owner.0 else { return String::new(); };
    if command.len() > VALUE { return String::new(); }
    let Ok(mut cache) = app.format_shell_cache.try_lock() else { return String::new(); };
    if !safe(&cache) { return String::new(); }
    let ttl = Duration::from_secs(app.status_interval.max(1));
    let value = cache.get(command).map(|e| e.value.as_str()).unwrap_or("");
    if !crate::format_budget::allocation(value.len()) { return String::new(); }
    let Some(last) = copy(value) else { return String::new(); };
    if cache.get(command).is_some_and(|e| e.at.elapsed() < ttl && !e.running) { return last; }
    let Some(send) = app.format_job_tx.as_ref() else { return last; };
    let Ok(mut pending) = owner.pending.try_lock() else { return last; };
    prune(&mut cache, &pending, command, ttl);
    if pending.iter().filter_map(Weak::upgrade).any(|t| t.command == command) { return last; }
    let Some(at) = pending.iter().position(|p| p.strong_count() == 0) else { return last; };
    let Some(slot) = crate::format_task::background_slot() else { return last; };
    let Some(memory) = global().take(JOB) else { return last; };
    let Some(source) = Source::capture(app) else { return last; };
    if !fits(&cache, command, last.len()) { return last; }
    let Some(key) = copy(command) else { return last; };
    let Some(owned) = copy(command) else { return last; };
    let Some(old) = copy(&last) else { return last; };
    let base = cache.get(command).map_or_else(Instant::now, |e| e.at);
    let ticket = Arc::new(Ticket { owner: owner.clone(), command: owned, source, deadline: Instant::now() + Duration::from_secs(3), cancelled: AtomicBool::new(false) });
    pending[at] = Arc::downgrade(&ticket);
    let job = Box::new(Job { ticket, send: send.clone(), slot, memory });
    if crate::format_task::background(job).is_ok() {
        cache.insert(key, ShellEntry { at: base, value: old, running: true });
    }
    last
}
fn apply(app: &AppState, reply: Reply) -> bool {
    let Some(owner) = &app.format_cache_owner.0 else { return false; };
    if !Arc::ptr_eq(owner, &reply.ticket.owner) { return false; }
    let Ok(pending) = owner.pending.try_lock() else { return false; };
    let ticket = &reply.ticket;
    if !pending.iter().any(|p| p.ptr_eq(&Arc::downgrade(ticket))) { return false; }
    let Ok(mut cache) = app.format_shell_cache.try_lock() else { return false; };
    if !safe(&cache) { return false; }
    // A newer one-shot cache write cancels this exact generation. Never
    // reset that new entry's freshness, running bit or result on late return.
    if ticket.cancelled.load(Ordering::Acquire) { return false; }
    if !ticket.source.valid(app) || ticket.live().is_err() {
        if let Some(entry) = cache.get_mut(&ticket.command) { entry.running = false; }
        return false;
    }
    match reply.value {
        Ok(value) if fits(&cache, &ticket.command, value.capacity()) => {
            if let Some(entry) = cache.get_mut(&ticket.command) {
                let changed = entry.value != value;
                entry.value = value; entry.at = Instant::now(); entry.running = false;
                changed
            } else { false }
        }
        _ => {
            owner.failed.fetch_add(1, Ordering::Relaxed);
            if let Some(entry) = cache.get_mut(&ticket.command) { entry.at = Instant::now(); entry.running = false; }
            false // Keep the last observed value; never publish a partial result.
        }
    }
}
pub fn poll(app: &AppState) {
    let Some(owner) = &app.format_cache_owner.0 else { return; };
    let Ok(pending) = owner.pending.try_lock() else { return; };
    for ticket in pending.iter().filter_map(Weak::upgrade) {
        if !ticket.source.valid(app) { ticket.cancelled.store(true, Ordering::Release); }
    }
}
pub fn drain(app: &AppState) -> (usize, bool) {
    let Some(receive) = app.format_job_rx.as_ref() else { return (0, false); };
    let (mut count, mut dirty) = (0, false);
    for _ in 0..2 {
        let Ok(reply) = receive.try_recv() else { break; };
        count += 1; dirty |= apply(app, reply);
    }
    (count, dirty)
}
