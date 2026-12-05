// ASD original MIT. Event credit is held through actual send AND consumption.
use crate::event_payload::{self, Intent};
use crate::transport_memory::{global, text_quote, Lease};
use crate::transport_scope::Scope;
use crate::wire_record::Error;
use std::sync::{
    atomic::{AtomicBool, Ordering},
    Arc,
};
use std::time::{Duration, Instant};

fn error(reason: &'static str) -> Error {
    Error::new("event", reason, 0, 0)
}
struct Slot {
    encoding_taken: bool,
    prepaid: Option<Lease>,
    item: Intent,
    seq: u64,
    bytes: usize,
    sending: bool,
    written: bool,
    until: Option<Instant>,
}
struct FutureCell {
    gesture: u64,
    active: AtomicBool,
    _memory: Lease,
}
struct Future {
    cell: Arc<FutureCell>,
    bytes: usize,
}
// Opaque, non-clone ownership. Drop never locks State: cancellation is safe
// even when its parent native request retires under the original State mutex.
#[must_use = "hold the future owner until the real release or cancellation"]
pub struct FuturePermit {
    cell: Arc<FutureCell>,
}
impl FuturePermit {
    pub fn gesture(&self) -> u64 {
        self.cell.gesture
    }
}
impl Drop for FuturePermit {
    fn drop(&mut self) {
        self.cell.active.store(false, Ordering::Release);
    }
}
pub struct Slots {
    future: Option<Future>,
    slots: [Option<Slot>; 64],
    head: usize,
    count: usize,
    bytes: usize,
    last: u64,
    admitted: u64,
    received: u64,
    consumed: u64,
}
impl Slots {
    pub fn new() -> Self {
        Self {
            future: None,
            slots: std::array::from_fn(|_| None),
            head: 0,
            count: 0,
            bytes: 0,
            last: 0,
            admitted: 0,
            received: 0,
            consumed: 0,
        }
    }
    // One future copy yank per binding, charged against the original 64/256KiB.
    // No delivery ID or event is created until a real originating release.
    fn clean_future(&mut self) {
        if self
            .future
            .as_ref()
            .is_some_and(|f| !f.cell.active.load(Ordering::Acquire))
        {
            self.future = None;
        }
    }
    pub fn reserve_future(&mut self, gesture: u64, bytes: usize) -> Result<FuturePermit, Error> {
        self.clean_future();
        if gesture == 0
            || bytes == 0
            || bytes > crate::wire_record::MAX_ACTION
            || self.future.is_some()
        {
            return Err(error("future-state"));
        }
        if self.count == 64 || self.bytes.checked_add(bytes).is_none_or(|n| n > 256 * 1024) {
            return Err(error("capacity"));
        }
        let memory = global()
            .take(std::mem::size_of::<FutureCell>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| error("resource-limit"))?;
        let cell = Arc::new(FutureCell {
            gesture,
            active: AtomicBool::new(true),
            _memory: memory,
        });
        self.future = Some(Future {
            cell: cell.clone(),
            bytes,
        });
        Ok(FuturePermit { cell })
    }
    pub fn cancel_future(&mut self, permit: &FuturePermit) -> Result<(), Error> {
        if !self
            .future
            .as_ref()
            .is_some_and(|f| Arc::ptr_eq(&f.cell, &permit.cell))
        {
            return Err(error("future-state"));
        }
        permit.cell.active.store(false, Ordering::Release);
        self.future = None;
        Ok(())
    }
    pub fn push(&mut self, item: Intent, scope: Scope) -> Result<(), Error> {
        self.push_with(item, scope, None)
    }
    pub fn push_reserved(
        &mut self,
        permit: &mut FuturePermit,
        item: Intent,
        scope: Scope,
        frame: Lease,
    ) -> Result<(), Error> {
        if !item
            .origin
            .is_some_and(|(b, r)| b == scope.binding.bytes() && r > permit.gesture())
        {
            return Err(error("future-state"));
        }
        self.push_with(item, scope, Some((permit, frame)))
    }
    fn push_with(
        &mut self,
        item: Intent,
        scope: Scope,
        reserved: Option<(&mut FuturePermit, Lease)>,
    ) -> Result<(), Error> {
        self.clean_future();
        let seq = self
            .last
            .checked_add(1)
            .ok_or_else(|| error("sequence-exhausted"))?;
        let bytes = event_payload::encoded_len(&item, seq, scope)?;
        if let Some((permit, frame)) = &reserved {
            if !self.future.as_ref().is_some_and(|f| {
                Arc::ptr_eq(&f.cell, &permit.cell)
                    && f.cell.active.load(Ordering::Acquire)
                    && bytes <= f.bytes
            }) {
                return Err(error("future-state"));
            }
            if text_quote(bytes).is_none_or(|n| frame.bytes() < n) {
                return Err(error("resource-limit"));
            }
        }
        let remaining = if reserved.is_some() {
            None
        } else {
            self.future.as_ref()
        };
        if self.count + usize::from(remaining.is_some()) >= 64
            || self
                .bytes
                .checked_add(bytes)
                .and_then(|n| n.checked_add(remaining.as_ref().map_or(0, |f| f.bytes)))
                .is_none_or(|n| n > 256 * 1024)
        {
            return Err(error("capacity"));
        }
        let prepaid = reserved.map(|(permit, frame)| {
            permit.cell.active.store(false, Ordering::Release);
            self.future = None;
            frame
        });
        self.slots[(self.head + self.count) % 64] = Some(Slot {
            item,
            seq,
            bytes,
            sending: false,
            written: false,
            until: None,
            encoding_taken: false,
            prepaid,
        });
        self.last = seq;
        self.count += 1;
        self.bytes += bytes;
        Ok(())
    }
    // Called once by the original writer after next(), before encoding. The
    // returned owner remains paid through that writer's actual I/O completion.
    pub fn take_encoding_memory(&mut self, seq: u64) -> Result<Option<Lease>, Error> {
        let s = self
            .slots
            .iter_mut()
            .flatten()
            .find(|s| s.seq == seq)
            .ok_or_else(|| error("ack-order"))?;
        if !s.sending || s.encoding_taken {
            return Err(error("ack-order"));
        }
        s.encoding_taken = true;
        Ok(s.prepaid.take())
    }
    pub fn next(&mut self) -> Option<(u64, Intent)> {
        for i in 0..self.count {
            let s = self.slots[(self.head + i) % 64].as_mut().unwrap();
            if !s.sending {
                s.sending = true;
                return Some((s.seq, s.item.clone()));
            }
        }
        None
    }
    pub fn has_queued(&self) -> bool {
        self.slots.iter().flatten().any(|s| !s.sending)
    }
    pub fn last_admitted(&mut self, seq: u64) -> Result<(), Error> {
        if self.admitted.checked_add(1) != Some(seq) || seq > self.last {
            return Err(error("ack-order"));
        }
        self.admitted = seq;
        Ok(())
    }
    pub fn written(&mut self, seq: u64) -> Result<(), Error> {
        let s = self
            .slots
            .iter_mut()
            .flatten()
            .find(|s| s.seq == seq)
            .ok_or_else(|| error("ack-order"))?;
        s.written = true;
        if seq > self.received {
            s.until = Some(Instant::now() + Duration::from_secs(5));
        }
        self.retire();
        Ok(())
    }
    pub fn received(&mut self, seq: u64) -> Result<(), Error> {
        if seq == 0 || seq > self.admitted {
            return Err(error("ack-order"));
        }
        self.received = self.received.max(seq);
        for s in self.slots.iter_mut().flatten() {
            if s.seq <= seq {
                s.until = None;
            }
        }
        Ok(())
    }
    pub fn consumed(&mut self, seq: u64) -> Result<(), Error> {
        if seq == 0 || seq > self.received {
            return Err(error("ack-order"));
        }
        self.consumed = self.consumed.max(seq);
        self.retire();
        Ok(())
    }
    fn retire(&mut self) {
        while self.count > 0 {
            let s = self.slots[self.head].as_ref().unwrap();
            if !s.written || s.seq > self.consumed {
                break;
            }
            self.bytes -= s.bytes;
            self.slots[self.head] = None;
            self.head = (self.head + 1) % 64;
            self.count -= 1;
        }
    }
    pub fn deadline(&self) -> Option<Instant> {
        self.slots.iter().flatten().filter_map(|s| s.until).min()
    }
}

#[cfg(test)]
#[path = "event_future_tests.rs"]
mod tests;
