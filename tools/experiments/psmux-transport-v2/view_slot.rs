// ASD original implementation, MIT. Never mix terminal failure with snapshots.
use crate::transport_memory::SharedText;
use std::io::{self, Write};

// v1 writer appends LF; the whole reserved refusal remains within 8 KiB.
pub const MAX_REFUSAL: usize = 8 * 1024 - 1;

pub fn is_terminal(text: &str) -> bool {
    text.starts_with("ASD-VIEW-ERROR ")
}

// Only bounded, single-line source-controlled refusal records may occupy the
// reserved terminal slot. Never copy a malformed multi-megabyte "error" first.
pub fn refusal(text: &str) -> SharedText {
    if text.len() > MAX_REFUSAL || text.bytes().any(|b| b < 0x20) || !is_terminal(text) {
        return crate::transport_memory::resource_error();
    }
    if let Some(record) = crate::transport_memory::known_failure(text) { return record; }
    if text == crate::reply_flow::RESOURCE_ERROR {
        crate::transport_memory::resource_error()
    } else {
        crate::transport_memory::copy(text).unwrap_or_else(crate::transport_memory::resource_error)
    }
}

#[derive(Default)]
pub struct Slot {
    pending: Option<SharedText>,
    terminal: bool,
}

impl Slot {
    pub fn new() -> Self {
        Self::default()
    }
    pub fn failed(&self) -> bool {
        self.terminal
    }
    // Called only with source-controlled records, not unparsed PTY text. Real
    // snapshots are JSON; a visible string inside that JSON cannot seal a slot.
    // Return whether the sole writer needs an empty-to-full wake.
    pub fn offer(&mut self, text: SharedText) -> bool {
        if self.terminal {
            return false;
        }
        let wake = self.pending.is_none();
        self.terminal = is_terminal(&text);
        self.pending = Some(
            if self.terminal && (text.len() > MAX_REFUSAL || text.bytes().any(|b| b < 0x20)) {
                crate::transport_memory::resource_error()
            } else {
                text
            },
        );
        wake
    }
    pub fn take(&mut self) -> Option<Delivery> {
        self.pending.take().map(|text| Delivery {
            text,
            terminal: self.terminal,
        })
    }
    pub fn take_terminal(&mut self) -> Option<Delivery> {
        if self.terminal {
            self.take()
        } else {
            None
        }
    }
}

// Taken out of the lock before I/O. No copy, replay, or lock held by the writer.
pub struct Delivery {
    text: SharedText,
    terminal: bool,
}
impl Delivery {
    pub fn as_str(&self) -> &str {
        &self.text
    }
    // true means keep the connection; false means this complete line was its
    // terminal record. Any partial write failure also closes, without a fake LF.
    pub fn write(self, writer: &mut impl Write) -> io::Result<bool> {
        crate::reply_line::line(writer, &self.text)?;
        Ok(!self.terminal)
    }
}

// At complete-record boundaries, give an already latched refusal priority over
// directives/replies. A concurrent refusal during an OS write waits for that
// write to finish or time out; this cannot preempt an in-flight native write.
pub fn finish_if_failed(
    slot: &std::sync::Mutex<Slot>,
    writer: &mut impl Write,
) -> io::Result<bool> {
    let (failed, delivery) = {
        let mut slot = slot.lock().map_err(|_| io::ErrorKind::InvalidData)?;
        (slot.failed(), slot.take_terminal())
    };
    if let Some(delivery) = delivery {
        delivery.write(writer)?;
    }
    Ok(failed)
}

// All writer-generated terminations join the same first-reason latch. The
// producer can have sealed it first; do not overwrite that earlier record.
pub fn reject(
    slot: &std::sync::Mutex<Slot>,
    writer: &mut impl Write,
    record: &str,
) -> io::Result<()> {
    {
        let mut slot = slot.lock().map_err(|_| io::ErrorKind::InvalidData)?;
        if !slot.failed() {
            slot.offer(refusal(record));
        }
    }
    finish_if_failed(slot, writer).map(|_| ())
}

#[cfg(test)]
#[path = "view_slot_tests.rs"]
mod tests;
