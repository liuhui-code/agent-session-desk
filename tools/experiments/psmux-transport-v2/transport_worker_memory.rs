// ASD original MIT. Requested native worker stacks are transport capacity,
// distinct from measured committed RSS and OS thread/socket bookkeeping.
use crate::transport_memory::{Lease, Pool};
use std::sync::Arc;

pub const READER_STACK: usize = 2 * 1024 * 1024;
pub const WATCH_STACK: usize = 256 * 1024;
pub const WRITER_STACK: usize = 512 * 1024;

pub fn reserve(pool: &Arc<Pool>) -> Option<(Lease, Lease)> {
    let watch = pool.take(WATCH_STACK)?;
    let writer = pool.take(WRITER_STACK)?;
    Some((watch, writer))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn admission_is_atomic_and_each_stack_remains_until_its_worker_returns() {
        let pool = Pool::new(WATCH_STACK + WRITER_STACK);
        let other = pool.take(1).unwrap();
        assert!(reserve(&pool).is_none());
        assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), 1);
        drop(other);
        let (watch, writer) = reserve(&pool).unwrap();
        assert!(pool.take(1).is_none());
        drop(watch);
        assert_eq!(
            pool.used.load(std::sync::atomic::Ordering::Acquire),
            WRITER_STACK
        );
        drop(writer);
        assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire), 0);
    }
}
