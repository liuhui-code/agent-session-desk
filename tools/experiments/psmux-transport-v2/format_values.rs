// ASD original MIT. Completed expansion values retain memory, not execution deadlines.
use crate::control_command::{Hold, Scope};
use crate::reply_flow::Permit;
use crate::transport_memory::{global, Lease};
use crate::types::CtrlReq;
use crate::wire_record::Error;
use std::cell::{RefCell,Cell};
use std::sync::mpsc::SendError;
const SOURCES: usize = 8; // Same independent legacy-source admission bound.
pub struct Values(RefCell<[Option<Hold>; SOURCES]>,Cell<bool>);
impl Values {
    pub fn new() -> Self { Self(RefCell::new(std::array::from_fn(|_| None)),Cell::new(false)) }
    pub fn retain(&self, scope: &Scope) -> Result<(), Error> {
        let mut sources = self.0.borrow_mut();
        let slot = sources.iter_mut().find(|slot| slot.is_none())
            .ok_or_else(|| crate::format_expansion::error("resource-limit"))?;
        *slot = Some(scope.hold()); Ok(())
    }
    pub fn refused(&self) -> bool { self.1.get() }
    pub fn wrap(&self, request: CtrlReq) -> Result<CtrlReq, SendError<CtrlReq>> {
        if self.refused() { return Err(SendError(request)); }
        let result=self.try_wrap(request);
        if result.is_err() { self.1.set(true); } result
    }
    fn try_wrap(&self, request: CtrlReq) -> Result<CtrlReq, SendError<CtrlReq>> {
        let sources = self.0.borrow();
        if sources.iter().all(Option::is_none) { return Ok(request); }
        // Pay stack/box move overlap and the Main keep before producing them.
        // The source's parse/result lease is separate and never borrowed as
        // unexplained descriptor headroom; queued values cannot refund it.
        let Some(memory) = global().take(2 * std::mem::size_of::<Request>() + 2 * std::mem::size_of::<Keep>() + 256) else { return Err(SendError(request)); };
        let mut keep = Keep { sources: std::array::from_fn(|_| None),
            permits: std::array::from_fn(|_| None), _memory: memory };
        for (index, source) in sources.iter().enumerate() {
            if let Some(source) = source {
                let Some(permit) = source.command() else { return Err(SendError(request)); };
                keep.sources[index] = Some(source.clone()); keep.permits[index] = Some(permit);
            }
        }
        Ok(CtrlReq::FormatValues(Box::new(Request { request, keep })))
    }
}
pub struct Request { pub request: CtrlReq, keep: Keep }
pub struct Keep { sources: [Option<Hold>; SOURCES], permits: [Option<Permit>; SOURCES], _memory: Lease }
pub fn unpack(request: CtrlReq) -> (CtrlReq, Option<Keep>) {
    match request {
        CtrlReq::FormatValues(request) => { let Request { request, keep } = *request; (request, Some(keep)) }
        other => (other, None),
    }
}
#[cfg(test)]
#[path = "format_values_tests.rs"]
mod tests;
