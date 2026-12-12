// ASD original MIT. cfg(test), Unix-only controlled search producer delay.
// No env hook, user data, process handle or native input is used.
use std::sync::atomic::{AtomicU64, AtomicUsize, Ordering};
static DELAY: AtomicU64 = AtomicU64::new(0);
static CALLS: AtomicUsize = AtomicUsize::new(0);
pub const PATTERN: &str = "PUBLIC_SLOW_SEARCH";
pub struct Hold;
impl Hold {
    pub fn new(ms: u64) -> Self {
        CALLS.store(0, Ordering::Release); assert_eq!(DELAY.swap(ms, Ordering::AcqRel), 0); Self
    }
    pub fn calls(&self) -> usize { CALLS.load(Ordering::Acquire) }
}
impl Drop for Hold { fn drop(&mut self) { DELAY.store(0, Ordering::Release); } }
pub fn enter(pattern: &str) {
    let delay = DELAY.load(Ordering::Acquire);
    if delay == 0 || pattern != PATTERN { return; }
    CALLS.fetch_add(1, Ordering::AcqRel);
    std::thread::sleep(std::time::Duration::from_millis(delay));
}
