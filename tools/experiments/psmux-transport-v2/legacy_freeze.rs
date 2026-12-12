// ASD original MIT. Atomic, bounded freeze observation for an owned layout.
use crate::{snapshot_memory::Budget, types::{AppState, Node}};
use std::{io, sync::{Mutex, MutexGuard, TryLockError}};
const NODES: usize = 512;
const DEPTH: usize = 32;
struct Action<'a> { term: &'a Mutex<vt100::Parser>, freeze: bool, parked: Option<usize>, guard: usize }
fn resource() -> io::Error { io::Error::from(io::ErrorKind::OutOfMemory) }
fn add<'a>(out: &mut Vec<Action<'a>>, memory: &mut Budget, term: &'a Mutex<vt100::Parser>, freeze: bool, parked: Option<usize>) -> io::Result<()> {
    memory.push(out, Action { term, freeze, parked, guard: 0 }).map_err(|_| resource())
}
fn walk<'a>(node: &'a Node, target: Option<&[usize]>, out: &mut Vec<Action<'a>>, memory: &mut Budget, nodes: &mut usize, depth: usize) -> io::Result<()> {
    *nodes += 1;
    if *nodes > NODES || depth > DEPTH { return Err(resource()); }
    match node {
        Node::Split { children, .. } => {
            for (i, child) in children.iter().enumerate() {
                let target = target.and_then(|path| if path.first() == Some(&i) { Some(&path[1..]) } else { None });
                walk(child, target, out, memory, nodes, depth + 1)?;
            }
            Ok(())
        }
        Node::Leaf(pane) => {
            let freeze = target.is_some_and(|path| path.is_empty());
            let parked = if freeze || pane.live_term.is_none() { None }
                else { pane.copy_state.as_ref().map(|state| state.scroll_offset) };
            add(out, memory, &pane.term, freeze, parked)
        }
    }
}
pub fn sync(app: &mut AppState, in_copy: bool) -> io::Result<()> {
    if app.windows.len() > crate::format_task_topology::MAX { return Err(resource()); }
    let mut memory = Budget::new();
    memory.storage(4096).map_err(|_| resource())?;
    let mut actions = Vec::new(); let mut nodes = 0;
    for (wi, window) in app.windows.iter().enumerate() {
        let target = if in_copy && wi == app.active_idx && window.floating_focus.is_none() { Some(window.active_path.as_slice()) } else { None };
        walk(&window.root, target, &mut actions, &mut memory, &mut nodes, 0)?;
        for floating in &window.floating {
            nodes += 1;
            if nodes > NODES { return Err(resource()); }
            add(&mut actions, &mut memory, &floating.pane.term, false, None)?;
        }
    }
    // At most 512^2 pointer comparisons; no parser/output cloning. Reused
    // parsers are locked once, then original action order is preserved.
    let mut guards: Vec<(&Mutex<vt100::Parser>, MutexGuard<'_, vt100::Parser>)> = Vec::new();
    for action in &mut actions {
        if let Some(index) = guards.iter().position(|(term, _)| std::ptr::eq(*term, action.term)) {
            action.guard = index; continue;
        }
        let guard = action.term.try_lock().map_err(|error| io::Error::from(match error {
            TryLockError::WouldBlock => io::ErrorKind::WouldBlock,
            TryLockError::Poisoned(_) => io::ErrorKind::InvalidData,
        }))?;
        action.guard = guards.len();
        memory.push(&mut guards, (action.term, guard)).map_err(|_| resource())?;
    }
    // No mutation or published endpoint before all original parsers and all
    // temporary capacity have been admitted. No wait/retry or input action.
    let mut offset = None;
    for action in &actions {
        let parser = &mut guards[action.guard].1;
        if parser.screen().frozen() != action.freeze {
            parser.screen_mut().set_frozen(action.freeze);
            if !action.freeze && action.parked.is_none() { parser.screen_mut().set_scrollback(0); }
        }
        if let Some(parked) = action.parked {
            if parser.screen().scrollback() != parked { parser.screen_mut().set_scrollback(parked); }
        }
        if action.freeze { offset = Some(parser.screen().scrollback()); }
    }
    drop(guards); drop(actions); drop(memory);
    if let Some(offset) = offset {
        if app.copy_scroll_offset != offset { app.asd_copy_authority.changed(); }
        app.copy_scroll_offset = offset;
    }
    Ok(())
}
