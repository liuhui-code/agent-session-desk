// ASD original implementation, MIT. Admission counts live writers, not panes.
use crate::reply_payload::{Receiver, Reply};
use std::collections::VecDeque;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::mpsc;
use std::sync::{Arc, LazyLock};
use std::time::Duration;
use std::time::Instant;

pub const RESOURCE_ERROR: &str = "ASD-VIEW-ERROR resource-limit";
pub const MAX_VIEWS: usize = 4;
pub const MAX_QUERIES: usize = 4;
pub const MAX_BATCH: usize = 8;
static VIEWS: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(MAX_VIEWS));
static QUERIES: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(MAX_QUERIES));
pub const MAX_PENDING: usize = 64;
static PENDING: AtomicUsize = AtomicUsize::new(0);
static PENDING_HIGH: AtomicUsize = AtomicUsize::new(0);
static PENDING_REFUSED: AtomicUsize = AtomicUsize::new(0);

pub enum Wake {
    Resp(Pending),
    Frame,
}

pub struct Gate {
    limit: usize,
    used: AtomicUsize,
    high: AtomicUsize,
    rejected: AtomicUsize,
}
impl Gate {
    pub fn new(limit: usize) -> Arc<Self> {
        Arc::new(Self {
            limit,
            used: AtomicUsize::new(0),
            high: AtomicUsize::new(0),
            rejected: AtomicUsize::new(0),
        })
    }
    pub fn enter(self: &Arc<Self>) -> Option<Permit> { self.enter_reserved(0) }
    pub fn enter_reserved(self: &Arc<Self>, reserve: usize) -> Option<Permit> {
        match self
            .used
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| {
                (n < self.limit.saturating_sub(reserve)).then_some(n + 1)
            }) {
            Ok(previous) => {
                self.high.fetch_max(previous + 1, Ordering::Relaxed);
                Some(Permit(Arc::clone(self)))
            }
            Err(_) => {
                self.rejected.fetch_add(1, Ordering::Relaxed);
                None
            }
        }
    }
    pub fn failed(&self) -> bool {
        self.rejected.load(Ordering::Acquire) != 0
    }
}

pub struct Permit(Arc<Gate>);
impl Drop for Permit {
    fn drop(&mut self) {
        self.0.used.fetch_sub(1, Ordering::AcqRel);
    }
}
pub fn view() -> Option<Permit> {
    VIEWS.enter()
}
pub fn query() -> Option<Permit> {
    QUERIES.enter()
}

pub fn request(gate: &Arc<Gate>) -> Option<Permit> {
    let permit = gate.enter();
    if permit.is_none() {
        PENDING_REFUSED.fetch_add(1, Ordering::Relaxed);
    }
    permit
}

pub struct Pending {
    receiver: Receiver,
    _permit: Permit,
    started: Instant,
}
impl Pending {
    pub fn new(receiver: Receiver, permit: Permit) -> Self {
        let previous = PENDING.fetch_add(1, Ordering::AcqRel);
        PENDING_HIGH.fetch_max(previous + 1, Ordering::Relaxed);
        Self {
            receiver,
            _permit: permit,
            started: Instant::now(),
        }
    }
}

#[derive(Debug, PartialEq, Eq)]
pub enum Failure {
    QueueLimit,
    ReplyTimeout,
    ProducerEnded,
}
impl Failure {
    pub fn record(&self) -> &'static str {
        match self {
            Self::QueueLimit => RESOURCE_ERROR,
            Self::ReplyTimeout => "ASD-VIEW-ERROR reply-timeout",
            Self::ProducerEnded => "ASD-VIEW-ERROR reply-ended",
        }
    }
}
pub struct Delivery {
    pub reply: Reply,
    _pending: Pending,
}
pub struct WriterQueue {
    pending: VecDeque<Pending>,
}
impl WriterQueue {
    pub fn new() -> Self {
        Self {
            pending: VecDeque::with_capacity(MAX_PENDING),
        }
    }
    pub fn push(&mut self, pending: Pending) -> Result<(), Failure> {
        if self.pending.len() >= MAX_PENDING {
            return Err(Failure::QueueLimit);
        }
        self.pending.push_back(pending);
        Ok(())
    }
    pub fn ready(&mut self) -> Result<Option<Delivery>, Failure> {
        self.ready_at(Instant::now())
    }
    fn ready_at(&mut self, now: Instant) -> Result<Option<Delivery>, Failure> {
        let Some(front) = self.pending.front() else {
            return Ok(None);
        };
        if now.saturating_duration_since(front.started) >= Duration::from_secs(5) {
            return Err(Failure::ReplyTimeout);
        }
        match front.receiver.try_recv() {
            Ok(reply) => Ok(Some(Delivery {
                reply,
                _pending: self.pending.pop_front().unwrap(),
            })),
            Err(mpsc::TryRecvError::Empty) => Ok(None),
            Err(mpsc::TryRecvError::Disconnected) => Err(Failure::ProducerEnded),
        }
    }
}

pub struct Batch {
    deadline: Instant,
    used: usize,
}
impl Batch {
    pub fn new() -> Self {
        Self {
            deadline: Instant::now() + Duration::from_millis(2),
            used: 0,
        }
    }
    pub fn next(&mut self) -> bool {
        self.next_at(Instant::now())
    }
    fn next_at(&mut self, now: Instant) -> bool {
        if self.used >= MAX_BATCH || (self.used != 0 && now >= self.deadline) {
            return false;
        }
        self.used += 1;
        true
    }
}
impl Drop for Pending {
    fn drop(&mut self) {
        PENDING.fetch_sub(1, Ordering::AcqRel);
    }
}

// Structural counters only. No terminal data or endpoints.
pub fn stats() -> String {
    format!("ASD-REPLY-WORK 1 views={} view-limit={} views-high={} views-refused={} pending={} pending-limit={} pending-high={} pending-refused={} queries={} query-limit={} {}",
        VIEWS.used.load(Ordering::Acquire), MAX_VIEWS,
        VIEWS.high.load(Ordering::Relaxed), VIEWS.rejected.load(Ordering::Relaxed),
        PENDING.load(Ordering::Acquire), MAX_PENDING, PENDING_HIGH.load(Ordering::Relaxed), PENDING_REFUSED.load(Ordering::Relaxed), QUERIES.used.load(Ordering::Acquire), MAX_QUERIES, crate::reply_payload::stats()) + " " + &crate::legacy_state::stats() + " " + &crate::native_popup::stats()
}

#[cfg(test)]
#[path = "reply_flow_tests.rs"]
mod tests;
