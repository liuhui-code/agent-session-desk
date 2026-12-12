// ASD original MIT. Same pure legacy request, bounded delay and native identity.
use crate::{control_command::{Detached, Guard}, format_values::Keep,
    reply_flow::Failure, reply_payload::Sender, transport_memory::{global, Lease},
    types::{AppState, CtrlReq, Node, Pane, TempTarget}, format_task_topology::Stamp};
use std::{sync::{mpsc, Mutex}, time::{Duration, Instant}};
const CLIENTS: usize = crate::reply_flow::MAX_VIEWS + crate::reply_flow::MAX_QUERIES;
const PER_CLIENT: usize = crate::reply_flow::MAX_PENDING;
const MAX: usize = CLIENTS * PER_CLIENT;
const NODES: usize = 512;
const DELAY: Duration = Duration::from_millis(10);
pub struct Meta { session: usize, window: usize, pane: Stamp, registered: bool,
    started: Instant, until: Instant, flight: Option<Flight>, _memory: Lease }
pub struct Request { response: Sender, allow_nc: bool, client: u64, meta: Meta,
    values: Option<Keep>, control: Option<Detached> }
struct Entry { due: Instant, request: Box<Request> }
struct Group { client: Option<u64>, entries: [Option<Entry>; PER_CLIENT],
    head: usize, count: usize, inflight: bool }
impl Group {
    const fn new() -> Self { Self { client: None, entries: [const { None }; PER_CLIENT],
        head: 0, count: 0, inflight: false } }
    fn push(&mut self, entry: Entry, retry: bool) {
        if retry { self.head = (self.head + PER_CLIENT - 1) % PER_CLIENT; }
        let i = if retry { self.head } else { (self.head + self.count) % PER_CLIENT };
        self.entries[i] = Some(entry); self.count += 1;
    }
}
// The head remains in flight through the Main target/owner pipeline. Followers
// cannot overtake a busy retry, even when Main has already batched the channel.
struct Flight { group: usize, client: u64 }
impl Drop for Flight {
    fn drop(&mut self) {
        let mut r = QUEUED.lock().unwrap(); let g = &mut r.groups[self.group];
        if g.client == Some(self.client) {
            g.inflight = false; if g.count == 0 { g.client = None; }
        }
    }
}
struct Registry { groups: [Group; CLIENTS], cursor: usize, push_due: Option<Instant>,
    deferred: usize, high: usize, restored: usize, expired: usize, closed: usize, refused: usize, push_busy: usize }
static QUEUED: Mutex<Registry> = Mutex::new(Registry {
    groups: [const { Group::new() }; CLIENTS], cursor: 0, push_due: None,
    deferred: 0, high: 0, restored: 0, expired: 0, closed: 0, refused: 0, push_busy: 0,
});
pub fn storage_bytes() -> usize {
    3 * std::mem::size_of::<Registry>() + 3 * NODES * std::mem::size_of::<Option<(&Node, usize)>>()
}
fn find<'a>(app: &'a AppState, target: Option<(usize, usize)>) -> Result<Option<&'a Pane>, ()> {
    if app.windows.len() > 256 { return Err(()); }
    let mut found = None; let mut nodes = 0;
    for w in &app.windows {
        let mut stack = [None; NODES]; stack[0] = Some((&w.root, 0)); let mut pending = 1;
        while pending != 0 {
            pending -= 1; let (node, depth) = stack[pending].take().unwrap();
            nodes += 1; if nodes > NODES || depth > 32 { return Err(()); }
            match node {
                Node::Leaf(p) => if target.is_some_and(|(_, pane)| p.id == pane) {
                    if found.is_some() || Some(w.id) != target.map(|t| t.0) { return Err(()); } found = Some(p);
                },
                Node::Split { children, .. } => {
                    if pending + children.len() > NODES { return Err(()); }
                    for child in children.iter().rev() { stack[pending] = Some((child, depth + 1)); pending += 1; }
                }
            }
        }
        for floating in &w.floating {
            nodes += 1; if nodes > NODES { return Err(()); }
            if target.is_some_and(|(_, pane)| floating.pane.id == pane) {
                if found.is_some() || Some(w.id) != target.map(|t| t.0) { return Err(()); } found = Some(&floating.pane);
            }
        }
    }
    Ok(found)
}
pub fn tree_safe(app: &AppState) -> bool { find(app, None).is_ok() }
impl Meta {
    fn capture(app: &AppState, client: u64, started: Instant, control: Option<&Detached>) -> Result<Self, Failure> {
        let bytes = 2 * std::mem::size_of::<Request>() + 2 * std::mem::size_of::<CtrlReq>() + 1024;
        let memory = global().take(bytes).ok_or(Failure::QueueLimit)?;
        let w = app.windows.get(app.active_idx).ok_or(Failure::ProducerEnded)?;
        if w.active_path.len() > 32 { return Err(Failure::QueueLimit); }
        let p = w.floating_focus.and_then(|i| w.floating.get(i).map(|p| &p.pane))
            .or_else(|| crate::tree::active_pane(&w.root, &w.active_path)).ok_or(Failure::ProducerEnded)?;
        let p = find(app, Some((w.id, p.id))).map_err(|_| Failure::QueueLimit)?.ok_or(Failure::ProducerEnded)?;
        let mut until = started + Duration::from_secs(3);
        if let Some(control) = control { until = until.min(control.witness().deadline()); }
        Ok(Self { session: app.session_id, window: w.id, pane: Stamp::new(p),
            registered: app.client_registry.contains_key(&client), started, until, flight: None, _memory: memory })
    }
    fn valid(&self, app: &AppState, client: u64) -> bool {
        self.session == app.session_id && (!self.registered || app.client_registry.contains_key(&client))
            && find(app, Some((self.window, self.pane.id))).ok().flatten().is_some_and(|p| self.pane.matches(p))
    }
}
impl Request {
    fn failure(&self, now: Instant) -> Option<Failure> {
        if now >= self.meta.until || self.control.as_ref().is_some_and(|c| !c.witness().valid()) {
            Some(Failure::ReplyTimeout)
        } else { None }
    }
}
pub fn defer(app: &AppState, response: Sender, allow_nc: bool, client: u64, started: Instant,
    previous: Option<Meta>, values: Option<Keep>, control: Option<Guard>) {
    if response.closed() { count(|r| r.closed = r.closed.saturating_add(1)); return; }
    let control = control.map(Guard::detach);
    let retry = previous.is_some();
    let mut meta = match previous.map(Ok).unwrap_or_else(|| Meta::capture(app, client, started, control.as_ref())) {
        Ok(meta) => meta, Err(failure) => { count(|r| r.refused = r.refused.saturating_add(1)); let _ = response.fail(failure); return; }
    };
    let flight = meta.flight.take();
    let request = Box::new(Request { response, allow_nc, client, meta, values, control });
    let result = {
        let mut registry = QUEUED.lock().unwrap();
        let group = registry.groups.iter().position(|g| g.client == Some(client))
            .or_else(|| registry.groups.iter().position(|g| g.client.is_none()));
        if let Some(i) = group {
            let g = &mut registry.groups[i];
            if g.count + usize::from(g.inflight && !retry) < PER_CLIENT {
                g.client = Some(client);
                g.push(Entry { due: Instant::now() + DELAY, request }, retry);
                registry.deferred = registry.deferred.saturating_add(1);
                registry.high = registry.high.max(registry.groups.iter().map(|g| g.count).sum()); Ok(())
            } else { Err(request) }
        } else { Err(request) }
    };
    // Flight and owners may lock the registry or release source state: outside.
    drop(flight);
    if let Err(request) = result { count(|r| r.refused = r.refused.saturating_add(1)); let _ = request.response.fail(Failure::QueueLimit); }
}
// Runs before the ordinary unwrap/target pipeline. Original CONTROL guard and
// format-value keep move back to Main; no new source, generation or permit.
pub fn restore(request: CtrlReq, app: &AppState) -> Option<(CtrlReq, Option<Keep>, Option<Guard>, Option<Meta>)> {
    let CtrlReq::LegacyStateResume(work) = request else { return Some((request, None, None, None)); };
    if work.response.closed() { count(|r| r.closed = r.closed.saturating_add(1)); return None; }
    if let Some(failure) = work.failure(Instant::now()) { count(|r| r.expired = r.expired.saturating_add(1)); let _ = work.response.fail(failure); return None; }
    if !work.meta.valid(app, work.client) { let _ = work.response.fail(Failure::ProducerEnded); return None; }
    count(|r| r.restored = r.restored.saturating_add(1));
    let Request { response, allow_nc, client, meta, values, control } = *work;
    let target = TempTarget { win: Some(meta.window), win_is_id: true, win_name: None,
        pane: Some(meta.pane.id), pane_is_id: true };
    let request = CtrlReq::Targeted(target, Box::new(CtrlReq::DumpState(response, allow_nc, client, meta.started)));
    Some((request, values, control.map(Detached::enter), Some(meta)))
}
pub fn dispatch(tx: &mpsc::Sender<CtrlReq>) { dispatch_at(tx, Instant::now()); }
pub(crate) fn dispatch_at(tx: &mpsc::Sender<CtrlReq>, now: Instant) {
    // At most one capture per Main turn; round-robin among distinct clients.
    let entry = {
        let mut registry = QUEUED.lock().unwrap(); let mut ready = None;
        for n in 0..CLIENTS {
            let i = (registry.cursor + n) % CLIENTS;
            let g = &mut registry.groups[i];
            if !g.inflight && g.entries[g.head].as_ref().is_some_and(|e| e.due <= now) {
                let mut entry = g.entries[g.head].take().unwrap();
                g.head = (g.head + 1) % PER_CLIENT; g.count -= 1; g.inflight = true;
                entry.request.meta.flight = Some(Flight { group: i, client: entry.request.client });
                ready = Some(entry); registry.cursor = (i + 1) % CLIENTS; break;
            }
        }
        ready
    };
    if let Some(Entry { request, .. }) = entry {
        if request.response.closed() { count(|r| r.closed = r.closed.saturating_add(1)); return; }
        if let Some(failure) = request.failure(now) { count(|r| r.expired = r.expired.saturating_add(1)); let _ = request.response.fail(failure); }
        else { let _ = tx.send(CtrlReq::LegacyStateResume(request)); }
    }
}
pub fn waiting(client: u64) -> bool {
    QUEUED.lock().unwrap().groups.iter().any(|g| g.client == Some(client) && (g.count != 0 || g.inflight))
}
pub fn push_ready() -> bool {
    QUEUED.lock().unwrap().push_due.is_none_or(|due| Instant::now() >= due)
}
pub fn defer_push() { count(|r| { r.push_due = Some(Instant::now() + DELAY); r.push_busy = r.push_busy.saturating_add(1); }); }

#[cfg(test)]
pub(crate) fn clear_tests() {
    let (tx, _rx) = mpsc::channel();
    for _ in 0..MAX { dispatch_at(&tx, Instant::now() + Duration::from_secs(10)); }
    QUEUED.lock().unwrap().push_due = None;
}

fn count(change: impl FnOnce(&mut Registry)) { change(&mut QUEUED.lock().unwrap()); }
pub fn stats() -> String {
    let values = {
        let r = QUEUED.lock().unwrap();
        [r.groups.iter().map(|g| g.count).sum(), MAX, r.high, r.deferred, r.restored,
            r.expired, r.closed, r.refused, r.push_busy]
    };
    // No allocation, formatting, owner destruction or callback under registry lock.
    format!("legacy-capture-queued={} legacy-capture-limit={} legacy-capture-high={} legacy-capture-deferred={} legacy-capture-restored={} legacy-capture-expired={} legacy-capture-closed={} legacy-capture-refused={} legacy-push-busy={}",
        values[0], values[1], values[2], values[3], values[4], values[5], values[6], values[7], values[8])
}
