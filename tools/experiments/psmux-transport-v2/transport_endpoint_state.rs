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
    fn new() -> Result<Arc<Self>, Error> {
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
        self.changed.notify_one();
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
}
pub struct Pending {
    pub dispatch: Option<Box<crate::transport_endpoint_rpc::Request>>,
    pub receiver: crate::reply_payload::Receiver,
    pub info: Arc<Cell>,
    pub request: u64,
    pub until: Instant,
}
pub struct State {
    pub closed: bool,
    pub failure: Option<Error>,
    pub phase: Phase,
    pub info: Info,
    pub last_request: u64,
    pub pending: Option<Pending>,
    controls: [Option<(u64, u64)>; 64],
    head: usize,
    count: usize,
}
impl State {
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
    _memory: Lease,
}
impl Shared {
    pub fn new(info: Info, request: u64) -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            state: Mutex::new(State {
                closed: false,
                failure: None,
                phase: Phase::Publishing,
                info,
                last_request: request,
                pending: None,
                controls: [None; 64],
                head: 0,
                count: 0,
            }),
            wake: Notify::new()?,
            _memory: memory,
        }))
    }
    pub fn finish(&self, failure: Option<Error>) {
        let mut state = self.state.lock().unwrap();
        if !state.closed {
            state.failure = failure;
            state.closed = true;
        }
        drop(state);
        self.wake.pulse();
    }
}
