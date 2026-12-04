// ASD original MIT. Event credit is held through actual send AND consumption.
use crate::event_payload::{self, Intent};
use crate::transport_scope::Scope;
use crate::wire_record::Error;
use std::time::{Duration, Instant};

fn error(reason: &'static str) -> Error {
    Error::new("event", reason, 0, 0)
}
struct Slot {
    item: Intent,
    seq: u64,
    bytes: usize,
    sending: bool,
    written: bool,
    until: Option<Instant>,
}
pub struct Slots {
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
    pub fn push(&mut self, item: Intent, scope: Scope) -> Result<(), Error> {
        let seq = self
            .last
            .checked_add(1)
            .ok_or_else(|| error("sequence-exhausted"))?;
        let bytes = event_payload::encoded_len(&item, seq, scope)?;
        if self.count == 64 || self.bytes + bytes > 256 * 1024 {
            return Err(error("capacity"));
        }
        self.slots[(self.head + self.count) % 64] = Some(Slot {
            item,
            seq,
            bytes,
            sending: false,
            written: false,
            until: None,
        });
        self.last = seq;
        self.count += 1;
        self.bytes += bytes;
        Ok(())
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
