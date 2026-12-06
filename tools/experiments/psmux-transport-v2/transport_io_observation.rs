// ASD original MIT. Fixed-size structural counters, never bytes or identities.
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::Instant;
static ACTIVE: AtomicU64 = AtomicU64::new(0);
static COMPLETED: AtomicU64 = AtomicU64::new(0);
static LONGEST_US: AtomicU64 = AtomicU64::new(0);
pub struct Write {
    start: Instant,
}
impl Write {
    pub fn begin() -> Self {
        ACTIVE.fetch_add(1, Ordering::Relaxed);
        Self {
            start: Instant::now(),
        }
    }
}
impl Drop for Write {
    fn drop(&mut self) {
        LONGEST_US.fetch_max(
            self.start.elapsed().as_micros().min(u64::MAX as u128) as u64,
            Ordering::Relaxed,
        );
        COMPLETED.fetch_add(1, Ordering::Relaxed);
        ACTIVE.fetch_sub(1, Ordering::Relaxed);
    }
}
pub fn stats() -> String {
    format!(
        "v2-write-active={} v2-write-completed={} v2-write-max-us={}",
        ACTIVE.load(Ordering::Relaxed),
        COMPLETED.load(Ordering::Relaxed),
        LONGEST_US.load(Ordering::Relaxed)
    )
}
