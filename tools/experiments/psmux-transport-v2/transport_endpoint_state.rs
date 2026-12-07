// ASD original MIT. Fixed slots and one completion wake, never per-event tasks.
use crate::transport_endpoint_rpc::{Cell, Info};
use crate::transport_memory::{global, Lease};
use crate::wire_record::Error;
use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

pub fn error(reason: &'static str) -> Error {
    Error::new("endpoint", reason, 0, 0)
}
pub struct Notify {
    generation: Mutex<u64>,
    changed: Condvar,
    _memory: Lease,
}
impl Notify {
    pub(crate) fn new() -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            generation: Mutex::new(0),
            changed: Condvar::new(),
            _memory: memory,
        }))
    }
    pub fn pulse(&self) {
        let mut n = self.generation.lock().unwrap();
        *n = n.wrapping_add(1);
        self.changed.notify_all();
    }
    pub fn generation(&self) -> u64 {
        *self.generation.lock().unwrap()
    }
    pub fn wait(&self, prior: u64, duration: Duration) {
        let n = self.generation.lock().unwrap();
        let _ = self
            .changed
            .wait_timeout_while(n, duration, |n| *n == prior)
            .unwrap();
    }
}
impl crate::delivery_ledger::CompletionWake for Notify {
    fn wake(&self) {
        self.pulse();
    }
}
pub struct WakeOnDrop(pub Option<Arc<Notify>>);
impl Drop for WakeOnDrop {
    fn drop(&mut self) {
        if let Some(w) = &self.0 {
            w.pulse();
        }
    }
}
#[derive(Clone, Copy)]
pub enum Phase {
    Publishing,
    AwaitAck(Instant),
    Idle,
    Capturing,
    Mutating,
    NeedsView,
}
pub struct Pending {
    pub resync: bool,
    pub update: bool,
    pub dispatch: Option<Box<crate::transport_endpoint_rpc::Request>>,
    pub receiver: crate::reply_payload::Receiver,
    pub info: Arc<Cell>,
    pub request: u64,
    pub until: Instant,
    pub ready: Option<(crate::reply_payload::Reply, Info)>,
}
impl Pending {
    // Both writer and supervisor call this under State's short mutex. Only a
    // complete result actually transferred to this owner retires capture time;
    // publishing Cell metadata alone is not a completed handoff.
    pub fn poll(&mut self) -> Result<(), Error> {
        if self.ready.is_none() {
            match self.receiver.try_recv() {
                Ok(view) => {
                    let info = self.info.get()?;
                    if view.failed() || !view.starts_with('{') {
                        return Err(error("resource-limit"));
                    }
                    self.ready = Some((view, info));
                }
                Err(std::sync::mpsc::TryRecvError::Disconnected) => {
                    return Err(error("producer-ended"));
                }
                Err(std::sync::mpsc::TryRecvError::Empty) => {}
            }
        }
        Ok(())
    }
}
pub struct State {
    pub ack_epoch: u64,
    pub ack_seq: u64,
    pub resyncs: u8,
    pub last_update: bool,
    pub closed: bool,
    pub failure: Option<Error>,
    pub phase: Phase,
    pub info: Info,
    pub last_request: u64,
    pub gestures: crate::transport_mouse_gestures::Gestures,
    pub copy_gesture: crate::transport_copy_gesture::Gestures,
    pub inputs: crate::transport_input_runtime::Inputs,
    pub pending: Option<Pending>,
    pub view_until: Option<Instant>,
    pub subscription: Option<crate::event_rpc::Pending>,
    pub events: crate::event_slots::Slots,
    pub events_started: bool,
    pub events_enabled: bool,
    pub events_confirmed: bool,
    pub event_until: Option<Instant>,
    controls: [Option<(u64, u64)>; 64],
    head: usize,
    count: usize,
}
impl State {
    fn finish(&mut self, failure: Option<Error>) {
        if !self.closed {
            self.failure = failure;
            self.closed = true;
            self.gestures.close();
            self.copy_gesture.cancel();
        }
    }
    pub fn pong(&mut self, id: u64, nonce: u64) -> Result<(), Error> {
        if self.count == self.controls.len() {
            return Err(error("control-capacity"));
        }
        self.controls[(self.head + self.count) % self.controls.len()] = Some((id, nonce));
        self.count += 1;
        Ok(())
    }
    pub fn has_controls(&self) -> bool {
        self.count > 0
    }
    pub fn next_pong(&mut self) -> Option<(u64, u64)> {
        if self.count == 0 {
            return None;
        }
        let result = self.controls[self.head].take();
        self.head = (self.head + 1) % self.controls.len();
        self.count -= 1;
        result
    }
}
pub struct Shared {
    pub state: Mutex<State>,
    pub wake: Arc<Notify>,
    _memory: Arc<Lease>,
}
impl Shared {
    pub fn new(info: Info, request: u64) -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(
                std::mem::size_of::<Self>()
                    + std::mem::size_of::<Lease>()
                    + 4 * std::mem::size_of::<usize>(),
            )
            .ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            state: Mutex::new(State {
                ack_epoch: 0,
                ack_seq: 0,
                resyncs: 0,
                last_update: false,
                closed: false,
                failure: None,
                phase: Phase::Publishing,
                info,
                last_request: request,
                gestures: crate::transport_mouse_gestures::Gestures::new(
                    info.scope.binding.bytes(),
                ),
                copy_gesture: crate::transport_copy_gesture::Gestures::new(),
                inputs: crate::transport_input_runtime::Inputs::new()?,
                pending: None,
                view_until: Some(Instant::now() + Duration::from_secs(30)),
                subscription: None,
                events: crate::event_slots::Slots::new(),
                events_started: false,
                events_enabled: false,
                events_confirmed: false,
                event_until: None,
                controls: [None; 64],
                head: 0,
                count: 0,
            }),
            wake: Notify::new()?,
            _memory: Arc::new(memory),
        }))
    }
    // A registered Weak keeps this Arc allocation alive after State drops.
    // Its registration must retain the same budget until that Weak is removed.
    pub fn retain_allocation(&self) -> Arc<Lease> {
        self._memory.clone()
    }
    pub fn finish(&self, failure: Option<Error>) {
        self.state.lock().unwrap().finish(failure);
        self.wake.pulse();
    }
    // Err means a terminal transport failure; ordinary request refusals must
    // be returned as values. Latch before dropping the same observation lock.
    // The closure must not perform blocking I/O or re-enter State.
    pub fn transition<T>(
        &self,
        work: impl FnOnce(&mut State) -> Result<T, Error>,
    ) -> Result<T, Error> {
        let result = {
            let mut state = self.state.lock().unwrap();
            if state.closed {
                Err(state.failure.clone().unwrap_or_else(|| error("closed")))
            } else {
                let result = work(&mut state);
                if let Err(cause) = &result {
                    state.finish(Some(cause.clone()));
                }
                result
            }
        };
        if result.is_err() {
            self.wake.pulse();
        }
        result
    }
}
