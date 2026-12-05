// ASD original MIT. Main-thread native copy authority; never restored from a
// parked copy page. Equal coordinates after a change cannot revive an owner.
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Stamp(u64);
pub struct Authority(u64);
impl Authority {
    pub const fn new() -> Self {
        Self(1)
    }
    pub fn changed(&mut self) {
        self.0 = self.0.saturating_add(1);
    }
    pub fn stamp(&self) -> Option<Stamp> {
        (self.0 != u64::MAX).then_some(Stamp(self.0))
    }
    pub fn matches(&self, stamp: Stamp) -> bool {
        self.stamp() == Some(stamp)
    }
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn saturation_never_wraps_or_reauthorizes() {
        let mut v = Authority(u64::MAX - 1);
        let stamp = v.stamp().unwrap();
        v.changed();
        v.changed();
        assert_eq!(v.stamp(), None);
        assert!(!v.matches(stamp));
    }
}
