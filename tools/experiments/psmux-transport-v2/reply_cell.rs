// ASD original MIT. A single response cell: no unbounded std channel nodes.
use crate::transport_memory::{Lease, Pool};
use std::sync::{mpsc, Arc, Condvar, Mutex};
use std::time::Duration;

// Fixed-toolchain synchronization envelope; OS RSS remains a separate gate.
pub const SYNC_RESERVE: usize = 512;

struct Value<T> {
    value: Option<T>,
    receiver: bool,
    sender: bool,
}
pub struct Cell<T> {
    value: Mutex<Value<T>>,
    changed: Condvar,
    _memory: Lease,
}
impl<T> Cell<T> {
    pub fn new(pool: &Arc<Pool>) -> Option<Arc<Self>> {
        let memory = pool.take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>() + SYNC_RESERVE)?;
        let value = Mutex::new(Value { value: None, receiver: true, sender: true });
        let changed = Condvar::new();
        // Initialize platform-lazy mutex/condvar storage while quota is held,
        // before publishing the cell. Neither operation has a waiter yet.
        drop(value.lock().ok()?);
        changed.notify_one();
        Some(Arc::new(Self {
            value,
            changed,
            _memory: memory,
        }))
    }
    pub fn closed(&self) -> bool {
        !self.value.lock().unwrap().receiver
    }
    pub fn send(&self, item: T) -> Result<(), ()> {
        let mut value = self.value.lock().unwrap();
        if !value.receiver || value.value.is_some() || !value.sender {
            return Err(());
        }
        value.value = Some(item);
        self.changed.notify_one();
        Ok(())
    }
    pub fn recv(&self) -> Result<T, mpsc::RecvError> {
        let mut value = self.value.lock().unwrap();
        loop {
            if let Some(item) = value.value.take() {
                return Ok(item);
            }
            if !value.sender {
                return Err(mpsc::RecvError);
            }
            value = self.changed.wait(value).unwrap();
        }
    }
    pub fn recv_timeout(&self, timeout: Duration) -> Result<T, mpsc::RecvTimeoutError> {
        let value = self.value.lock().unwrap();
        let (mut value, _) = self
            .changed
            .wait_timeout_while(value, timeout, |v| v.value.is_none() && v.sender)
            .unwrap();
        if let Some(item) = value.value.take() {
            return Ok(item);
        }
        Err(if value.sender {
            mpsc::RecvTimeoutError::Timeout
        } else {
            mpsc::RecvTimeoutError::Disconnected
        })
    }
    pub fn try_recv(&self) -> Result<T, mpsc::TryRecvError> {
        let mut value = self.value.lock().unwrap();
        value.value.take().ok_or(if value.sender {
            mpsc::TryRecvError::Empty
        } else {
            mpsc::TryRecvError::Disconnected
        })
    }
    pub fn close_sender(&self) {
        self.value.lock().unwrap().sender = false;
        self.changed.notify_one();
    }
    pub fn close_receiver(&self) {
        let mut value = self.value.lock().unwrap();
        value.receiver = false;
        value.value = None; // payload destroyed before descriptor credit retires
    }
}
