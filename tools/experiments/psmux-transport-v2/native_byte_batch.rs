// ASD original MIT. Only unclaimed adjacent byte items may be appended.
// The worker seals by taking the payload before any native call/lock wait.
use crate::native_payload::{State, Tracked};
use crate::transport_memory::{global, Lease};
use std::sync::{atomic::Ordering, Arc, Mutex};
pub const PRODUCER_MEMORY: usize = 128;
pub struct Batch {
    data: Mutex<Option<Box<Tracked<Vec<u8>>>>>,
    _memory: Lease,
}
impl Batch {
    pub fn new(value: Box<Tracked<Vec<u8>>>) -> Result<Arc<Self>, Box<Tracked<Vec<u8>>>> {
        let Some(memory) = global().take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>()) else {
            return Err(value);
        };
        Ok(Arc::new(Self { data: Mutex::new(Some(value)), _memory: memory }))
    }
    pub fn append(&self, value: Box<Tracked<Vec<u8>>>) -> Result<(), Box<Tracked<Vec<u8>>>> {
        // Main never waits for the native worker, even at this short boundary.
        if let Ok(mut slot) = self.data.try_lock() {
            if slot.as_mut().is_some_and(|first| first.append(&value)) { return Ok(()); }
        }
        Err(value)
    }
    pub fn take(&self) -> Option<Box<Tracked<Vec<u8>>>> {
        self.data.lock().unwrap_or_else(std::sync::PoisonError::into_inner).take()
    }
}
pub struct Exit(pub Arc<State>);
impl Drop for Exit {
    fn drop(&mut self) { self.0.store(true, Ordering::Release); }
}
