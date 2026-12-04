// ASD original MIT. Synchronous dispatch error observation, not a native receipt.
use std::cell::Cell;
use std::io::{self, ErrorKind};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Phase {
    Handler,
    Enqueue,
    Admission,
    Native,
}
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Failure {
    pub phase: Phase,
    pub kind: ErrorKind,
}
thread_local! {
    // None = no dispatch. One fixed slot; no cross-thread/source attribution.
    static CURRENT:Cell<Option<Option<Failure>>>=const {Cell::new(None)};
}
pub fn record(phase: Phase, kind: ErrorKind) {
    CURRENT.with(|current| {
        if current.get() == Some(None) {
            current.set(Some(Some(Failure { phase, kind })))
        }
    });
}
pub fn io<T>(result: io::Result<T>) -> io::Result<T> {
    if let Err(ref error) = result {
        record(Phase::Handler, error.kind())
    }
    result
}
struct Guard;
impl Drop for Guard {
    fn drop(&mut self) {
        CURRENT.with(|slot| slot.set(None));
    }
}
pub fn run<T>(operation: impl FnOnce() -> io::Result<T>) -> Result<T, Failure> {
    let entered = CURRENT.with(|slot| {
        if slot.get().is_some() {
            false
        } else {
            slot.set(Some(None));
            true
        }
    });
    if !entered {
        record(Phase::Handler, ErrorKind::Other);
        return Err(Failure {
            phase: Phase::Handler,
            kind: ErrorKind::Other,
        });
    }
    let _guard = Guard;
    let result = io(operation());
    let failure = CURRENT.with(|slot| slot.get().flatten());
    if let Some(failure) = failure {
        return Err(failure);
    }
    result.map_err(|error| Failure {
        phase: Phase::Handler,
        kind: error.kind(),
    })
}

#[cfg(test)]
#[path = "input_observation_tests.rs"]
mod tests;
