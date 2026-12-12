// ASD original implementation, MIT. Capacity leases, not an OS/RSS estimate.
use std::fmt;
use std::ops::Deref;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::{Arc, LazyLock};

pub const LIMIT: usize = 32 * 1024 * 1024;
static GLOBAL: LazyLock<Arc<Pool>> = LazyLock::new(|| Pool::new(LIMIT));
pub fn global() -> Arc<Pool> {
    Arc::clone(&GLOBAL)
}

pub struct Pool {
    limit: usize,
    pub(crate) used: AtomicUsize,
    pub(crate) high: AtomicUsize,
    refused: AtomicUsize,
}
impl Pool {
    pub fn new(limit: usize) -> Arc<Self> {
        Arc::new(Self {
            limit,
            used: AtomicUsize::new(0),
            high: AtomicUsize::new(0),
            refused: AtomicUsize::new(0),
        })
    }
    fn claim(&self, size: usize) -> bool { self.claim_below(size, self.limit) }
    fn claim_below(&self, size: usize, ceiling: usize) -> bool {
        match self
            .used
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| {
                n.checked_add(size).filter(|n| *n <= self.limit.min(ceiling))
            }) {
            Ok(previous) => {
                self.high.fetch_max(previous + size, Ordering::Relaxed);
                true
            }
            Err(_) => {
                self.refused.fetch_add(1, Ordering::Relaxed);
                false
            }
        }
    }
    pub fn take(self: &Arc<Self>, size: usize) -> Option<Lease> {
        self.claim(size).then(|| Lease {
            pool: Arc::clone(self),
            size,
        })
    }
    // Lower-priority producers cannot consume the foreground's headroom.
    // Admission is one atomic claim, not a load/check followed by a full take.
    pub fn take_below(self: &Arc<Self>, size: usize, ceiling: usize) -> Option<Lease> {
        self.claim_below(size, ceiling).then(|| Lease { pool: Arc::clone(self), size })
    }
}
pub struct Lease {
    pool: Arc<Pool>,
    size: usize,
}
impl Lease {
    pub fn bytes(&self) -> usize {
        self.size
    }
    // Transfer existing capacity to its original writer owner; do not release
    // and reclaim while the produced value is still alive.
    pub(crate) fn merge(&mut self, mut other: Lease) -> Result<(), Lease> {
        if !Arc::ptr_eq(&self.pool, &other.pool) { return Err(other); }
        let Some(size) = self.size.checked_add(other.size) else { return Err(other); };
        self.size = size;
        other.size = 0;
        Ok(())
    }
    pub fn grow(&mut self, size: usize) -> bool {
        let Some(next) = self.size.checked_add(size) else {
            return false;
        };
        if !self.pool.claim(size) {
            return false;
        }
        self.size = next;
        true
    }
    // Transfer already paid capacity without a release/reclaim gap. The child
    // stays on the original pool; no new quota or payload allocation is made.
    pub fn split(&mut self, size: usize) -> Option<Self> {
        if size > self.size {
            return None;
        }
        self.size -= size;
        Some(Self {
            pool: Arc::clone(&self.pool),
            size,
        })
    }
    pub fn release(&mut self, size: usize) -> bool {
        if size > self.size {
            return false;
        }
        self.size -= size;
        self.pool.used.fetch_sub(size, Ordering::AcqRel);
        true
    }
}
impl Drop for Lease {
    fn drop(&mut self) {
        self.pool.used.fetch_sub(self.size, Ordering::AcqRel);
    }
}

enum Value {
    Owned(String),
    Static(&'static str),
}
pub struct Text {
    value: Value,
    _leases: [Option<Lease>; 2],
}
pub type SharedText = Arc<Text>;
static RESOURCE: LazyLock<SharedText> = LazyLock::new(|| {
    Arc::new(Text {
        value: Value::Static("ASD-VIEW-ERROR resource-limit"),
        _leases: [None, None],
    })
});
impl Text {
    // Move the unique allocation and every original quote together. Native
    // mode retains them through the real text lifetime, without a reply clone.
    pub fn into_semantic(shared: SharedText) -> Result<(String, [Option<Lease>; 2]), SharedText> {
        if !matches!(&shared.value, Value::Owned(_)) { return Err(shared); }
        let Self { value, _leases } = Arc::try_unwrap(shared)?;
        let Value::Owned(text) = value else { unreachable!() };
        Ok((text, _leases))
    }
    pub fn as_str(&self) -> &str {
        match &self.value {
            Value::Owned(text) => text,
            Value::Static(text) => text,
        }
    }
    // Arc header plus the retained text object; allocator overhead is measured
    // separately. Static failure storage is a single reserved control object.
    pub fn charged_bytes(&self) -> usize {
        match self.value {
            Value::Owned(ref value) => {
                value.capacity() + std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>()
            }
            Value::Static(_) => 0,
        }
    }
}
impl Deref for Text {
    type Target = str;
    fn deref(&self) -> &str {
        self.as_str()
    }
}
impl PartialEq for Text {
    fn eq(&self, other: &Self) -> bool {
        self.as_str() == other.as_str()
    }
}
impl Eq for Text {}
impl PartialEq<str> for Text {
    fn eq(&self, other: &str) -> bool {
        self.as_str() == other
    }
}
impl fmt::Debug for Text {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.debug_struct("TransportText")
            .field("bytes", &self.len())
            .finish()
    }
}
impl fmt::Display for Text {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self)
    }
}
// Never derive Debug on payload holders: structural logging must not expose text.
// Fixed error descriptors are covered by Main's startup reservation and
// warmed before accepting sockets. No payload pool allocation on a failure.
static TERMINAL_RECORDS: LazyLock<[SharedText; 2]> = LazyLock::new(|| [
    Arc::new(Text { value: Value::Static("ASD-VIEW-ERROR reply-timeout"), _leases: [None, None] }),
    Arc::new(Text { value: Value::Static("ASD-VIEW-ERROR reply-ended"), _leases: [None, None] }),
]);
pub fn prepare_failure_records() { LazyLock::force(&TERMINAL_RECORDS); }
pub fn known_failure(text: &str) -> Option<SharedText> {
    match text {
        "ASD-VIEW-ERROR reply-timeout" => Some(TERMINAL_RECORDS[0].clone()),
        "ASD-VIEW-ERROR reply-ended" => Some(TERMINAL_RECORDS[1].clone()),
        _ => None,
    }
}
pub fn resource_error() -> SharedText {
    Arc::clone(&RESOURCE)
}

pub fn copy(text: &str) -> Option<SharedText> {
    copy_in(&global(), text)
}
// Move an already leased encoder buffer into its immutable queue owner.
// The original payload leases survive; only the fixed Arc/Text header grows.
pub(crate) fn adopt(
    pool: &Arc<Pool>,
    text: String,
    mut leases: [Option<Lease>; 2],
) -> Option<SharedText> {
    if leases.iter().flatten().any(|l| !Arc::ptr_eq(&l.pool, pool)) {
        return None;
    }
    let charged: usize = leases.iter().flatten().map(Lease::bytes).sum();
    if charged < text.capacity() {
        return None;
    }
    let need = text
        .capacity()
        .checked_add(std::mem::size_of::<Text>())?
        .checked_add(2 * std::mem::size_of::<usize>())?;
    let extra = need.saturating_sub(charged);
    if extra != 0 {
        if let Some(lease) = leases[0].as_mut() {
            if !lease.grow(extra) {
                return None;
            }
        } else {
            leases[0] = Some(pool.take(extra)?)
        }
    }
    Some(Arc::new(Text {
        value: Value::Owned(text),
        _leases: leases,
    }))
}
// The retained text and Arc header are part of the future reservation.
pub fn text_quote(bytes: usize) -> Option<usize> {
    bytes
        .checked_add(std::mem::size_of::<Text>())?
        .checked_add(2 * std::mem::size_of::<usize>())
}
// The caller must already hold this capacity while building value. Failed
// adoption drops actual data before retiring the original reservation.
pub fn adopt_prepaid(value: String, mut reservation: Lease) -> Option<SharedText> {
    let quote = match text_quote(value.capacity()) {
        Some(n) if n <= reservation.bytes() => n,
        _ => {
            drop(value);
            return None;
        }
    };
    let pool = Arc::clone(&reservation.pool);
    if !reservation.release(reservation.bytes() - quote) {
        drop(value);
        return None;
    }
    adopt(&pool, value, [Some(reservation), None])
}
// Consume an existing same-pool owner without releasing/reacquiring capacity.
// Box<str> gives an exact-length allocation; its String conversion reuses it.
pub fn copy_prepaid(text: &str, reservation: Lease) -> Option<SharedText> {
    let quote = text_quote(text.len())?;
    if reservation.bytes() < quote {
        return None;
    }
    let value = String::from(Box::<str>::from(text));
    if value.capacity() != text.len() {
        return None;
    }
    adopt_prepaid(value, reservation)
}
fn copy_in(pool: &Arc<Pool>, text: &str) -> Option<SharedText> {
    join_in(pool, &[text])
}
pub fn join(parts: &[&str]) -> Option<SharedText> {
    join_in(&global(), parts)
}
fn join_in(pool: &Arc<Pool>, parts: &[&str]) -> Option<SharedText> {
    let size = parts
        .iter()
        .try_fold(0usize, |n, p| n.checked_add(p.len()))?;
    let object = std::mem::size_of::<Text>() + 2 * std::mem::size_of::<usize>();
    let lease = pool.take(size.checked_add(object)?)?; // before allocating
    let mut value = String::new();
    value.try_reserve_exact(size).ok()?;
    let extra = pool.take(value.capacity().saturating_sub(size))?;
    for part in parts {
        value.push_str(part);
    }
    // The allocation moves into the shared owner; there is no shrink-to-box
    // or full-sized temporary copy. Arc clones retain exactly the same lease.
    Some(Arc::new(Text {
        value: Value::Owned(value),
        _leases: [Some(lease), Some(extra)],
    }))
}

pub fn stats() -> String {
    format!("ASD-MEMORY-WORK 1 transport-bytes={} transport-limit={} transport-high={} transport-refused={}",
        GLOBAL.used.load(Ordering::Acquire), LIMIT,
        GLOBAL.high.load(Ordering::Relaxed), GLOBAL.refused.load(Ordering::Relaxed)) + " " + &crate::transport_io_observation::stats()
}

#[cfg(test)]
#[path = "transport_memory_unit.rs"]
pub(crate) mod tests;
