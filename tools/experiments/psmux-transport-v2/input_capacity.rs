// ASD original MIT. Connection-owned bounded input capacity, not an RSS meter.
use crate::transport_memory::{global, Lease};
use crate::wire_record::Error;
use std::sync::{
    atomic::{AtomicUsize, Ordering},
    Arc,
};
pub const ITEMS: usize = 32;
pub const PAYLOAD: usize = 256 * 1024;
pub const METADATA: usize = 4096;
pub struct Capacity {
    items: AtomicUsize,
    bytes: AtomicUsize,
    _memory: Lease,
}
pub struct Hold {
    pool: Arc<Capacity>,
    bytes: usize,
}
pub enum Memory {
    Standalone(Lease),
    Pooled(Hold),
}
fn error() -> Error {
    Error::new("input", "resource-limit", 0, 0)
}
impl Capacity {
    pub fn new() -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(
                PAYLOAD
                    + ITEMS * METADATA
                    + std::mem::size_of::<Self>()
                    + 2 * std::mem::size_of::<usize>(),
            )
            .ok_or_else(error)?;
        Ok(Arc::new(Self {
            items: AtomicUsize::new(0),
            bytes: AtomicUsize::new(0),
            _memory: memory,
        }))
    }
    pub fn usage(&self) -> (usize, usize) {
        (
            self.items.load(Ordering::Acquire),
            self.bytes.load(Ordering::Acquire),
        )
    }
    fn claim(self: &Arc<Self>, bytes: usize) -> Result<Hold, Error> {
        self.items
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| {
                (n < ITEMS).then_some(n + 1)
            })
            .map_err(|_| error())?;
        if self
            .bytes
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| {
                n.checked_add(bytes).filter(|v| *v <= PAYLOAD)
            })
            .is_err()
        {
            self.items.fetch_sub(1, Ordering::AcqRel);
            return Err(error());
        }
        Ok(Hold {
            pool: self.clone(),
            bytes,
        })
    }
}
impl Drop for Hold {
    fn drop(&mut self) {
        self.pool.bytes.fetch_sub(self.bytes, Ordering::AcqRel);
        self.pool.items.fetch_sub(1, Ordering::AcqRel);
    }
}
pub fn fund(
    payload: usize,
    metadata: usize,
    pool: Option<&Arc<Capacity>>,
) -> Result<Memory, Error> {
    if metadata > METADATA {
        return Err(error());
    }
    if let Some(pool) = pool {
        return pool.claim(payload).map(Memory::Pooled);
    }
    global()
        .take(payload.checked_add(metadata).ok_or_else(error)?)
        .map(Memory::Standalone)
        .ok_or_else(error)
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn slot_and_byte_refusals_rollback_and_drop_returns_capacity() {
        let c = Capacity::new().unwrap();
        let mut holds: Vec<_> = (0..ITEMS).map(|_| fund(0, 1, Some(&c)).unwrap()).collect();
        assert!(fund(1, 1, Some(&c)).is_err());
        assert_eq!(c.usage(), (ITEMS, 0));
        holds.clear();
        assert_eq!(c.usage(), (0, 0));
        let all = fund(PAYLOAD, 1, Some(&c)).unwrap();
        assert!(fund(1, 1, Some(&c)).is_err());
        assert_eq!(c.usage(), (1, PAYLOAD));
        drop(all);
        assert_eq!(c.usage(), (0, 0));
        assert!(fund(0, METADATA + 1, Some(&c)).is_err());
        assert_eq!(c.usage(), (0, 0));
    }
}
