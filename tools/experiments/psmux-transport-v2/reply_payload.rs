// ASD original implementation, MIT. Retained replies, not PTY/history storage.
use crate::reply_flow::{Wake, RESOURCE_ERROR};
use std::fmt;
use std::ops::Deref;
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::sync::{mpsc, Arc, LazyLock, Mutex, OnceLock, Weak};
use std::time::Duration;

pub const MAX_RETAINED_BYTES: usize = 32 * 1024 * 1024;
pub const MAX_CLIENT_BYTES: usize = MAX_RETAINED_BYTES / crate::reply_flow::MAX_VIEWS;
static GLOBAL: LazyLock<Arc<Bytes>> = LazyLock::new(|| Bytes::new(MAX_RETAINED_BYTES));
static REFUSALS: AtomicUsize = AtomicUsize::new(0);

use crate::transport_memory::{Lease as Reservation, Pool as Bytes, SharedText};

pub(crate) struct Charge {
    _global: Reservation,
    _local: Reservation,
    _transport: Reservation,
    _descriptor: Arc<Reservation>,
}

#[derive(Clone)]
pub struct Allowance {
    local: Arc<Bytes>,
    global: Arc<Bytes>,
    failed: Arc<AtomicBool>,
    terminal: Arc<OnceLock<Weak<Mutex<crate::view_slot::Slot>>>>,
    transport: Arc<Bytes>,
    _memory: Arc<Reservation>,
}
impl Allowance {
    pub fn new() -> Option<Self> {
        Self::in_transport(crate::transport_memory::global())
    }
    fn in_transport(transport: Arc<Bytes>) -> Option<Self> {
        // Four owned Arc allocations: local pool, failure flag, terminal slot,
        // and this shared lease. The static global pool is reserved once.
        let bytes = std::mem::size_of::<Bytes>()
            + std::mem::size_of::<AtomicBool>()
            + std::mem::size_of::<OnceLock<Weak<Mutex<crate::view_slot::Slot>>>>()
            + std::mem::size_of::<Reservation>()
            + 8 * std::mem::size_of::<usize>() + crate::reply_cell::SYNC_RESERVE;
        let memory = transport.take(bytes)?;
        Some(Self {
            local: Bytes::new(MAX_CLIENT_BYTES),
            global: Arc::clone(&GLOBAL),
            failed: Arc::new(AtomicBool::new(false)),
            terminal: Arc::new(OnceLock::new()),
            transport,
            _memory: Arc::new(memory),
        })
    }
    fn take(&self, size: usize, transport: usize) -> Option<Charge> {
        let global = self.global.take(size)?;
        let local = self.local.take(size)?;
        let transport = self.transport.take(transport)?;
        Some(Charge {
            _global: global,
            _local: local,
            _transport: transport,
            _descriptor: self._memory.clone(),
        })
    }
    pub fn failed(&self) -> bool {
        self.failed.load(Ordering::Acquire)
    }
    pub(crate) fn input_charge(&self, size: usize) -> Option<Charge> {
        if self.failed() || self.view_failed() {
            return None;
        }
        self.take(size, size)
    }
    pub fn bind_view(&self, slot: &Arc<Mutex<crate::view_slot::Slot>>) -> bool {
        // Writer retains this descriptor through deregistration; prepay and
        // initialize the platform-lazy slot mutex before any failure path.
        // try_lock never waits for an already-published slot.
        drop(slot.try_lock());
        self.terminal.set(Arc::downgrade(slot)).is_ok()
    }
    fn terminal_slot(&self) -> Option<Arc<Mutex<crate::view_slot::Slot>>> {
        self.terminal.get().and_then(Weak::upgrade)
    }
    fn view_failed(&self) -> bool {
        // Unbound one-shot replies keep their original contract. Losing an
        // already-bound owner is closure, never permission to capture again.
        self.terminal.get().is_some_and(|owner| {
            owner
                .upgrade()
                .map_or(true, |s| s.lock().map_or(true, |s| s.failed()))
        })
    }
    fn latch(&self, text: &str) {
        if !crate::view_slot::is_terminal(text) {
            return;
        }
        if let Some(slot) = self.terminal_slot() {
            if let Ok(mut slot) = slot.lock() {
                if !slot.failed() {
                    slot.offer(crate::view_slot::refusal(text));
                }
            }
        }
    }
    #[cfg(test)]
    fn with_limits(local: usize, global: usize) -> Self {
        let mut owner = Self::new().unwrap();
        owner.local = Bytes::new(local);
        owner.global = Bytes::new(global);
        owner
    }
}

enum Text {
    Owned(String),
    Shared(SharedText),
    Static(&'static str),
}
pub struct Reply {
    text: Text,
    _charge: Option<Charge>,
    failure: bool,
}
impl Reply {
    pub fn failure_message(&self) -> Option<&'static str> {
        if !self.failure { return None; }
        Some(match &**self {
            "ASD-VIEW-ERROR reply-timeout" => "ERROR: terminal reply wait expired",
            "ASD-VIEW-ERROR reply-ended" => "ERROR: terminal reply producer ended",
            _ => "ERROR: terminal resource limit",
        })
    }
    pub fn failed(&self) -> bool {
        self.failure
    }
    pub fn terminal(&self) -> bool {
        self.failure || crate::view_slot::is_terminal(self)
    }
}
impl Deref for Reply {
    type Target = str;
    fn deref(&self) -> &str {
        match &self.text {
            Text::Owned(v) => v,
            Text::Static(v) => v,
            Text::Shared(v) => v,
        }
    }
}
impl fmt::Display for Reply {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self)
    }
}

pub struct Sender {
    cell: Arc<crate::reply_cell::Cell<Reply>>,
    sent: AtomicBool,
    allowance: Allowance,
    wake: Option<mpsc::Sender<Wake>>,
}
pub struct Receiver {
    cell: Arc<crate::reply_cell::Cell<Reply>>,
}
pub fn channel(
    allowance: Allowance,
    wake: Option<mpsc::Sender<Wake>>,
) -> Option<(Sender, Receiver)> {
    let cell = crate::reply_cell::Cell::new(&allowance.transport)?;
    Some((
        Sender {
            cell: cell.clone(),
            sent: AtomicBool::new(false),
            allowance,
            wake,
        },
        Receiver { cell },
    ))
}
impl Sender {
    // Cell and writer wake already have their original bounded owner. A
    // fixed terminal record must survive the same exhausted payload pool.
    pub fn fail(&self, failure: crate::reply_flow::Failure) -> Result<(), ()> {
        if self.closed() || self.sent.swap(true, Ordering::AcqRel) { return Err(()); }
        let reply = Reply { text: Text::Static(failure.record()), _charge: None, failure: true };
        self.allowance.latch(&reply);
        self.allowance.failed.store(true, Ordering::Release);
        self.cell.send(reply).map_err(|_| ())?;
        if let Some(wake) = &self.wake { let _ = wake.send(Wake::Frame); }
        Ok(())
    }
    pub fn closed(&self) -> bool {
        self.cell.closed() || self.allowance.view_failed()
    }
    // Ok(true) means a retained payload was transferred, never native input acceptance.
    // Ok(false) is the reserved static resource error; no truncated payload is sent.
    pub fn send(&self, text: String) -> Result<bool, ()> {
        if self.closed() || self.sent.swap(true, Ordering::AcqRel) {
            return Err(());
        }
        let cost = text.capacity().checked_add(std::mem::size_of::<Reply>());
        let charge = cost.and_then(|n| self.allowance.take(n, n));
        self.deliver(Text::Owned(text), charge)
    }
    pub fn send_shared(&self, text: SharedText) -> Result<bool, ()> {
        if self.closed() || self.sent.swap(true, Ordering::AcqRel) {
            return Err(());
        }
        let charge = if text.as_str() == RESOURCE_ERROR {
            None
        } else {
            text.charged_bytes()
                .checked_add(std::mem::size_of::<Reply>())
                .and_then(|n| self.allowance.take(n, std::mem::size_of::<Reply>()))
        };
        self.deliver(Text::Shared(text), charge)
    }
    fn deliver(&self, text: Text, charge: Option<Charge>) -> Result<bool, ()> {
        let reply = if let Some(charge) = charge {
            Reply {
                text,
                _charge: Some(charge),
                failure: false,
            }
        } else {
            REFUSALS.fetch_add(1, Ordering::Relaxed);
            Reply {
                text: Text::Static(RESOURCE_ERROR),
                _charge: None,
                failure: true,
            }
        };
        // Publish the terminal reason before waking the writer or setting the
        // generic budget flag; otherwise the latter could mask frame-limit.
        self.allowance.latch(&reply);
        if reply.failure {
            self.allowance.failed.store(true, Ordering::Release);
        }
        let accepted = !reply.failure;
        self.cell.send(reply).map_err(|_| ())?;
        if let Some(wake) = &self.wake {
            let _ = wake.send(Wake::Frame);
        }
        Ok(accepted)
    }
}
impl Receiver {
    pub fn recv(&self) -> Result<Reply, mpsc::RecvError> {
        self.cell.recv()
    }
    pub fn recv_timeout(&self, timeout: Duration) -> Result<Reply, mpsc::RecvTimeoutError> {
        self.cell.recv_timeout(timeout)
    }
    pub fn try_recv(&self) -> Result<Reply, mpsc::TryRecvError> {
        self.cell.try_recv()
    }
}
impl Drop for Receiver {
    fn drop(&mut self) {
        self.cell.close_receiver();
    }
}
pub fn stats() -> String {
    format!(
        "reply-bytes={} reply-bytes-limit={} reply-bytes-high={} reply-bytes-refused={}",
        GLOBAL.used.load(Ordering::Acquire),
        MAX_RETAINED_BYTES,
        GLOBAL.high.load(Ordering::Relaxed),
        REFUSALS.load(Ordering::Relaxed)
    )
}

#[cfg(test)]
#[path = "reply_payload_tests.rs"]
mod tests;

impl Drop for Sender {
    fn drop(&mut self) {
        self.cell.close_sender();
    }
}
