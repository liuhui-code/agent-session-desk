// ASD original MIT. Keep existing geometry policy; defer only physical work.
use crate::native_resize_job::{Job, Ticket};
use crate::transport_memory::{global, Lease};
use crate::types::{AppState, Node, Pane};
use crate::wire_record::Error;
use portable_pty::PtySize;
use std::cell::RefCell;
use std::sync::Weak;
use std::time::Instant;
const MAX: usize = 256;
struct Entry { pane: usize, size: PtySize, ticket: Option<Ticket>, job: Option<Box<Job>> }
pub struct Plan { entries: [Option<Entry>; MAX], failed: bool, core: bool, _memory: Lease }
thread_local! { static COLLECT: RefCell<Option<Box<Plan>>> = const { RefCell::new(None) }; }
struct Reset;
impl Drop for Reset { fn drop(&mut self) { COLLECT.with(|s| { s.borrow_mut().take(); }); } }
fn bad(reason: &'static str) -> Error { Error::new("viewport", reason, 0, 0) }
pub fn active() -> bool { COLLECT.with(|s| s.borrow().is_some()) }
pub fn any_pending(app: &AppState) -> bool {
    fn visit(n: &Node) -> bool {
        match n { Node::Leaf(p) => p.writer.resize_ticket().is_some(),
            Node::Split { children, .. } => children.iter().any(visit) }
    }
    app.windows.iter().any(|w| visit(&w.root))
}
pub fn stage(p: &Pane, size: PtySize) -> bool {
    COLLECT.with(|s| {
        let mut slot = s.borrow_mut();
        let Some(plan) = slot.as_mut() else {
            if let Some(ticket) = p.writer.resize_ticket() { ticket.next(size); return true; }
            return false;
        };
        if plan.core {
            if let Some(ticket) = p.writer.resize_ticket() { ticket.next(size); return true; }
        }
        if let Some(entry) = plan.entries.iter_mut().flatten().find(|e| e.pane == p.id) {
            entry.size = size;
        } else if let Some(slot) = plan.entries.iter_mut().find(|e| e.is_none()) {
            *slot = Some(Entry { pane: p.id, size, ticket: None, job: None });
        } else { plan.failed = true; }
        true
    })
}
fn pane_mut(app: &mut AppState, id: usize) -> Option<&mut Pane> {
    fn find(n: &mut Node, id: usize) -> Option<&mut Pane> {
        match n { Node::Leaf(p) => (p.id == id).then_some(p),
            Node::Split { children, .. } => children.iter_mut().find_map(|n| find(n, id)) }
    }
    for w in &mut app.windows {
        if let Some(p) = find(&mut w.root, id) { return Some(p); }
    }
    None
}
impl Plan {
    pub fn begin(app: &mut AppState, requester: Weak<crate::transport_endpoint_rpc::Client>, until: Instant,
        work: impl FnOnce(&mut AppState)) -> Result<Box<Self>, Error> {
        Self::begin_with(app, Some(requester), until, false, work)
    }
    pub fn core(app: &mut AppState, work: impl FnOnce(&mut AppState)) -> Result<Box<Self>, Error> {
        Self::begin_with(app, None, Instant::now() + std::time::Duration::from_secs(3), true, work)
    }
    fn begin_with(app: &mut AppState, requester: Option<Weak<crate::transport_endpoint_rpc::Client>>, until: Instant,
        core: bool, work: impl FnOnce(&mut AppState)) -> Result<Box<Self>, Error> {
        if active() { return Err(bad("resize-order")); }
        if !core && any_pending(app) { return Err(bad("native-pending")); }
        let memory = global().take(std::mem::size_of::<Self>()).ok_or_else(|| bad("native-capacity"))?;
        COLLECT.with(|s| *s.borrow_mut() = Some(Box::new(Self {
            entries: [const { None }; MAX], failed: false, core, _memory: memory,
        })));
        let _reset = Reset;
        work(app);
        let mut plan = COLLECT.with(|s| s.borrow_mut().take()).unwrap();
        if plan.failed { return Err(bad("native-capacity")); }
        let queued = (|| {
        // Acquire every handle/slot before queueing any native operation.
        for e in plan.entries.iter_mut().flatten() {
            let p = pane_mut(app, e.pane).ok_or_else(|| bad("target-missing"))?;
            if p.writer.resize_ticket().is_some() { return Err(bad("native-pending")); }
            let job = Job::prepare(p, e.size, requester.clone(), until)?;
            e.ticket = Some(job.ticket()); e.job = Some(job);
        }
        for e in plan.entries.iter_mut().flatten() {
            let p = pane_mut(app, e.pane).ok_or_else(|| bad("native-uncertain"))?;
            p.writer.queue_resize(e.job.take().unwrap()).map_err(|_| bad("native-uncertain"))?;
        }
            Ok(())
        })();
        if let Err(error) = queued {
            for e in plan.entries.iter().flatten() {
                if let Some(p) = pane_mut(app, e.pane) { p.writer.fail_resize(); }
            }
            return Err(error);
        }
        Ok(plan)
    }
    pub fn ready(&self) -> Result<Option<u32>, Error> {
        let mut calls = 0;
        for e in self.entries.iter().flatten() {
            match e.ticket.as_ref().unwrap().applied() {
                None => return Ok(None), Some(Err(())) => return Err(bad("native-uncertain")),
                Some(Ok(())) => calls += 1,
            }
        }
        Ok(Some(calls))
    }
}
pub fn poll(app: &mut AppState) -> bool {
    let active = app.windows.get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path)).map(|p| p.id);
    let copy = app.mode.in_copy();
    let mut offset = None; let mut changed = false;
    for w in &mut app.windows {
        crate::tree::for_each_pane_mut(&mut w.root, &mut |p: &mut Pane| {
            let Some(ticket) = p.writer.resize_ticket() else { return };
            let Some(result) = ticket.native() else { return };
            let result = result.and_then(|facts| {
                if !ticket.matches(p) { return Err(()); }
                p.last_rows = facts.size.rows; p.last_cols = facts.size.cols;
                if let Some(after) = facts.offset {
                    if let Some(s) = &mut p.copy_state { s.scroll_offset = after; }
                    if active == Some(p.id) && copy { offset = Some(after); }
                }
                changed = true; Ok(())
            });
            ticket.finish(result); p.writer.retire_resize(result.is_err());
            // A close/reap policy may supersede desired geometry while the
            // original OS call is active. Retain only its latest descriptor;
            // never replace the original request or retry a failed OS call.
            if let Some(size) = ticket.take_next().filter(|s| result.is_ok()
                && (s.cols != p.last_cols || s.rows != p.last_rows)) {
                let next = Job::prepare(p, size, None, Instant::now() + std::time::Duration::from_secs(3))
                    .and_then(|job| p.writer.queue_resize(job).map_err(|_| bad("native-uncertain")));
                if next.is_err() { p.writer.retire_resize(true); }
            }
        });
    }
    if let Some(after) = offset { app.copy_scroll_offset = after; app.asd_copy_authority.changed(); }
    changed
}
