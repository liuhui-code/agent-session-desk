// ASD original MIT. A CONTROL parse batch owns its late Main requests.
use crate::control_queue::Sender;
use crate::reply_flow::Permit;
use crate::command_client::Client;
use crate::transport_memory::{global, Lease};
use crate::types::CtrlReq;
use std::cell::RefCell;
use std::sync::{mpsc, Arc, Mutex};
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::{Duration, Instant};

// Includes coalesced send's <=3x hex projection and simultaneously live token,
// normalized/clustered argument vectors (including their geometric capacities).
const PARSE_BYTES_PER_INPUT_BYTE: usize = 256;
thread_local! { static CURRENT: RefCell<Option<Arc<Owner>>> = const { RefCell::new(None) }; }
thread_local! { static MAIN: RefCell<Option<Origin>> = const { RefCell::new(None) }; }
#[derive(Clone)]
struct Origin { owner: Arc<Owner>, generation: u64 }
struct Owner {
    client: Client,
    expires: Instant,
    memory: Mutex<Lease>,
    generation: AtomicU64,
    format_failed: AtomicU64,
    observation: Option<Arc<crate::control_subscription::Ticket>>,
}
// No CURRENT/MAIN installation: only the original memory and bounded permit.
#[derive(Clone)]
pub struct Hold(Arc<Owner>);
impl Hold { pub fn command(&self) -> Option<Permit> { self.0.client.command() } }
impl Owner {
    fn valid(&self, now: Instant) -> bool {
        !self.client.failed() && now < self.expires
            && self.observation.as_ref().is_none_or(|ticket| !ticket.cancelled() && !self.client.closed())
    }
}
// Recurring read-only work derives from the actual admitted CONTROL sender.
// No proxy client, parse batch, extra worker or second Main queue is created.
pub fn observation(client: &Sender, ticket: Arc<crate::control_subscription::Ticket>) -> Option<(Guard, Hold)> {
    if client.closed() { return None; }
    let permit = client.command()?;
    let memory = global().take(16384)?;
    let descriptor = global().take(std::mem::size_of::<Detached>() + 128)?;
    let owner = Arc::new(Owner { client: Client::control(client), expires: Instant::now() + Duration::from_secs(3),
        memory: Mutex::new(memory), generation: AtomicU64::new(1), format_failed: AtomicU64::new(0), observation: Some(ticket) });
    let origin = Origin { owner: owner.clone(), generation: 1 };
    let previous = MAIN.with(|slot| slot.replace(Some(origin.clone())));
    Some((Guard { previous, data: Some(Detached { origin, _permit: permit, _memory: descriptor }) }, Hold(owner)))
}
pub fn observing() -> bool {
    MAIN.with(|slot| slot.borrow().as_ref().is_some_and(|o| o.owner.observation.is_some()))
}
pub struct Scope {
    owner: Arc<Owner>,
    previous: Option<Arc<Owner>>,
    _thread: std::marker::PhantomData<std::rc::Rc<()>>,
}
pub struct Request {
    request: CtrlReq,
    owner: Arc<Owner>,
    generation: u64,
    _permit: Permit,
    _memory: Lease,
}
impl Scope {
    fn reserve(bytes: usize) -> Option<Lease> {
        if bytes > crate::control_line::LIMIT { return None; }
        let size = bytes.checked_mul(PARSE_BYTES_PER_INPUT_BYTE)?
            .checked_add(std::mem::size_of::<Owner>() + 512)?;
        global().take(size)
    }
    fn install(client: Client, memory: Lease, deadline: Duration) -> Self {
        let owner = Arc::new(Owner { client, expires: Instant::now() + deadline,
            memory: Mutex::new(memory), generation: AtomicU64::new(1), format_failed: AtomicU64::new(0), observation: None });
        let previous = CURRENT.with(|slot| slot.replace(Some(owner.clone())));
        Self { owner, previous, _thread: std::marker::PhantomData }
    }
    pub fn enter(client: &Sender, bytes: usize) -> Option<Self> {
        let Some(memory) = Self::reserve(bytes) else { client.close(); return None; };
        Some(Self::install(Client::control(client), memory, Duration::from_secs(30)))
    }
    pub fn enter_legacy(bytes: usize) -> Option<Self> {
        let memory = Self::reserve(bytes)?;
        Some(Self::install(Client::legacy()?, memory, Duration::from_secs(2)))
    }
    pub fn hold(&self) -> Hold { Hold(self.owner.clone()) }
    pub fn expired(&self) -> bool { Instant::now() >= self.owner.expires }
    pub fn failed_format(&self) -> bool {
        self.owner.format_failed.load(Ordering::Acquire) == self.owner.generation.load(Ordering::Acquire)
    }
    pub fn cancel(&self) {
        self.owner.client.close();
        self.owner.format_failed.fetch_max(self.owner.generation.load(Ordering::Acquire), Ordering::AcqRel);
    }
    pub fn alias(&self, bytes: usize) -> bool {
        let ok = bytes <= crate::control_line::LIMIT
            && bytes
                .checked_mul(PARSE_BYTES_PER_INPUT_BYTE)
                .is_some_and(|n| self.owner.memory.lock().is_ok_and(|mut m| m.grow(n)));
        if !ok {
            self.owner.client.close();
        }
        ok
    }
    pub fn next_command(&self) -> bool {
        let ok = self.owner.generation.fetch_update(Ordering::AcqRel, Ordering::Acquire,
            |n| n.checked_add(1)).is_ok();
        if !ok { self.owner.client.close(); }
        ok
    }
}
impl Drop for Scope {
    fn drop(&mut self) {
        CURRENT.with(|slot| {
            slot.replace(self.previous.take());
        });
    }
}
// The original sender remains the only FIFO. No proxy thread or secondary queue.
pub fn send(tx: &mpsc::Sender<CtrlReq>, request: CtrlReq) -> Result<(), mpsc::SendError<CtrlReq>> {
    let owner = CURRENT.with(|slot| slot.borrow().clone());
    let Some(owner) = owner else {
        return tx.send(request);
    };
    let size = std::mem::size_of::<Request>() + 128;
    let permit = owner.client.command();
    let memory = global().take(size);
    match (permit, memory) {
        (Some(permit), Some(memory))
            if !owner.client.closed() && Instant::now() < owner.expires =>
        {
            let client = owner.client.clone();
            let result = tx.send(CtrlReq::ControlOwned(Box::new(Request {
                request,
                generation: owner.generation.load(Ordering::Acquire),
                owner,
                _permit: permit,
                _memory: memory,
            })));
            if result.is_err() {
                client.close();
            }
            result
        }
        _ => {
            owner.client.close();
            Err(mpsc::SendError(request))
        }
    }
}
pub fn unpack(request: CtrlReq) -> Option<(CtrlReq, Option<Guard>)> {
    unpack_at(request, Instant::now())
}
fn unpack_at(request: CtrlReq, now: Instant) -> Option<(CtrlReq, Option<Guard>)> {
    match request {
        CtrlReq::ControlOwned(request) => {
            let Request {
                request,
                owner,
                generation,
                _permit,
                _memory,
            } = *request;
            if !owner.valid(now) {
                if owner.observation.is_none() { owner.client.close(); }
                return None;
            }
            let previous = MAIN.with(|slot| slot.replace(Some(Origin { owner: owner.clone(), generation })));
            Some((
                request,
                Some(Guard {
                    previous,
                    data: Some(Detached {
                        origin: Origin { owner, generation }, _permit, _memory,
                    }),
                }),
            ))
        }
        other => Some((other, None)),
    }
}
pub struct Guard {
    previous: Option<Origin>,
    data: Option<Detached>,
}
// Move the original permit/lease, rather than creating a second Main owner.
pub struct Detached {
    origin: Origin,
    _permit: Permit,
    _memory: Lease,
}
#[derive(Clone)]
pub struct Witness(Origin);
pub struct Observation { previous: Option<Origin> }
impl Witness {
    // Liveness after an opaque side effect starts is separate from its start
    // deadline: a long-running child is not cancelled just because time passed.
    pub fn source_closed(&self) -> bool { self.0.owner.client.closed() || self.0.owner.client.failed() }
    pub fn deadline(&self) -> Instant { self.0.owner.expires }
    pub fn format_failed(&self) {
        self.0.owner.format_failed.fetch_max(self.0.generation, Ordering::AcqRel);
    }
    pub fn valid(&self) -> bool {
        self.0.owner.valid(Instant::now())
    }
    pub fn observe(&self) -> Observation {
        Observation { previous: MAIN.with(|slot| slot.replace(Some(self.0.clone()))) }
    }
}
impl Drop for Observation {
    fn drop(&mut self) { MAIN.with(|slot| { slot.replace(self.previous.take()); }); }
}
impl Detached {
    pub fn witness(&self) -> Witness { Witness(self.origin.clone()) }
    pub fn enter(self) -> Guard {
        let previous = MAIN.with(|slot| slot.replace(Some(self.origin.clone())));
        Guard { previous, data: Some(self) }
    }
}
impl Guard {
    pub fn detach(mut self) -> Detached { self.data.take().expect("original CONTROL owner") }
}
impl Drop for Guard {
    fn drop(&mut self) { MAIN.with(|slot| { slot.replace(self.previous.take()); }); }
}
pub fn source_owned() -> bool { CURRENT.with(|slot| slot.borrow().is_some()) }
pub fn legacy_owned() -> bool { MAIN.with(|slot| slot.borrow().as_ref().is_some_and(|o| o.owner.client.is_legacy())) }
// Borrow only an actually installed Main origin; never create a client.
pub fn current_witness() -> Option<Witness> { MAIN.with(|slot| slot.borrow().clone().map(Witness)) }
pub fn original_deadline() -> Option<Instant> {
    current_witness().map(|w| w.deadline()).or_else(|| CURRENT.with(|slot| slot.borrow().as_ref().map(|o| o.expires)))
}
pub fn main_owned() -> bool { MAIN.with(|slot| slot.borrow().is_some()) }
// Connection-side copies use the actual parse source, never an invented Main
// owner. It remains live through the command's complete CONTROL write.
pub fn retain_source_result(memory: Lease) -> Result<(), Lease> {
    let owner = CURRENT.with(|slot| slot.borrow().clone());
    let Some(owner) = owner else { return Err(memory); };
    if !owner.valid(Instant::now()) { return Err(memory); }
    let result = owner.memory.lock().unwrap().merge(memory);
    result
}
pub fn retain_result(memory: Lease) -> Result<(), Lease> {
    let owner = MAIN.with(|slot| slot.borrow().as_ref().map(|o| o.owner.clone()));
    let Some(owner) = owner else { return Err(memory) };
    if !owner.valid(Instant::now()) { return Err(memory); }
    let result = owner.memory.lock().unwrap().merge(memory);
    result
}
pub fn format_failed() {
    MAIN.with(|slot| {
        if let Some(origin) = slot.borrow().as_ref() {
            origin.owner.format_failed.fetch_max(origin.generation, Ordering::AcqRel);
        }
    });
}
pub fn current_format_failed() -> bool {
    CURRENT.with(|slot| slot.borrow().as_ref().is_some_and(|owner| {
        owner.format_failed.load(Ordering::Acquire) == owner.generation.load(Ordering::Acquire)
    }))
}
// Preserve Main's existing input-before-capture sort across the owner envelope.
pub fn peek(request: &CtrlReq) -> &CtrlReq {
    match request {
        CtrlReq::ControlOwned(request) => peek(&request.request),
        CtrlReq::FormatValues(request) => peek(&request.request),
        CtrlReq::Targeted(_, request) => peek(request),
        other => other,
    }
}

#[cfg(test)]
#[path = "control_command_tests.rs"]
mod tests;
