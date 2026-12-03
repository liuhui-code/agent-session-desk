// ASD original implementation, MIT. Never mix terminal failure with snapshots.
use crate::transport_memory::SharedText;
use std::io::{self, Write};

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
        self.terminal = text.starts_with("ASD-VIEW-ERROR ");
        self.pending = Some(text);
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

#[cfg(test)]
#[path = "view_slot_tests.rs"]
mod tests;
