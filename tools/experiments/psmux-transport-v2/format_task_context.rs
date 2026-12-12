// ASD original MIT. The real evaluator's remote provider, no AppState borrow.
use crate::format_context::Context;
use crate::format_task::{State, native_slot};
use crate::format_task_rpc::{Query, Read, Value};
use crate::wire_record::Error;
use std::sync::{Arc, mpsc};
pub struct Remote { pub state: Arc<State>, pub main: mpsc::Sender<crate::types::CtrlReq> }
impl Remote {
    fn failure(&self, error: Error) { crate::format_budget::fail(error); }
    fn copy(&self, value: &str) -> Option<String> {
        crate::format_budget::allocation(value.len()).then(|| value.to_string())
    }
    pub fn read(&self, window: usize, read: Read) -> Option<Value> {
        if crate::format_budget::failed() { return None; }
        let result = (|| {
            self.state.live()?;
            let frame = crate::format::eval_frame::capture();
            if crate::format_budget::failed() { return Err(crate::format_task::error("resource-limit")); }
            let (reply, receive) = mpsc::sync_channel(1);
            self.main.send(crate::types::CtrlReq::FormatQuery(Box::new(Query {
                state: self.state.clone(), frame, window, read, reply,
            }))).map_err(|_| crate::format_task::error("closed"))?;
            let left = self.state.deadline.saturating_duration_since(std::time::Instant::now());
            let reply = receive.recv_timeout(left).map_err(|_| crate::format_task::error("job-timeout"))??;
            self.state.live()?;
            Ok(reply.value)
        })();
        match result { Ok(value) => Some(value), Err(error) => { self.failure(error); None } }
    }
    fn text(&self, window: usize, read: Read) -> Option<String> {
        match self.read(window, read) {
            Some(Value::Text(value)) => value.and_then(|value| {
                // Transfer retained capacity from one-at-a-time scratch to the
                // evaluator before the next query can reuse that scratch.
                crate::format_budget::workspace(value.capacity() + 128).then_some(value)
            }),
            Some(Value::Native(snapshot)) => self.native_text(window, *snapshot),
            None => None,
            _ => { self.failure(crate::format_task::error("invalid-observation")); None }
        }
    }
    fn native_text(&self, window: usize, snapshot: crate::format_native::Snapshot) -> Option<String> {
        let key = self.state.topology.windows.get(window).and_then(|w|
            crate::format::eval_frame::capture().pane.or(w.active).and_then(|p| w.panes.get(p))).map(|p| p.key());
        let Some(_permit) = native_slot(key) else { self.failure(crate::format_task::error("busy")); return None; };
        match snapshot.resolve(&self.state) {
            Ok(value) => {
                // Main rechecks the original scope and the exact hint object
                // before an observation may latch it or publish a result.
                match self.read(window, Read::NativeFinish { hint: value.hint, settle: value.settle }) {
                    Some(Value::Unit) => Some(value.text),
                    None => None,
                    _ => { self.failure(crate::format_task::error("invalid-observation")); None }
                }
            }
            Err(error) => { self.failure(error); None }
        }
    }
}
impl Context for Remote {
    fn active_idx(&self) -> usize { self.state.topology.active }
    fn real_active_idx(&self) -> usize { self.state.topology.real }
    fn window_count(&self) -> usize { self.state.topology.windows.len() }
    fn pane_count(&self, window: usize) -> usize { self.state.topology.windows.get(window).map_or(0, |w| w.panes.len()) }
    fn find_pane(&self, pane: usize) -> Option<(usize, usize)> { self.state.topology.find(pane) }
    fn clients(&self) -> Vec<u64> {
        if !crate::format_budget::workspace(self.state.topology.clients.len() * 32) { return Vec::new(); }
        self.state.topology.clients.clone()
    }
    fn variable(&self, name: &str, window: usize, client: bool) -> Option<String> {
        self.text(window, Read::Variable(self.copy(name)?, client))
    }
    fn option(&self, name: &str) -> Option<String> { self.text(self.active_idx(), Read::Option(self.copy(name)?)) }
    fn shorthand(&self, code: u8, window: usize) -> String {
        self.text(window, Read::Shorthand(code)).unwrap_or_default()
    }
    fn shell(&self, command: &str, window: usize) -> String {
        let key = self.state.topology.windows.get(window).and_then(|w|
            crate::format::eval_frame::capture().pane.or(w.active).and_then(|p| w.panes.get(p))).map(|p| p.key());
        let Some(_permit) = native_slot(key) else { self.failure(crate::format_task::error("busy")); return String::new(); };
        match crate::format_shell::run(command, &self.state) {
            Ok(value) => {
                // These copies use the job's prepaid single-query scratch.
                if command.len() <= 65536 && value.len() <= 65536 {
                    self.read(window, Read::Cache(command.to_string(), value.clone()));
                }
                value
            }
            Err(error) => { self.failure(error); String::new() }
        }
    }
    fn search(&self, pattern: &str, regex: bool, insensitive: bool, window: usize) -> String {
        let key = self.state.topology.windows.get(window).and_then(|w| w.tiled_active.and_then(|p| w.panes.get(p))).map(|p| p.key());
        let Some(_permit) = native_slot(key) else { self.failure(crate::format_task::error("busy")); return String::new(); };
        match self.read(window, Read::Search) {
            Some(Value::Search(parser, rows, cols)) => crate::format_task_search::search(&parser, rows, cols, pattern, regex, insensitive, &self.state),
            Some(Value::Unit) | None => String::new(),
            _ => { self.failure(crate::format_task::error("invalid-observation")); String::new() }
        }
    }
}
