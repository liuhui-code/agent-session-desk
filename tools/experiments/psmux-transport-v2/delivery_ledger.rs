// ASD original MIT. Native writer completion evidence, never Agent acceptance.
use crate::reply_flow::{Gate, Permit};
use crate::transport_memory::{global, Lease};
use std::io::ErrorKind;
use std::sync::{Arc, Condvar, Mutex};
use std::time::{Duration, Instant};

pub const MAX_RECEIPTS: usize = 32;
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Refusal {
    Unavailable,
    Resource,
    Closed,
    WrongWriter,
}
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Stage {
    QueueAdmission,
    PipeWrite,
    Flush,
    PasteRemainder,
    Abandoned,
    Sequence,
    ConsoleWrite,
    ConsoleControl,
}
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Outcome {
    Written { queued_items: u64 },
    NoQueuedEvidence,
    Failed { stage: Stage, kind: ErrorKind },
    ClosedUncertain,
}
#[derive(Default)]
struct Progress {
    queued: u64,
    terminal: Option<Outcome>,
}
pub struct Tracker {
    progress: Mutex<Progress>,
    slots: Arc<Gate>,
    _memory: Lease,
}
struct Completion {
    result: Mutex<Option<Outcome>>,
    changed: Condvar,
    wake: Mutex<Option<Arc<dyn CompletionWake>>>,
    _permit: Permit,
    // The permit also retains the Gate paid for by owner. Drop it first.
    owner: Arc<Tracker>,
    _memory: Lease,
}
pub trait CompletionWake: Send + Sync {
    fn wake(&self);
}
// A reserved completion owns its exact original tracker slot and metadata.
// It captures no input prefix until the protected operation actually starts.
pub struct Reservation {
    completion: Arc<Completion>,
}
impl Reservation {
    pub fn prior_failure(&self) -> Option<Outcome> {
        self.completion.owner.terminal()
    }
    pub fn notify(&self, wake: Arc<dyn CompletionWake>) {
        *lock(&self.completion.wake) = Some(wake);
    }
    pub fn start(self) -> Result<Start, Refusal> {
        let before = {
            let p = lock(&self.completion.owner.progress);
            if p.terminal.is_some() {
                return Err(Refusal::Closed);
            }
            p.queued
        };
        Ok(Start {
            completion: self.completion,
            before,
            finished: false,
        })
    }
}
pub struct Start {
    completion: Arc<Completion>,
    before: u64,
    finished: bool,
}
pub struct Fence {
    completion: Arc<Completion>,
    before: u64,
    after: u64,
    completed: bool,
}
pub struct Ticket {
    completion: Arc<Completion>,
}
// A failure of this operation's console call does not break the pipe or
// poison another binding's receipts. No new completion allocation is made.
pub struct Reporter {
    completion: Arc<Completion>,
}
impl Clone for Reporter {
    fn clone(&self) -> Self {
        Self {
            completion: self.completion.clone(),
        }
    }
}
impl Reporter {
    pub fn fail(&self, stage: Stage, kind: ErrorKind) {
        let owner = lock(&self.completion.owner.progress);
        self.completion
            .publish(owner.terminal.unwrap_or(Outcome::Failed { stage, kind }));
    }
}

fn lock<T>(value: &Mutex<T>) -> std::sync::MutexGuard<'_, T> {
    value
        .lock()
        .unwrap_or_else(std::sync::PoisonError::into_inner)
}
impl Tracker {
    pub fn new() -> Option<Arc<Self>> {
        let bytes = std::mem::size_of::<Self>()
            + std::mem::size_of::<Gate>()
            + 4 * std::mem::size_of::<usize>();
        let memory = global().take(bytes)?;
        Some(Arc::new(Self {
            progress: Mutex::new(Progress::default()),
            slots: Gate::new(MAX_RECEIPTS),
            _memory: memory,
        }))
    }
    pub fn begin(self: &Arc<Self>) -> Result<Start, Refusal> {
        self.reserve()?.start()
    }
    pub fn reserve(self: &Arc<Self>) -> Result<Reservation, Refusal> {
        if self.terminal().is_some() {
            return Err(Refusal::Closed);
        }
        let permit = self.slots.enter().ok_or(Refusal::Resource)?;
        let bytes = std::mem::size_of::<Completion>() + 2 * std::mem::size_of::<usize>();
        let memory = global().take(bytes).ok_or(Refusal::Resource)?;
        let completion = Arc::new(Completion {
            result: Mutex::new(None),
            changed: Condvar::new(),
            wake: Mutex::new(None),
            owner: self.clone(),
            _permit: permit,
            _memory: memory,
        });
        Ok(Reservation { completion })
    }
    pub fn queued(&self) {
        let mut p = lock(&self.progress);
        if let Some(next) = p.queued.checked_add(1) {
            p.queued = next
        } else {
            p.terminal.get_or_insert(Outcome::Failed {
                stage: Stage::Sequence,
                kind: ErrorKind::Other,
            });
        }
    }
    pub fn failed(&self, stage: Stage, kind: ErrorKind) {
        lock(&self.progress)
            .terminal
            .get_or_insert(Outcome::Failed { stage, kind });
    }
    pub fn close(&self) {
        lock(&self.progress)
            .terminal
            .get_or_insert(Outcome::ClosedUncertain);
    }
    fn terminal(&self) -> Option<Outcome> {
        lock(&self.progress).terminal
    }
    pub fn prior_failure(&self) -> Option<Outcome> {
        self.terminal()
    }
    pub fn finish(self: &Arc<Self>, mut start: Start) -> Result<(Fence, Ticket), Refusal> {
        if !Arc::ptr_eq(self, &start.completion.owner) {
            return Err(Refusal::WrongWriter);
        }
        let after = lock(&self.progress).queued;
        start.finished = true;
        Ok((
            Fence {
                completion: start.completion.clone(),
                before: start.before,
                after,
                completed: false,
            },
            Ticket {
                completion: start.completion.clone(),
            },
        ))
    }
}
impl Completion {
    fn publish(&self, outcome: Outcome) {
        let mut result = lock(&self.result);
        if result.is_none() {
            *result = Some(outcome);
            self.changed.notify_all();
            drop(result);
            if let Some(wake) = lock(&self.wake).as_ref() {
                wake.wake();
            }
        }
    }
}
impl Start {
    pub fn reporter(&self) -> Reporter {
        Reporter {
            completion: self.completion.clone(),
        }
    }
    pub fn notify(&self, wake: Arc<dyn CompletionWake>) {
        *lock(&self.completion.wake) = Some(wake);
    }
}
impl Drop for Start {
    fn drop(&mut self) {
        if self.finished {
            return;
        }
        let accepted = lock(&self.completion.owner.progress).queued != self.before;
        if accepted {
            // Losing a fence cannot make an already accepted input replayable
            // or free this writer for new verified transactions.
            self.completion
                .owner
                .failed(Stage::Abandoned, ErrorKind::Interrupted);
            self.completion
                .publish(self.completion.owner.terminal().unwrap());
        } else {
            self.completion.publish(Outcome::NoQueuedEvidence);
        }
    }
}
impl Fence {
    pub fn complete(mut self) {
        let outcome = {
            let p = lock(&self.completion.owner.progress);
            if let Some(error) = p.terminal {
                error
            } else if self.after == self.before {
                Outcome::NoQueuedEvidence
            } else {
                Outcome::Written {
                    queued_items: self.after - self.before,
                }
            }
        };
        self.completion.publish(outcome);
        self.completed = true;
    }
}
impl Drop for Fence {
    fn drop(&mut self) {
        if !self.completed {
            self.completion
                .owner
                .failed(Stage::Abandoned, ErrorKind::Interrupted);
            self.completion
                .publish(self.completion.owner.terminal().unwrap());
        }
    }
}
impl Ticket {
    pub fn try_result(&self) -> Option<Outcome> {
        let result = *lock(&self.completion.result);
        if result.is_some() {
            return result;
        }
        if let Some(terminal) = self.completion.owner.terminal() {
            // Latch the first terminal observation; racing native completion
            // must not later promote this closed observation into success.
            self.completion.publish(terminal);
            *lock(&self.completion.result)
        } else {
            None
        }
    }
    pub fn wait_timeout(&self, timeout: Duration) -> Option<Outcome> {
        let end = Instant::now().checked_add(timeout)?;
        loop {
            if let Some(result) = self.try_result() {
                return Some(result);
            }
            let remaining = end.checked_duration_since(Instant::now())?;
            let result = lock(&self.completion.result);
            if result.is_some() {
                return *result;
            }
            let (next, _) = self
                .completion
                .changed
                .wait_timeout(result, remaining)
                .unwrap_or_else(std::sync::PoisonError::into_inner);
            drop(next);
        }
    }
}
#[cfg(test)]
#[path = "delivery_ledger_tests.rs"]
mod tests;
