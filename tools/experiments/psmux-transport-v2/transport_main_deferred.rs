// ASD original MIT. Original owners return to the SAME Main dispatcher, so
// focus, hooks and input-before-capture ordering keep their existing boundary.
use crate::transport_endpoint_rpc::Request;
use crate::types::CtrlReq;
use std::sync::{mpsc, Mutex};
use std::time::{Duration, Instant};
const MAX: usize = crate::reply_flow::MAX_VIEWS + 1;
enum Work { Capture(Box<Request>), Input(Box<crate::transport_input_rpc::Request>) }
impl Work {
    fn client(&self) -> u64 {
        match self { Self::Capture(r) => r.client.id, Self::Input(r) => r.client.id }
    }
    fn message(self) -> CtrlReq {
        match self { Self::Capture(r) => CtrlReq::TransportEndpoint(r), Self::Input(r) => CtrlReq::TransportInput(r) }
    }
}
struct Entry { due: Instant, work: Work }
type Slots = [Option<Entry>; MAX];
static QUEUED: Mutex<Slots> = Mutex::new([const { None }; MAX]);
pub fn storage_bytes() -> usize { std::mem::size_of::<Mutex<Slots>>() }
fn put(work: Work) -> Result<(), Work> {
    let mut slots = QUEUED.lock().unwrap();
    if let Some(slot) = slots.iter_mut().find(|v| v.is_none()) {
        *slot = Some(Entry { due: Instant::now() + Duration::from_millis(10), work });
        Ok(())
    } else { Err(work) }
}
pub fn capture(r: Box<Request>) -> Result<(), Box<Request>> {
    put(Work::Capture(r)).map_err(|w| match w { Work::Capture(r) => r, _ => unreachable!() })
}
pub fn input(r: Box<crate::transport_input_rpc::Request>) -> Result<(), Box<crate::transport_input_rpc::Request>> {
    put(Work::Input(r)).map_err(|w| match w { Work::Input(r) => r, _ => unreachable!() })
}
pub fn cancel(client: u64) {
    let retired: Slots = {
        let mut slots = QUEUED.lock().unwrap();
        std::array::from_fn(|i| {
            if slots[i].as_ref().is_some_and(|r| r.work.client() == client) { slots[i].take() }
            else { None }
        })
    };
    drop(retired); // Never run original owner destructors under queue mutex.
}
pub fn dispatch(tx: &mpsc::Sender<CtrlReq>) { dispatch_at(tx, Instant::now()); }
pub(crate) fn dispatch_at(tx: &mpsc::Sender<CtrlReq>, now: Instant) {
    let work: Slots = {
        let mut slots = QUEUED.lock().unwrap();
        std::array::from_fn(|i| {
            if slots[i].as_ref().is_some_and(|r| now >= r.due) { slots[i].take() }
            else { None }
        })
    };
    for entry in work.into_iter().flatten() { let _ = tx.send(entry.work.message()); }
}
