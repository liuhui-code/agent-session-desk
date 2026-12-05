// ASD original MIT. Four ordinary Main owners; protected gestures never borrow
// from, or lend their slots to, that pool. No new executor or heap-backed gate.
use crate::reply_flow::{Gate, Permit};
use std::sync::{
    atomic::{AtomicUsize, Ordering},
    Arc, LazyLock,
};
static ORDINARY: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(4));
pub const MAX_RELEASES: usize = crate::reply_flow::MAX_VIEWS * 2;
static RELEASES: AtomicUsize = AtomicUsize::new(0);
pub struct ReleasePermit {
    _private: (),
}
pub enum MainPermit {
    Ordinary(Permit),
    Release(ReleasePermit),
}
pub fn ordinary() -> Option<Permit> {
    ORDINARY.enter()
}
pub fn release() -> Option<ReleasePermit> {
    RELEASES
        .fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| {
            (n < MAX_RELEASES).then_some(n + 1)
        })
        .ok()
        .map(|_| ReleasePermit { _private: () })
}
impl Drop for ReleasePermit {
    fn drop(&mut self) {
        RELEASES.fetch_sub(1, Ordering::AcqRel);
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn ordinary_saturation_does_not_spend_or_prevent_protected_admission() {
        let ordinary_slots: Vec<_> = (0..4).map(|_| ordinary().unwrap()).collect();
        assert!(ordinary().is_none());
        let mut protected: Vec<_> = (0..MAX_RELEASES).map(|_| release().unwrap()).collect();
        assert!(release().is_none());
        assert!(ordinary().is_none());
        drop(protected.pop());
        assert!(release().is_some());
        drop(protected);
        drop(ordinary_slots);
        assert!(ordinary().is_some());
        assert!(release().is_some());
    }
}
