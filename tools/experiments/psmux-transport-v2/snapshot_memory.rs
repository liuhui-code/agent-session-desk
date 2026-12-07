// ASD original implementation, MIT. One lease for a complete typed snapshot.
use crate::transport_memory::{global, Lease, Pool};
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::Arc;

pub const LIMIT: usize = 8 * 1024 * 1024;
static LIVE: AtomicUsize = AtomicUsize::new(0);
static HIGH: AtomicUsize = AtomicUsize::new(0);
static REFUSED: AtomicUsize = AtomicUsize::new(0);

pub struct Budget {
    lease: Lease,
    limit: usize,
}
impl Budget {
    pub fn new() -> Self {
        Self::in_pool(global(), LIMIT)
    }
    fn in_pool(pool: Arc<Pool>, limit: usize) -> Self {
        Self {
            lease: pool.take(0).unwrap(),
            limit,
        }
    }
    fn refuse<T>() -> Result<T, ()> {
        REFUSED.fetch_add(1, Ordering::Relaxed);
        Err(())
    }
    fn charge(&mut self, size: usize) -> Result<(), ()> {
        if !self
            .lease
            .bytes()
            .checked_add(size)
            .is_some_and(|n| n <= self.limit)
            || !self.lease.grow(size)
        {
            return Self::refuse();
        }
        LIVE.fetch_add(size, Ordering::AcqRel);
        HIGH.fetch_max(self.lease.bytes(), Ordering::Relaxed);
        Ok(())
    }
    fn free(&mut self, size: usize) {
        if self.lease.release(size) {
            LIVE.fetch_sub(size, Ordering::AcqRel);
        }
    }
    // Prepay conservative temporary storage owned by this exact operation.
    pub fn storage(&mut self, bytes: usize) -> Result<(), ()> {
        self.charge(bytes)
    }
    pub fn push<T>(&mut self, values: &mut Vec<T>, value: T) -> Result<(), ()> {
        if values.len() == values.capacity() {
            let capacity = values.capacity().checked_mul(2).ok_or(())?.max(4);
            let size = capacity.checked_mul(std::mem::size_of::<T>()).ok_or(())?;
            self.charge(size)?;
            let old = values
                .capacity()
                .checked_mul(std::mem::size_of::<T>())
                .ok_or(())?;
            if values.try_reserve_exact(capacity - values.len()).is_err() {
                return Self::refuse();
            }
            let actual = values
                .capacity()
                .checked_mul(std::mem::size_of::<T>())
                .ok_or(())?;
            self.charge(actual.saturating_sub(size))?;
            self.free(old); // only after realloc completes; old+new were charged
        }
        values.push(value);
        Ok(())
    }
    pub fn text(&mut self, value: &str) -> Result<String, ()> {
        let mut text = String::new();
        self.append(&mut text, value)?;
        Ok(text)
    }
    pub fn append(&mut self, text: &mut String, value: &str) -> Result<(), ()> {
        let size = text.len().checked_add(value.len()).ok_or(())?;
        if size > text.capacity() {
            let capacity = size.max(text.capacity().saturating_mul(2));
            self.charge(capacity)?;
            let old = text.capacity();
            if text.try_reserve_exact(capacity - text.len()).is_err() {
                return Self::refuse();
            }
            self.charge(text.capacity().saturating_sub(capacity))?;
            self.free(old);
        }
        text.push_str(value);
        Ok(())
    }
}
impl Drop for Budget {
    fn drop(&mut self) {
        LIVE.fetch_sub(self.lease.bytes(), Ordering::AcqRel);
    }
}
pub fn stats() -> String {
    format!(
        "snapshot-bytes={} snapshot-limit={} snapshot-owner-high={} snapshot-refused={}",
        LIVE.load(Ordering::Acquire),
        LIMIT,
        HIGH.load(Ordering::Relaxed),
        REFUSED.load(Ordering::Relaxed)
    )
}
#[cfg(test)]
#[path = "snapshot_memory_tests.rs"]
mod tests;
