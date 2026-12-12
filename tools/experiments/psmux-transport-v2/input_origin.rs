// ASD original MIT. Source connection ownership, not Session/Run authority.
use crate::reply_flow::{Gate, Permit, Wake};
use crate::reply_payload::{Allowance, Charge};
use crate::transport_memory::{global, Lease, SharedText};
use crate::view_slot::Slot;
use std::sync::{
    atomic::{AtomicBool, Ordering},
    mpsc, Arc, Mutex, Weak,
};

#[derive(Clone, Copy)]
pub enum Failure {
    Queue,
    Write,
    Target,
    Timeout,
}
impl Failure {
    fn index(self) -> usize {
        match self {
            Self::Queue => 0,
            Self::Write => 1,
            Self::Target => 2,
            Self::Timeout => 3,
        }
    }
    pub fn record(self) -> &'static str {
        match self {
            Self::Queue => "ASD-VIEW-ERROR input-queue-limit",
            Self::Write => "ASD-VIEW-ERROR input-write-failed",
            Self::Target => "ASD-VIEW-ERROR input-target-changed",
            Self::Timeout => "ASD-VIEW-ERROR input-queue-timeout",
        }
    }
}
struct Data {
    closed: AtomicBool,
    failed: AtomicBool,
    slot: Weak<Mutex<Slot>>,
    wake: mpsc::Sender<Wake>,
    allowance: Allowance,
    pending: Arc<Gate>,
    failures: [SharedText; 4],
    _memory: Lease,
}
// Read-only liveness from an existing connection, never an input permit.
// The prepaid weak allocation remains owned even after Data itself is dropped.
pub struct CloseWatch { source: Weak<Data>, _memory: Lease }
impl CloseWatch {
    pub fn bytes() -> usize { std::mem::size_of::<Data>() + 4 * std::mem::size_of::<usize>() + 128 }
    pub fn closed(&self) -> bool { self.source.upgrade().is_none_or(|d| d.closed.load(Ordering::Acquire) || d.failed.load(Ordering::Acquire)) }
}
#[derive(Clone)]
pub struct Origin(Arc<Data>);
pub struct Admission {
    _permit: Permit,
    _charge: Charge,
    expires: std::time::Instant,
    owner: Origin,
}
impl Admission {
    pub fn origin(&self) -> &Origin {
        &self.owner
    }
    pub fn may_execute(&self) -> bool {
        if !self.owner.may_execute() {
            return false;
        }
        if std::time::Instant::now() >= self.expires {
            self.owner.fail(Failure::Timeout);
            return false;
        }
        true
    }
}
impl Origin {
    pub fn close_watch(&self, memory: Lease) -> Option<CloseWatch> {
        if memory.bytes() < CloseWatch::bytes() { return None; }
        Some(CloseWatch { source: Arc::downgrade(&self.0), _memory: memory })
    }
    pub fn new(
        slot: &Arc<Mutex<Slot>>,
        wake: mpsc::Sender<Wake>,
        allowance: Allowance,
    ) -> Option<Self> {
        let memory = global().take(
            std::mem::size_of::<Data>()
                + std::mem::size_of::<Gate>()
                + 4 * std::mem::size_of::<usize>(),
        )?;
        let failures = [
            crate::transport_memory::copy(Failure::Queue.record())?,
            crate::transport_memory::copy(Failure::Write.record())?,
            crate::transport_memory::copy(Failure::Target.record())?,
            crate::transport_memory::copy(Failure::Timeout.record())?,
        ];
        Some(Self(Arc::new(Data {
            closed: AtomicBool::new(false),
            failed: AtomicBool::new(false),
            slot: Arc::downgrade(slot),
            wake,
            allowance,
            pending: Gate::new(64),
            failures,
            _memory: memory,
        })))
    }
    pub fn closed(&self) -> bool {
        self.0.closed.load(Ordering::Acquire)
    }
    pub fn close(&self) {
        self.observe_terminal();
        self.0.closed.store(true, Ordering::Release)
    }
    fn observe_terminal(&self) {
        // Retain the shared view's terminal decision before its writer/slot
        // disappears; a normal close still drains already-admitted v1 input.
        if self
            .0
            .slot
            .upgrade()
            .is_some_and(|slot| slot.lock().map_or(true, |slot| slot.failed()))
        {
            self.0.failed.store(true, Ordering::Release);
        }
    }
    // Accepted legacy requests retain their old drain semantics on normal
    // view close. A failed origin never resumes, even after its slot is gone.
    pub fn may_execute(&self) -> bool {
        self.observe_terminal();
        !self.0.failed.load(Ordering::Acquire)
    }
    pub fn admit(&self, bytes: usize) -> Option<Admission> {
        if self.closed() || !self.may_execute() {
            return None;
        }
        let healthy = self
            .0
            .slot
            .upgrade()
            .is_some_and(|slot| slot.lock().is_ok_and(|slot| !slot.failed()));
        if !healthy {
            return None;
        }
        let permit = match self.0.pending.enter() {
            Some(p) => p,
            None => {
                self.fail(Failure::Queue);
                return None;
            }
        };
        let charge = match self.0.allowance.input_charge(bytes) {
            Some(c) => c,
            None => {
                self.fail(Failure::Queue);
                return None;
            }
        };
        Some(Admission {
            _permit: permit,
            _charge: charge,
            expires: std::time::Instant::now() + std::time::Duration::from_secs(3),
            owner: self.clone(),
        })
    }
    pub fn fail(&self, failure: Failure) {
        if self.0.failed.swap(true, Ordering::AcqRel) {
            return;
        }
        let Some(slot) = self.0.slot.upgrade() else {
            return;
        };
        let wake = slot.lock().map_or(false, |mut slot| {
            slot.offer(self.0.failures[failure.index()].clone())
        });
        if wake {
            let _ = self.0.wake.send(Wake::Frame);
        }
    }
}
#[derive(Default)]
pub struct ReaderGuard(Option<Origin>);
impl ReaderGuard {
    pub fn set(&mut self, origin: Origin) {
        if let Some(old) = self.0.replace(origin) {
            old.close()
        }
    }
    pub fn get(&self) -> Option<&Origin> {
        self.0.as_ref()
    }
}
impl Drop for ReaderGuard {
    fn drop(&mut self) {
        if let Some(origin) = &self.0 {
            origin.close()
        }
    }
}

#[cfg(test)]
#[path = "input_origin_tests.rs"]
mod tests;
