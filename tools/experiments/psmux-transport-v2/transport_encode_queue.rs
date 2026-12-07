// ASD original MIT. Prepaid fixed FIFO; queued AND active work count as owners.
use crate::transport_memory::{Lease, Pool};
use std::sync::{Arc, Condvar, Mutex};
pub const MAX: usize = crate::reply_flow::MAX_VIEWS;
struct Entry<T> {
    order: u64,
    tag: u64,
    value: T,
}
struct State<T> {
    next: u64,
    active: bool,
    closed: bool,
    queued: [Option<Entry<T>>; MAX],
}
pub struct Queue<T> {
    state: Mutex<State<T>>,
    changed: Condvar,
    _memory: Lease,
}
pub struct Active<'a, T> {
    queue: &'a Queue<T>,
}
impl<T> Queue<T> {
    pub fn new(pool: &Arc<Pool>) -> Option<Arc<Self>> {
        let memory = pool.take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())?;
        Some(Arc::new(Self {
            state: Mutex::new(State {
                next: 0,
                active: false,
                closed: false,
                queued: [const { None }; MAX],
            }),
            changed: Condvar::new(),
            _memory: memory,
        }))
    }
    pub fn push(&self, tag: u64, value: T) -> Result<(), (T, &'static str)> {
        let mut s = self.state.lock().unwrap();
        if s.closed {
            return Err((value, "producer-ended"));
        }
        if s.queued.iter().flatten().count() + usize::from(s.active) >= MAX {
            return Err((value, "resource-limit"));
        }
        let Some(next) = s.next.checked_add(1) else {
            return Err((value, "sequence-exhausted"));
        };
        let slot = s.queued.iter_mut().find(|v| v.is_none()).unwrap();
        *slot = Some(Entry {
            order: next,
            tag,
            value,
        });
        s.next = next;
        self.changed.notify_one();
        Ok(())
    }
    pub fn pop(&self) -> Option<(T, Active<'_, T>)> {
        let mut s = self.state.lock().unwrap();
        loop {
            if s.closed {
                return None;
            }
            if !s.active {
                let next = s
                    .queued
                    .iter()
                    .enumerate()
                    .filter_map(|(i, e)| e.as_ref().map(|e| (i, e.order)))
                    .min_by_key(|(_, order)| *order)
                    .map(|(i, _)| i);
                if let Some(i) = next {
                    s.active = true;
                    let entry = s.queued[i].take().unwrap();
                    return Some((entry.value, Active { queue: self }));
                }
            }
            s = self.changed.wait(s).unwrap();
        }
    }
    pub fn cancel(&self, tag: u64) {
        let retired: [Option<T>; MAX] = {
            let mut s = self.state.lock().unwrap();
            std::array::from_fn(|i| {
                if s.queued[i].as_ref().is_some_and(|e| e.tag == tag) {
                    s.queued[i].take().map(|e| e.value)
                } else {
                    None
                }
            })
        };
        self.changed.notify_all();
        drop(retired); // Never destroy snapshots/callback owners under State.
    }
    pub fn close(&self) {
        let retired: [Option<T>; MAX] = {
            let mut s = self.state.lock().unwrap();
            s.closed = true;
            std::array::from_fn(|i| s.queued[i].take().map(|e| e.value))
        };
        self.changed.notify_all();
        drop(retired);
    }
    pub fn snapshot(&self) -> (bool, usize) {
        let s = self.state.lock().unwrap();
        (s.active, s.queued.iter().flatten().count())
    }
    pub fn closed(&self) -> bool {
        self.state.lock().unwrap().closed
    }
}
impl<T> Drop for Active<'_, T> {
    fn drop(&mut self) {
        self.queue.state.lock().unwrap().active = false;
        self.queue.changed.notify_all();
    }
}
#[cfg(test)]
#[path = "transport_encode_queue_tests.rs"]
mod tests;
