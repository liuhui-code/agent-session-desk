// ASD MIT adaptation of fixed psmux current-command/path policy. No AppState
// or parser lock crosses to the worker; original native child observation is
// read-only and cannot signal, wait for exit, or inject terminal input.
use crate::format_task::{error, State};
use crate::format_task_rpc::Value;
use crate::types::{AppState, Pane};
use crate::wire_record::Error;
use std::sync::{Arc, atomic::{AtomicBool, Ordering}};
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Kind { Command, Path }
impl Kind {
    pub fn named(name: &str) -> Option<Self> {
        match name { "pane_current_command" => Some(Self::Command), "pane_current_path" => Some(Self::Path), _ => None }
    }
}
struct Hint { requested: String, stale: Option<String>, settled: Arc<AtomicBool> }
pub struct Snapshot {
    kind: Kind, pid: Option<u32>, observer: Option<Box<dyn portable_pty::ProcessObserver>>,
    announced: Option<String>, hint: Option<Hint>, hint_stamp: Option<Arc<AtomicBool>>,
}
pub struct ResultValue { pub text: String, pub hint: Option<Option<Arc<AtomicBool>>>, pub settle: bool }
fn copy(text: &str) -> Result<String, Error> {
    let value = crate::format_text::copy(text);
    if crate::format_budget::failed() { Err(error("resource-limit")) } else { Ok(value) }
}
fn pane(app: &AppState, window: usize, position: Option<usize>) -> Option<&Pane> {
    let window = app.windows.get(window)?;
    let position = position?;
    let tiled = crate::tree::count_panes(&window.root);
    if position < tiled { crate::tree::get_nth_pane(&window.root, position) }
    else { window.floating.get(position - tiled).map(|p| &p.pane) }
}
pub fn immediate(p: &Pane, kind: Kind) -> Result<Option<String>, Error> {
    if !matches!(kind, Kind::Command) { return Ok(None); }
    let parser = crate::format_lock::acquire(&p.term).map_err(|_| crate::format_budget::current_error().unwrap_or_else(|| error("busy")))?;
    if let Some(command) = parser.screen().shell_command() { return Ok(Some(copy(command)?)); }
    drop(parser);
    if p.child_pid.is_none() || p.dead {
        let value = if p.child_pid.is_some() || p.title.is_empty() { "shell" } else { &p.title };
        return Ok(Some(copy(value)?));
    }
    Ok(None)
}
pub fn capture(app: &AppState, window: usize, position: Option<usize>, kind: Kind) -> Result<Value, Error> {
    let Some(p) = pane(app, window, position) else { return Ok(Value::Text(Some(String::new()))); };
    capture_pane(p, kind)
}
pub fn capture_pane(p: &Pane, kind: Kind) -> Result<Value, Error> {
    if let Some(value) = immediate(p, kind)? { return Ok(Value::Text(Some(value))); }
    if !crate::format_budget::workspace(1024) { return Err(error("resource-limit")); }
    let parser = crate::format_lock::acquire(&p.term).map_err(|_| crate::format_budget::current_error().unwrap_or_else(|| error("busy")))?;
    let announced = match kind {
        Kind::Command => None,
        Kind::Path => parser.screen().path().map(copy).transpose()?,
    };
    drop(parser);
    let hint = if matches!(kind, Kind::Path) {
        p.cwd_hint.as_ref().filter(|h| h.pid == p.child_pid && !h.settled.load(Ordering::Relaxed))
            .map(|h| Ok::<_, Error>(Hint { requested: copy(&h.requested)?, stale: h.stale.as_deref().map(copy).transpose()?, settled: h.settled.clone() })).transpose()?
    } else { None };
    Ok(Value::Native(Box::new(Snapshot { kind, pid: p.child_pid.filter(|_| !p.dead),
        observer: if p.dead { None } else { p.child.observe_process() }, announced, hint,
        hint_stamp: p.cwd_hint.as_ref().map(|h| h.settled.clone()) })))
}
pub fn finish(app: &AppState, window: usize, position: Option<usize>, expected: &Option<Arc<AtomicBool>>, settle: bool) -> Result<(), Error> {
    let p = pane(app, window, position).ok_or_else(|| error("target-changed"))?;
    let current = p.cwd_hint.as_ref().map(|h| &h.settled);
    if !match (expected.as_ref(), current) { (None, None) => true, (Some(a), Some(b)) => Arc::ptr_eq(a, b), _ => false } {
        return Err(error("target-changed"));
    }
    if settle { expected.as_ref().ok_or_else(|| error("target-changed"))?.store(true, Ordering::Relaxed); }
    Ok(())
}
impl Snapshot {
    fn result(&self, text: String, settle: bool) -> ResultValue {
        ResultValue { text, settle, hint: matches!(self.kind, Kind::Path).then(|| self.hint_stamp.clone()) }
    }
    fn original(&self) -> Result<(), Error> {
        if let Some(pid) = self.pid {
            if let Some(observer) = &self.observer {
                if !observer.is_alive(pid).map_err(|_| error("native-observation"))? { return Err(error("target-changed")); }
            } else if cfg!(windows) { return Err(error("native-unsupported")); }
        }
        Ok(())
    }
    pub fn resolve(self, state: &State) -> Result<ResultValue, Error> {
        self.observe(state.deadline, || state.live())
    }
    pub fn observe(self, deadline: std::time::Instant, live: impl Fn() -> Result<(), Error>) -> Result<ResultValue, Error> {
        live()?;
        let _native = crate::format_process::Scope::enter(deadline)?;
        self.original()?;
        live()?;
        let result = match self.kind {
            Kind::Command => {
                let text = self.pid.and_then(crate::platform::process_info::get_deepest_foreground_process_name_fresh)
                    .or_else(|| live().ok().and_then(|_| self.pid.and_then(crate::platform::process_info::get_process_name)))
                    .unwrap_or_else(|| "shell".into());
                self.result(text, false)
            }
            Kind::Path => {
                let bridge = self.announced.is_some() && self.pid.is_some_and(crate::platform::process_info::tree_has_vt_bridge_cached);
                let native_live = || live().ok().and_then(|_| self.pid.and_then(crate::platform::process_info::get_foreground_cwd));
                let mut distro = None;
                let mut translate = |raw: &str| {
                    // An owned query never initializes/waits for the shared
                    // OnceLock used by the legacy render path.
                    if live().is_err() || !crate::format_process::check() { return None; }
                    let name = distro.get_or_insert_with(crate::wsl_path::read_default_distro);
                    crate::wsl_path::osc_cwd_to_windows(raw, name.as_deref())
                };
                self.path(bridge, native_live, &mut translate, || if live().is_ok() && crate::format_process::check() { std::env::current_dir().ok().map(|d| d.to_string_lossy().into_owned()).unwrap_or_default() } else { String::new() })
            }
        };
        live()?;
        if !crate::format_process::check() { return Err(error("resource-limit")); }
        self.original()?;
        live()?;
        if result.text.len() > crate::format_budget::STRING || !crate::format_budget::workspace(result.text.capacity() + 128) {
            return Err(error("resource-limit"));
        }
        Ok(result)
    }
    fn path(&self, bridge: bool, live: impl FnOnce() -> Option<String>, translate: &mut impl FnMut(&str) -> Option<String>, fallback: impl FnOnce() -> String) -> ResultValue {
        if bridge {
            if let Some(text) = self.announced.as_deref().and_then(&mut *translate) { return self.result(text, false); }
        }
        let live = live();
        let mut settle = false;
        if let Some(hint) = &self.hint {
            if !hint.settled.load(Ordering::Relaxed) {
                if live.as_deref().is_none_or(|cwd| hint.stale.as_deref().is_some_and(|old| crate::util::same_dir(old, cwd))) {
                    return self.result(hint.requested.clone(), false);
                }
                settle = true;
            }
        }
        let text = live.unwrap_or_else(|| self.announced.as_deref().map(|raw| translate(raw).unwrap_or_else(|| raw.to_string())).unwrap_or_else(fallback));
        self.result(text, settle)
    }
}

#[cfg(test)]
#[path = "format_native_tests.rs"] mod tests;
