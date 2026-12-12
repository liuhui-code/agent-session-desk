// ASD original MIT. Borrow metadata; prepay formatter scratch before production.
use crate::{capture_text::CaptureText, snapshot_memory::Budget, types::{AppState, Node, Window, Action}, transport_memory::SharedText};
use serde::{Serialize, Serializer, ser::SerializeSeq};
use std::io;
const WORK: usize = 4 * 1024 * 1024;
const TABLES: usize = 256;
const BINDINGS: usize = 4096;
fn resource() -> io::Error { io::Error::from(io::ErrorKind::OutOfMemory) }
fn pay(work: &mut usize, n: usize) -> io::Result<()> {
    *work = work.checked_add(n).filter(|n| *n <= WORK).ok_or_else(resource)?; Ok(())
}
fn scratch() -> io::Result<Budget> {
    let mut budget = Budget::new(); budget.storage(65536).map_err(|_| resource())?; Ok(budget)
}
pub fn refused() -> CaptureText {
    let mut output = CaptureText::new(); output.reject_resource(); output
}
pub fn literal(value: &str) -> CaptureText {
    use std::fmt::Write;
    if value.len() > WORK { return refused(); }
    let mut output = CaptureText::new(); let _ = output.write_str(value); output
}
pub fn key(key: Option<&(crossterm::event::KeyCode, crossterm::event::KeyModifiers)>) -> CaptureText {
    let Some(_scratch) = crate::transport_memory::global().take(512) else { return refused(); };
    // All native key spellings are finite. Serialize the complete JSON string,
    // so literal quotes/backslashes/control/Unicode cannot break the envelope.
    let value = key.map(crate::config::format_key_binding).unwrap_or_default();
    crate::frame_json::encode(&value).unwrap_or_else(|_| refused())
}
fn pane_bytes(node: &Node, work: &mut usize) -> io::Result<()> {
    pay(work, 1)?;
    match node {
        Node::Leaf(p) => pay(work, p.title.len()),
        Node::Split { children, .. } => { for child in children { pane_bytes(child, work)?; } Ok(()) }
    }
}
#[derive(Serialize)]
struct Pane<'a> { id: usize, title: &'a str }
struct Panes<'a>(&'a Window);
impl Serialize for Panes<'_> {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        fn append<T: SerializeSeq>(node: &Node, seq: &mut T) -> Result<(), T::Error> {
            match node {
                Node::Leaf(p) => seq.serialize_element(&Pane { id: p.id, title: &p.title }),
                Node::Split { children, .. } => { for child in children { append(child, seq)?; } Ok(()) }
            }
        }
        let mut seq = serializer.serialize_seq(None)?; append(&self.0.root, &mut seq)?;
        for float in &self.0.floating {
            seq.serialize_element(&Pane { id: float.pane.id,
                title: if float.title.is_empty() { &float.pane.title } else { &float.title } })?;
        }
        seq.end()
    }
}
#[derive(Serialize)]
struct Win<'a> { id: usize, name: &'a str, active: bool, panes: Panes<'a>, idx: usize }
struct Tree<'a>(&'a AppState);
impl Serialize for Tree<'_> {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        let mut seq = serializer.serialize_seq(Some(self.0.windows.len()))?;
        for (i, w) in self.0.windows.iter().enumerate() {
            seq.serialize_element(&Win { id: w.id, name: &w.name, active: i == self.0.active_idx,
                panes: Panes(w), idx: self.0.win_display_index(i) })?;
        }
        seq.end()
    }
}
pub fn tree(app: &AppState) -> io::Result<CaptureText> {
    let _scratch = scratch()?;
    // Validate finite topology before recursive serde walking; no graph clone.
    if !crate::legacy_state::tree_safe(app) { return Err(resource()); }
    let mut work = 0;
    for w in &app.windows {
        pay(&mut work, w.name.len())?; pane_bytes(&w.root, &mut work)?;
        for f in &w.floating { pay(&mut work, 1 + if f.title.is_empty() { f.pane.title.len() } else { f.title.len() })?; }
    }
    crate::frame_json::encode(&Tree(app))
}
fn action_bytes(action: &Action) -> io::Result<usize> {
    match action {
        Action::Command(value) => Ok(value.len()),
        Action::SwitchTable(value) => value.len().checked_add(32).ok_or_else(resource),
        Action::CommandChain(values) => {
            if values.len() > BINDINGS { return Err(resource()); }
            let mut n = values.len().saturating_sub(1).checked_mul(4).ok_or_else(resource)?;
            for value in values { n = n.checked_add(value.len()).filter(|n| *n <= WORK).ok_or_else(resource)?; }
            Ok(n)
        }
        _ => Ok(64), // Every remaining fixed Action / focus formatter is finite.
    }
}
#[derive(Serialize)]
struct Binding<'a> { t: &'a str, k: &'a str, c: &'a str, r: bool }
struct Bindings<'a>(&'a AppState);
impl Serialize for Bindings<'_> {
    fn serialize<S: Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        let mut seq = serializer.serialize_seq(None)?;
        for (table, binds) in &self.0.key_tables { for bind in binds {
            // Own native command/key temporaries through serialization. The
            // original formatters retain syntax, delimiters and key semantics.
            let mut budget = Budget::new();
            let bytes = action_bytes(&bind.action).map_err(serde::ser::Error::custom)?;
            let bytes = bytes.checked_mul(2).and_then(|n| n.checked_add(512))
                .ok_or_else(|| serde::ser::Error::custom("metadata capacity"))?;
            budget.storage(bytes).map_err(|_| serde::ser::Error::custom("metadata capacity"))?;
            let command = crate::commands::format_action(&bind.action);
            let key = crate::config::format_key_binding(&bind.key);
            seq.serialize_element(&Binding { t: table, k: &key, c: &command, r: bind.repeat })?;
        } }
        seq.end()
    }
}
pub fn bindings(app: &AppState) -> CaptureText {
    fn build(app: &AppState) -> io::Result<CaptureText> {
        let _scratch = scratch()?;
        if app.key_tables.len() > TABLES { return Err(resource()); }
        let mut work = 0; let mut count: usize = 0;
        for (table, binds) in &app.key_tables {
            count = count.checked_add(binds.len()).filter(|n| *n <= BINDINGS).ok_or_else(resource)?;
            pay(&mut work, binds.len())?;
            for bind in binds { pay(&mut work, table.len())?; pay(&mut work, action_bytes(&bind.action)?)?; }
        }
        crate::frame_json::encode(&Bindings(app))
    }
    build(app).unwrap_or_else(|_| refused())
}
pub enum TreeReply { Value(SharedText), Resource, Timeout, Ended }
impl std::fmt::Display for TreeReply {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Value(value) => std::fmt::Display::fmt(value, f),
            Self::Resource => f.write_str("ERROR: terminal metadata resource limit"),
            Self::Timeout => f.write_str("ERROR: terminal metadata wait expired"),
            Self::Ended => f.write_str("ERROR: terminal metadata producer ended"),
        }
    }
}
pub fn reply(app: &AppState) -> TreeReply {
    match tree(app).and_then(CaptureText::into_shared) { Ok(value) => TreeReply::Value(value), Err(_) => TreeReply::Resource }
}
pub fn receive(receiver: &std::sync::mpsc::Receiver<TreeReply>) -> TreeReply {
    receive_with_timeout(receiver, std::time::Duration::from_secs(5))
}
pub(crate) fn receive_with_timeout(receiver: &std::sync::mpsc::Receiver<TreeReply>, timeout: std::time::Duration) -> TreeReply {
    match receiver.recv_timeout(timeout) {
        Ok(reply) => reply, Err(std::sync::mpsc::RecvTimeoutError::Timeout) => TreeReply::Timeout,
        Err(_) => TreeReply::Ended,
    }
}

pub struct Cache<'a> {
    pub windows: &'a CaptureText, pub tree: &'a CaptureText, pub bindings: &'a CaptureText,
    pub style: &'a CaptureText, pub prefix: &'a CaptureText, pub prefix2: &'a CaptureText,
}
impl Cache<'_> {
    pub fn invalid(&self) -> bool {
        // An empty literal style is valid; every JSON field must be initialized.
        [self.windows, self.tree, self.bindings, self.prefix, self.prefix2]
            .iter().any(|field| field.failed() || field.is_empty()) || self.style.failed()
    }
}
pub fn unchanged(mut input: crate::server::NcInputs, cache: Cache<'_>) -> bool {
    input.meta_dirty |= cache.invalid();
    crate::server::nc_allowed(input)
}
