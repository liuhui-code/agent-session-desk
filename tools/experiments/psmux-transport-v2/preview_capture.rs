// ASD original MIT. Scoped nonblocking parser observation; callers own output.
// Outside this entry the pinned legacy layout API keeps its original behavior.
use std::{cell::Cell, io, sync::{Mutex, MutexGuard, TryLockError}};
thread_local! {
    static ACTIVE: Cell<bool> = const { Cell::new(false) };
    static FAILURE: Cell<u8> = const { Cell::new(0) };
}
pub fn active() -> bool { ACTIVE.get() }
pub fn reject(error: io::Error) {
    if ACTIVE.get() && FAILURE.get() == 0 {
        FAILURE.set(match error.kind() { io::ErrorKind::WouldBlock => 1, io::ErrorKind::OutOfMemory => 3, _ => 2 });
    }
}
pub fn failed() -> bool { (ACTIVE.get() && FAILURE.get() != 0) || crate::typed_layout::failed() }
fn error() -> io::Error {
    io::Error::from(match FAILURE.get() { 1 => io::ErrorKind::WouldBlock, 3 => io::ErrorKind::OutOfMemory, _ => io::ErrorKind::InvalidData })
}
pub fn run<T>(capture: impl FnOnce() -> io::Result<T>) -> io::Result<crate::typed_layout::Owned<T>> {
    crate::typed_layout::capture(|| run_inner(capture))
}
pub fn observe<T>(capture: impl FnOnce() -> io::Result<T>) -> io::Result<T> { run_inner(capture) }
fn run_inner<T>(capture: impl FnOnce() -> io::Result<T>) -> io::Result<T> {
    if ACTIVE.get() {
        let result = capture();
        return if failed() { Err(error()) } else { result };
    }
    struct Restore(bool, u8);
    impl Drop for Restore {
        fn drop(&mut self) { ACTIVE.set(self.0); FAILURE.set(self.1); }
    }
    let _restore = Restore(ACTIVE.replace(true), FAILURE.replace(0));
    let result = capture();
    if failed() { Err(error()) } else { result }
}
pub fn parser<T>(term: &Mutex<T>) -> Result<MutexGuard<'_, T>, ()> {
    if !ACTIVE.get() { return term.lock().map_err(|_| ()); }
    if failed() { return Err(()); }
    match term.try_lock() {
        Ok(value) => Ok(value),
        Err(TryLockError::WouldBlock) => { FAILURE.set(1); Err(()) }
        Err(TryLockError::Poisoned(_)) => { FAILURE.set(2); Err(()) }
    }
}
