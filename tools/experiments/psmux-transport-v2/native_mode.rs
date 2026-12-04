// ASD original MIT. A read-only original-writer job, not an input receipt.
use crate::delivery_ledger::{CompletionWake, Refusal};
use crate::native_payload::{Hold, State};
use crate::transport_memory::{global, Lease};
use std::cell::Cell;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, OnceLock};
use std::time::{Duration, Instant};

pub const FRESH: Duration = Duration::from_secs(2);
#[derive(Clone, Copy, Debug)]
pub struct Observation {
    pub pid: u32,
    pub mode: Option<u32>,
    pub at: Instant,
}
impl Observation {
    pub fn fresh(self) -> bool {
        self.at.elapsed() < FRESH
    }
    pub fn fresh_for(self, pid: Option<u32>) -> bool {
        pid == Some(self.pid) && self.fresh()
    }
    pub fn latest(self, cache: Option<(Instant, Option<u32>)>) -> Self {
        match cache {
            Some((at, mode)) if at > self.at && at.elapsed() < FRESH => Self {
                pid: self.pid,
                mode,
                at,
            },
            _ => self,
        }
    }
}
struct Data {
    result: OnceLock<Result<Observation, Refusal>>,
    cancelled: AtomicBool,
    closed: Arc<State>,
    wake: Arc<dyn CompletionWake>,
    _memory: Lease,
}
pub struct Ticket {
    data: Arc<Data>,
}
pub struct Job {
    pid: u32,
    data: Arc<Data>,
    _hold: Hold,
}
impl Ticket {
    pub fn native_failure(&self) -> Option<(crate::delivery_ledger::Stage, std::io::ErrorKind)> {
        self.data.closed.native_failure()
    }
    pub fn poll(&self) -> Option<Result<Observation, Refusal>> {
        if self.data.closed.load(Ordering::Acquire) {
            return Some(Err(Refusal::Closed));
        }
        self.data.result.get().copied()
    }
}
impl Drop for Ticket {
    fn drop(&mut self) {
        self.data.cancelled.store(true, Ordering::Release);
    }
}
pub fn request(
    closed: &Arc<State>,
    pid: u32,
    wake: Arc<dyn CompletionWake>,
) -> Result<(Ticket, Box<Job>), Refusal> {
    if pid == 0 {
        return Err(Refusal::Unavailable);
    }
    if closed.load(Ordering::Acquire) {
        return Err(Refusal::Closed);
    }
    let hold = Hold::new(closed, 0, std::mem::size_of::<Job>()).ok_or(Refusal::Resource)?;
    let memory = global()
        .take(std::mem::size_of::<Data>() + 2 * std::mem::size_of::<usize>())
        .ok_or(Refusal::Resource)?;
    let data = Arc::new(Data {
        result: OnceLock::new(),
        cancelled: AtomicBool::new(false),
        closed: closed.clone(),
        wake,
        _memory: memory,
    });
    Ok((
        Ticket { data: data.clone() },
        Box::new(Job {
            pid,
            data,
            _hold: hold,
        }),
    ))
}
impl Job {
    fn publish(&self, result: Result<Observation, Refusal>) {
        if self.data.result.set(result).is_ok() {
            self.data.wake.wake();
        }
    }
    pub fn unavailable(self: Box<Self>) {
        self.publish(Err(Refusal::Unavailable));
    }
    pub fn run(self: Box<Self>, query: impl FnOnce(u32) -> Option<u32>) {
        if self.data.cancelled.load(Ordering::Acquire) {
            return;
        }
        if self.data.closed.load(Ordering::Acquire) {
            self.publish(Err(Refusal::Closed));
            return;
        }
        let mode = query(self.pid);
        if self.data.closed.load(Ordering::Acquire) {
            self.publish(Err(Refusal::Closed));
        } else {
            self.publish(Ok(Observation {
                pid: self.pid,
                mode,
                at: Instant::now(),
            }));
        }
    }
}

// Scoped to one validated Main input handler. The worker has no override and
// still performs the real query. Legacy Main calls outside this scope do too.
thread_local! { static SNAPSHOT:Cell<Option<Option<u32>>>=const { Cell::new(None) }; }
pub fn snapshot() -> Option<Option<u32>> {
    SNAPSHOT.get()
}
pub fn with_snapshot<R>(value: Option<Option<u32>>, run: impl FnOnce() -> R) -> R {
    struct Restore(Option<Option<u32>>);
    impl Drop for Restore {
        fn drop(&mut self) {
            SNAPSHOT.set(self.0);
        }
    }
    let _restore = Restore(SNAPSHOT.replace(value));
    run()
}

#[cfg(test)]
#[path = "native_mode_tests.rs"]
mod tests;
