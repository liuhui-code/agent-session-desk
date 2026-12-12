// ASD original MIT. Request-local legacy format owner, no input interception.
use crate::control_command::Scope;
use crate::types::{ClientSel, CtrlReq};
use std::cell::{Cell, RefCell};
use std::sync::mpsc;
use std::time::Duration;
fn name(client: &Option<ClientSel>) -> usize {
    match client { Some(ClientSel::Name(name)) => name.len(), _ => 0 }
}
fn bytes(request: &CtrlReq) -> Option<usize> {
    match request {
        CtrlReq::DisplayMessage(_, text, _, _, _, client) |
        CtrlReq::DisplayMessageById(_, text, _, _, _, client) => Some(text.len().saturating_add(name(client))),
        CtrlReq::SessionInfoFormat(_, text) | CtrlReq::ListWindowsFormat(_, text) |
        CtrlReq::ListPanesFormat(_, text) | CtrlReq::ListAllPanesFormat(_, text) |
        CtrlReq::ListBuffersFormat(_, text) => Some(text.len()),
        CtrlReq::ListClientsFormat(_, text, filter) => Some(text.len().saturating_add(filter.as_ref().map_or(0,String::len))),
        CtrlReq::ListPanes(_) => Some(crate::default_listing::PANES.len()),
        CtrlReq::ListAllPanes(_) => Some(crate::default_listing::ALL.len()),
        CtrlReq::ListClients(_) => Some(crate::format::default_list_clients_format().len()),
        _ => None, // Includes every key/paste, mutation and ExpandChecked.
    }
}
pub struct Owner { scope: RefCell<Option<Scope>>, refused: Cell<bool>, values: crate::format_values::Values }
impl Owner {
    pub fn new() -> Self { Self { scope: RefCell::new(None), refused: Cell::new(false), values: crate::format_values::Values::new() } }
    pub fn begin_checked(&self, bytes: usize) -> Result<Option<Scope>,crate::wire_record::Error> {
        if self.refused.get() || self.values.refused() { return Err(crate::format_expansion::error("resource-limit")); }
        if crate::control_command::source_owned() { return Ok(None); }
        Scope::enter_legacy(bytes).map(Some).ok_or_else(|| crate::format_expansion::error("resource-limit"))
    }
    pub fn finish_checked(&self, scope: &Scope, success: bool) -> Result<(),crate::wire_record::Error> {
        if !success { scope.cancel(); return Ok(()); }
        let result = self.values.retain(scope);
        if result.is_err() { scope.cancel(); } result
    }
    pub fn preserve(&self, request: CtrlReq) -> Result<CtrlReq,mpsc::SendError<CtrlReq>> {
        if self.values.refused() { return Err(mpsc::SendError(request)); }
        if crate::control_command::source_owned() { Ok(request) } else { self.values.wrap(request) }
    }
    pub fn values_refused(&self) -> bool { self.values.refused() }
    pub fn active(&self) -> bool { self.refused.get() || self.scope.borrow().is_some() }
    pub fn failed(&self) -> bool {
        self.refused.get() || self.scope.borrow().as_ref().is_some_and(Scope::failed_format)
    }
    pub fn admit(&self, request: &CtrlReq) -> bool {
        if self.refused.get() || self.values.refused() { return false; }
        let Some(bytes) = bytes(request) else { return true; };
        if crate::control_command::source_owned() { return true; }
        let Some(scope) = Scope::enter_legacy(bytes) else { self.refused.set(true); return false; };
        self.scope.replace(Some(scope)); true
    }
    pub fn receive(&self, receiver: mpsc::Receiver<String>) -> String {
        self.receive_for(receiver, Duration::from_secs(5))
    }
    fn receive_for(&self, receiver: mpsc::Receiver<String>, timeout: Duration) -> String {
        let scope = self.scope.borrow();
        if self.refused.get() { return "ERROR: terminal format resource limit".into(); }
        match receiver.recv_timeout(timeout) {
            Ok(value) => {
                // A producer's original generation proves failure. A value
                // merely looking like the sentinel remains ordinary data.
                if scope.as_ref().is_some_and(Scope::failed_format) {
                    if let Some(body) = value.strip_prefix("\u{0001}ERR\u{0001}") {
                        return format!("ERROR: {}", body);
                    }
                }
                value
            }
            Err(error) => {
                let timed = matches!(error, mpsc::RecvTimeoutError::Timeout)
                    || scope.as_ref().is_some_and(Scope::expired);
                if let Some(scope) = scope.as_ref() { scope.cancel(); }
                if timed { "ERROR: terminal format request timed out".into() }
                else { "ERROR: terminal format connection closed".into() }
            }
        }
    }
}
#[cfg(test)]
#[path = "legacy_format_tests.rs"]
mod tests;
