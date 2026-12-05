// ASD original MIT. An unused reservation never writes input or invents release.
use crate::delivery_ledger::{self, CompletionWake, Refusal, Tracker};
use crate::input_admission::{self, MainPermit, ReleasePermit};
use crate::native_mode::{self, Observation, Ticket};
use crate::native_mouse_budget;
use crate::native_payload::State;
use crate::transport_identity::Epoch;
use crate::transport_memory::{global, Lease};
use std::sync::{atomic::Ordering, Arc};

pub const PROTOCOL_BYTES: usize = 8192;
pub const FRAME_BYTES: usize = 4096;
#[derive(Clone, Copy, PartialEq, Eq)]
pub struct Scope {
    binding: [u8; 16],
    gesture: u64,
    button: u8,
}
impl Scope {
    pub fn binding(self) -> [u8; 16] {
        self.binding
    }
    pub fn gesture(self) -> u64 {
        self.gesture
    }
    pub fn button(self) -> u8 {
        self.button
    }
    pub fn new(binding: [u8; 16], gesture: u64, button: u8) -> Option<Self> {
        if binding == [0; 16] || gesture == 0 || button > 2 {
            return None;
        }
        Some(Self {
            binding,
            gesture,
            button,
        })
    }
}
// A single future frame and shared prepaid metadata owner. It can be moved out
// once, never cloned into another frame or silently replaced after uncertainty.
pub struct Protocol {
    pub buffer: Box<[u8; FRAME_BYTES]>,
    pub owner: Arc<Lease>,
}
pub struct Reservation {
    scope: Scope,
    writer: Arc<State>,
    tracker: Arc<Tracker>,
    epoch: Epoch,
    pid: u32,
    main: Option<ReleasePermit>,
    receipt: Option<delivery_ledger::Reservation>,
    payload: Option<native_mouse_budget::Reservation>,
    query: Option<Box<native_mode::Job>>,
    ticket: Ticket,
    protocol: Option<Protocol>,
    activated: bool,
    _memory: Lease,
}
pub struct Activated {
    pub start: delivery_ledger::Start,
    pub payload: native_mouse_budget::Reservation,
    pub mode: Observation,
}
impl Reservation {
    pub fn scope(&self) -> Scope {
        self.scope
    }
    pub fn validate_scope(&self, scope: Scope) -> Result<(), Refusal> {
        self.open(scope)
    }
    pub fn new(
        writer: &Arc<State>,
        tracker: &Arc<Tracker>,
        epoch: Epoch,
        scope: Scope,
        pid: u32,
        wake: Arc<dyn CompletionWake>,
        metadata: usize,
    ) -> Result<Box<Self>, Refusal> {
        if writer.load(Ordering::Acquire) {
            return Err(Refusal::Closed);
        }
        if pid == 0 {
            return Err(Refusal::Unavailable);
        }
        let main = input_admission::release().ok_or(Refusal::Resource)?;
        let memory = global()
            .take(std::mem::size_of::<Self>())
            .ok_or(Refusal::Resource)?;
        let receipt = tracker.reserve()?;
        receipt.notify(wake.clone());
        let payload =
            native_mouse_budget::Reservation::new(writer, metadata).ok_or(Refusal::Resource)?;
        let (ticket, query) = native_mode::request(writer, pid, wake)?;
        let protocol_owner = Arc::new(
            global()
                .take(
                    PROTOCOL_BYTES
                        + std::mem::size_of::<Lease>()
                        + 2 * std::mem::size_of::<usize>(),
                )
                .ok_or(Refusal::Resource)?,
        );
        let protocol = Protocol {
            buffer: Box::new([0; FRAME_BYTES]),
            owner: protocol_owner,
        };
        Ok(Box::new(Self {
            scope,
            writer: writer.clone(),
            tracker: tracker.clone(),
            epoch,
            pid,
            main: Some(main),
            receipt: Some(receipt),
            payload: Some(payload),
            query: Some(query),
            ticket,
            protocol: Some(protocol),
            activated: false,
            _memory: memory,
        }))
    }
    fn open(&self, scope: Scope) -> Result<(), Refusal> {
        if scope != self.scope {
            return Err(Refusal::WrongWriter);
        }
        if self.activated || self.writer.load(Ordering::Acquire) || self.prior_failure().is_some() {
            return Err(Refusal::Closed);
        }
        Ok(())
    }
    fn matches(
        &self,
        writer: &Arc<State>,
        epoch: Option<Epoch>,
        scope: Scope,
    ) -> Result<(), Refusal> {
        self.open(scope)?;
        if !Arc::ptr_eq(&self.writer, writer) || epoch != Some(self.epoch) {
            return Err(Refusal::WrongWriter);
        }
        Ok(())
    }
    pub fn take_main(&mut self, scope: Scope) -> Result<MainPermit, Refusal> {
        self.open(scope)?;
        self.main
            .take()
            .map(MainPermit::Release)
            .ok_or(Refusal::Unavailable)
    }
    pub fn take_protocol(&mut self, scope: Scope) -> Result<Protocol, Refusal> {
        self.open(scope)?;
        self.protocol.take().ok_or(Refusal::Unavailable)
    }
    pub fn query(
        &mut self,
        writer: &Arc<State>,
        epoch: Option<Epoch>,
        scope: Scope,
    ) -> Result<Box<native_mode::Job>, Refusal> {
        self.matches(writer, epoch, scope)?;
        self.query.take().ok_or(Refusal::Unavailable)
    }
    pub fn mode(&self) -> Option<Result<Observation, Refusal>> {
        self.ticket.poll()
    }
    pub fn prior_failure(&self) -> Option<delivery_ledger::Outcome> {
        self.tracker.prior_failure().or_else(|| {
            self.writer
                .native_failure()
                .map(|(stage, kind)| delivery_ledger::Outcome::Failed { stage, kind })
        })
    }
    pub fn activate(
        &mut self,
        writer: &Arc<State>,
        epoch: Option<Epoch>,
        scope: Scope,
    ) -> Result<Activated, Refusal> {
        self.matches(writer, epoch, scope)?;
        if self.main.is_some() {
            return Err(Refusal::Unavailable);
        }
        let mode = self.ticket.poll().ok_or(Refusal::Unavailable)??;
        if !mode.fresh_for(Some(self.pid)) {
            return Err(Refusal::Unavailable);
        }
        let start = self.receipt.take().ok_or(Refusal::Unavailable)?.start()?;
        let payload = self.payload.take().ok_or(Refusal::Unavailable)?;
        self.activated = true;
        Ok(Activated {
            start,
            payload,
            mode,
        })
    }
}
