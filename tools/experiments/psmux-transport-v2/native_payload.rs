// ASD original MIT. Native queued/in-flight payload ownership, not wire credit.
use crate::delivery_ledger::{Stage, Tracker};
use crate::transport_memory::{global, Lease};
use std::io::ErrorKind;
use std::ops::Deref;
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::sync::{Arc, Mutex};

pub const MAX_BYTES: usize = 256 * 1024;
pub const MAX_ITEMS: usize = 64;
pub const MAX_CHUNK: usize = 64 * 1024;

// Reuses the native queue's existing shared close flag allocation. The fixed
// counters belong to the writer, not a replaceable delivery-tracking scope.
pub struct State {
    closed: AtomicBool,
    bytes: AtomicUsize,
    items: AtomicUsize,
    failure: Mutex<Option<(Stage, ErrorKind)>>,
}
impl State {
    pub fn new() -> Self {
        Self {
            closed: AtomicBool::new(false),
            bytes: AtomicUsize::new(0),
            items: AtomicUsize::new(0),
            failure: Mutex::new(None),
        }
    }
    fn bytes(&self, n: usize) -> bool {
        self.bytes
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |old| {
                old.checked_add(n).filter(|new| *new <= MAX_BYTES)
            })
            .is_ok()
    }
    fn slot(&self) -> bool {
        self.items
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |old| {
                (old < MAX_ITEMS).then_some(old + 1)
            })
            .is_ok()
    }
    pub fn inherit_failure(&self, tracker: &Tracker) {
        if let Some((stage, kind)) = *self
            .failure
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
        {
            tracker.failed(stage, kind);
        }
    }
    pub fn native_failure(&self) -> Option<(Stage, ErrorKind)> {
        *self
            .failure
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner)
    }
    pub fn fail_native(&self, tracker: Option<&Arc<Tracker>>, stage: Stage, kind: ErrorKind) {
        let mut prior = self
            .failure
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner);
        let (stage, kind) = *prior.get_or_insert((stage, kind));
        if let Some(tracker) = tracker {
            tracker.failed(stage, kind)
        }
    }
    pub fn refuse(&self, tracker: &Tracker) -> (Stage, ErrorKind) {
        // Serialize publication with native errors. A new scope's admission
        // failure cannot mask a native failure already known to this writer.
        let prior = self
            .failure
            .lock()
            .unwrap_or_else(std::sync::PoisonError::into_inner);
        let (stage, kind) = prior.unwrap_or((Stage::QueueAdmission, ErrorKind::WouldBlock));
        tracker.failed(stage, kind);
        (stage, kind)
    }
}
impl Deref for State {
    type Target = AtomicBool;
    fn deref(&self) -> &AtomicBool {
        &self.closed
    }
}
pub struct Hold {
    state: Arc<State>,
    bytes: usize,
    memory: Lease,
    workspace: Option<Arc<Lease>>,
}
impl Hold {
    pub fn new(state: &Arc<State>, bytes: usize, metadata: usize) -> Option<Self> {
        let cost = bytes.checked_add(metadata)?;
        if !state.bytes(bytes) {
            return None;
        }
        if !state.slot() {
            state.bytes.fetch_sub(bytes, Ordering::AcqRel);
            return None;
        }
        let memory = match global().take(cost) {
            Some(memory) => memory,
            None => {
                state.items.fetch_sub(1, Ordering::AcqRel);
                state.bytes.fetch_sub(bytes, Ordering::AcqRel);
                return None;
            }
        };
        Some(Self {
            state: state.clone(),
            bytes,
            memory,
            workspace: None,
        })
    }
    pub fn retain_workspace(&mut self, workspace: Arc<Lease>) {
        self.workspace = Some(workspace);
    }
    fn grow(&mut self, bytes: usize) -> bool {
        if !self.state.bytes(bytes) {
            return false;
        }
        if !self.memory.grow(bytes) {
            self.state.bytes.fetch_sub(bytes, Ordering::AcqRel);
            return false;
        }
        self.bytes += bytes;
        true
    }
    fn release(&mut self, bytes: usize) {
        assert!(bytes <= self.bytes);
        self.bytes -= bytes;
        self.state.bytes.fetch_sub(bytes, Ordering::AcqRel);
        assert!(self.memory.release(bytes));
    }
}
impl Drop for Hold {
    fn drop(&mut self) {
        self.state.bytes.fetch_sub(self.bytes, Ordering::AcqRel);
        self.state.items.fetch_sub(1, Ordering::AcqRel);
    }
}
pub struct Tracked<T> {
    // Destroy native data before returning capacity, including on refusal.
    value: T,
    hold: Hold,
}
impl<T> Tracked<T> {
    pub fn reserved_value(hold: Hold, value: T, capacity: usize) -> Result<Box<Self>, T> {
        if capacity > hold.bytes {
            return Err(value);
        }
        Ok(Box::new(Self { value, hold }))
    }
    pub fn adopt(state: &Arc<State>, value: T, capacity: usize) -> Result<Box<Self>, T> {
        match Hold::new(state, capacity, std::mem::size_of::<Self>()) {
            Some(hold) => Ok(Box::new(Self { value, hold })),
            None => Err(value),
        }
    }
    pub fn into_parts(self: Box<Self>) -> (T, Hold) {
        let Self { value, hold } = *self;
        (value, hold)
    }
}
impl Tracked<Vec<u8>> {
    pub fn append(&mut self, more: &Self) -> bool {
        Self::merge_into(&mut self.value, &mut self.hold, more)
    }
    pub fn reserved(hold: Hold, bytes: &[u8]) -> Option<Box<Self>> {
        if bytes.len() > hold.bytes || bytes.len() > MAX_CHUNK {
            return None;
        }
        let mut value = Vec::with_capacity(bytes.len());
        if value.capacity() != bytes.len() {
            return None;
        }
        value.extend_from_slice(bytes);
        Some(Box::new(Self { value, hold }))
    }
    pub fn copy(state: &Arc<State>, bytes: &[u8]) -> Option<Box<Self>> {
        if bytes.len() > MAX_CHUNK {
            return None;
        }
        let hold = Hold::new(state, bytes.len(), std::mem::size_of::<Self>())?;
        let mut value = Vec::with_capacity(bytes.len());
        // Count the requested Vec capacity, not allocator/RSS rounding. A
        // changed container policy must refuse, never publish an unpaid Vec.
        if value.capacity() != bytes.len() {
            return None;
        }
        value.extend_from_slice(bytes);
        Some(Box::new(Self { value, hold }))
    }
    pub fn merge_into(value: &mut Vec<u8>, hold: &mut Hold, more: &Self) -> bool {
        if !Arc::ptr_eq(&hold.state, &more.hold.state) {
            return false;
        }
        let Some(size) = value.len().checked_add(more.value.len()) else {
            return false;
        };
        if size > MAX_CHUNK { return false; }
        if size <= value.capacity() {
            value.extend_from_slice(&more.value);
            return true;
        }
        let capacity = size.max(value.capacity().saturating_mul(2)).min(MAX_CHUNK);
        if !hold.grow(capacity) {
            return false;
        }
        // Old + replacement + source remain paid until each is destroyed.
        let mut replacement = Vec::with_capacity(capacity);
        if replacement.capacity() != capacity {
            drop(replacement);
            hold.release(capacity);
            return false;
        }
        replacement.extend_from_slice(value);
        replacement.extend_from_slice(&more.value);
        let old = std::mem::replace(value, replacement);
        let capacity = old.capacity();
        drop(old);
        hold.release(capacity);
        true
    }
}

#[cfg(test)]
#[path = "native_payload_tests.rs"]
mod tests;

#[cfg(test)]
#[path = "native_payload_contract_tests.rs"]
mod contract_tests;
