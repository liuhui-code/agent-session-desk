// ASD original MIT. Bounded membership/identity, never terminal/history copies.
use crate::types::{AppState, Node, Pane, Window as NativeWindow};
use crate::transport_identity::Epoch;
use crate::wire_record::Error;
use std::sync::{Arc, Weak, atomic::AtomicU64};
pub const MAX: usize = 256;
const NODES: usize = 512;
fn error() -> Error { Error::new("control-format", "target-changed", 0, 0) }
fn limited() -> Error { Error::new("control-format", "resource-limit", 0, 0) }
#[derive(Clone)]
pub struct Stamp { pub id: usize, version: Weak<AtomicU64>, epoch: Option<Epoch>, dead: bool, pid: Option<u32> }
impl Stamp {
    pub(crate) fn new(p: &Pane) -> Self {
        Self { id: p.id, version: Arc::downgrade(&p.data_version), epoch: p.writer.transport_epoch(), dead: p.dead, pid: p.child_pid }
    }
    pub(crate) fn matches(&self, p: &Pane) -> bool {
        self.id == p.id && self.version.as_ptr() == Arc::as_ptr(&p.data_version)
            && self.dead == p.dead && self.pid == p.child_pid && self.epoch.is_none_or(|epoch| p.writer.transport_epoch() == Some(epoch))
    }
    pub fn key(&self) -> (usize, usize) { (self.id, self.version.as_ptr() as usize) }
}
pub struct Window { pub id: usize, pub panes: Vec<Stamp>, pub active: Option<usize>, pub tiled_active: Option<usize> }
pub struct Topology {
    session: usize, sessionless: bool,
    pub active: usize, pub real: usize, pub windows: Vec<Window>,
    pub clients: Vec<u64>, pub buffers: usize, pub named: Vec<String>,
}
// This bounded traversal avoids recursive walks of untrusted/deep layouts.
fn panes(w: &NativeWindow, mut visit: impl FnMut(usize, &Pane)) -> Result<(), Error> {
    let mut stack = [None; NODES]; stack[0] = Some(&w.root);
    let (mut pending, mut nodes, mut position) = (1, 0, 0);
    while pending != 0 {
        pending -= 1; let node = stack[pending].take().unwrap();
        nodes += 1; if nodes > NODES { return Err(limited()); }
        match node {
            Node::Leaf(p) => { visit(position, p); position += 1; }
            Node::Split { children, .. } => {
                if pending + children.len() > NODES { return Err(limited()); }
                for child in children.iter().rev() { stack[pending] = Some(child); pending += 1; }
            }
        }
        if position > MAX { return Err(limited()); }
    }
    if position + w.floating.len() > MAX { return Err(limited()); }
    for fp in &w.floating { visit(position, &fp.pane); position += 1; }
    Ok(())
}
pub fn locate(w: &NativeWindow, id: usize) -> Result<usize, Error> {
    let mut position = None;
    panes(w, |at, p| { if p.id == id { position = Some(at); } })?;
    position.ok_or_else(error)
}
impl Topology {
    pub fn capture(app: &AppState, clients: bool, buffers: bool) -> Result<Self, Error> {
        if app.windows.len() > MAX || (clients && app.client_registry.len() > MAX)
            || (buffers && (app.paste_buffers.len() > MAX || app.named_buffers.len() > MAX)) { return Err(limited()); }
        let bytes = if buffers { app.named_buffers.keys().try_fold(0usize, |n, key| n.checked_add(key.len())) } else { Some(0) };
        if bytes.is_none_or(|n| n > 65536) { return Err(limited()); }
        let mut windows = Vec::with_capacity(app.windows.len());
        let mut total = 0;
        let mut seen = [None; MAX];
        let mut seen_count = 0;
        for w in &app.windows {
            if windows.iter().any(|old: &Window| old.id == w.id) { return Err(error()); }
            let mut stamps = Vec::new();
            let mut duplicate = false;
            panes(w, |_, p| {
                if duplicate { return; }
                if seen_count == MAX || seen[..seen_count].contains(&Some(p.id)) { duplicate = true; return; }
                seen[seen_count] = Some(p.id); seen_count += 1;
                stamps.push(Stamp::new(p));
            })?;
            if duplicate { return Err(error()); }
            total += stamps.len(); if total > MAX { return Err(limited()); }
            let tiled_id = crate::tree::get_active_pane_id(&w.root, &w.active_path);
            let tiled_active = tiled_id.and_then(|id| stamps.iter().position(|p| p.id == id));
            let active = w.floating_focus.and_then(|at| w.floating.get(at).map(|p| p.id))
                .or_else(|| crate::tree::get_active_pane_id(&w.root, &w.active_path));
            let active = active.and_then(|id| stamps.iter().position(|p| p.id == id));
            windows.push(Window { id: w.id, panes: stamps, active, tiled_active });
        }
        let mut clients: Vec<_> = if clients { app.client_registry.keys().copied().collect() } else { Vec::new() }; clients.sort_unstable();
        let mut named: Vec<_> = if buffers { app.named_buffers.keys().cloned().collect() } else { Vec::new() }; named.sort();
        Ok(Self { session: app.session_id, sessionless: crate::format::sessionless(),
            active: app.active_idx, real: app.temp_focus_saved_active.unwrap_or(app.active_idx),
            windows, clients, buffers: if buffers { app.paste_buffers.len() } else { 0 }, named })
    }
    pub fn valid(&self, app: &AppState) -> Result<(), Error> {
        if self.session != app.session_id || self.sessionless != crate::format::sessionless()
            || app.windows.len() > MAX { return Err(error()); }
        for old in &self.windows {
            let w = app.windows.iter().find(|w| w.id == old.id).ok_or_else(error)?;
            let mut matched = [false; MAX];
            panes(w, |_, p| {
                if let Some(at) = old.panes.iter().position(|old| old.matches(p)) { matched[at] = true; }
            })?;
            if matched[..old.panes.len()].iter().any(|ok| !ok) { return Err(error()); }
        }
        Ok(())
    }
    pub fn resolve(&self, app: &AppState, window: usize, pane: Option<usize>) -> Result<(usize, Option<usize>), Error> {
        let Some(old) = self.windows.get(window) else {
            return if self.windows.is_empty() && app.windows.is_empty() { Ok((window, None)) } else { Err(error()) };
        };
        let wi = app.windows.iter().position(|w| w.id == old.id).ok_or_else(error)?;
        let old_position = pane.or(old.active).ok_or_else(error)?;
        let stamp = old.panes.get(old_position).ok_or_else(error)?;
        Ok((wi, Some(locate(&app.windows[wi], stamp.id)?)))
    }
    pub fn find(&self, pane: usize) -> Option<(usize, usize)> {
        self.windows.iter().enumerate().find_map(|(wi, w)| w.panes.iter().position(|p| p.id == pane).map(|pos| (wi, pos)))
    }
    pub fn key(&self) -> Option<(usize, usize)> {
        self.windows.get(self.active).and_then(|w| w.active.and_then(|p| w.panes.get(p))).map(Stamp::key)
    }
}
