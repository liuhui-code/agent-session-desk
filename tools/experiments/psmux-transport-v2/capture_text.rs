// ASD original implementation, MIT. Bounded JSON construction, not VT storage.
use crate::transport_memory::{global, Lease, Pool};
use std::fmt;
use std::io;
use std::ops::Deref;
use std::sync::atomic::{AtomicUsize, Ordering};
use std::sync::Arc;

// Legacy views used by native clients retain their representation. This is a
// producer memory ceiling, not a change to ASD's 2MiB complete wire record cap.
pub const MAX_LAYOUT: usize = 8 * 1024 * 1024 - 4096;
static HIGH: AtomicUsize = AtomicUsize::new(0);
static REFUSED: AtomicUsize = AtomicUsize::new(0);

struct Buffer {
    text: String,
    _leases: [Option<Lease>; 2],
}
pub struct CaptureText {
    buffer: Buffer,
    pool: Arc<Pool>,
    limit: usize,
    failed: bool,
}
#[derive(Debug)]
struct CaptureLimit;
impl fmt::Display for CaptureLimit {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("terminal capture resource limit")
    }
}
impl std::error::Error for CaptureLimit {}
pub fn is_limit(error: &io::Error) -> bool {
    error.get_ref().is_some_and(|e| e.is::<CaptureLimit>())
}
impl CaptureText {
    // A measured v2 projection gets one prepaid exact buffer. No geometric
    // growth, hidden spare capacity or old/new realloc overlap on this path.
    pub fn exact(bytes: usize) -> Result<Self, ()> {
        if bytes == 0 || bytes > MAX_LAYOUT {
            return Err(());
        }
        let pool = global();
        let memory = pool.take(bytes).ok_or(())?;
        let mut text = String::new();
        text.try_reserve_exact(bytes).map_err(|_| ())?;
        if text.capacity() != bytes {
            return Err(());
        }
        Ok(Self {
            buffer: Buffer {
                text,
                _leases: [Some(memory), None],
            },
            pool,
            limit: bytes,
            failed: false,
        })
    }
    pub fn new() -> Self {
        Self::in_pool(global(), MAX_LAYOUT)
    }
    fn in_pool(pool: Arc<Pool>, limit: usize) -> Self {
        Self {
            buffer: Buffer {
                text: String::new(),
                _leases: [None, None],
            },
            pool,
            limit,
            failed: false,
        }
    }
    pub fn clear(&mut self) {
        self.buffer.text.clear();
        self.failed = false;
    }
    pub fn release(&mut self) {
        *self = Self::in_pool(Arc::clone(&self.pool), self.limit);
    }
    pub fn pop(&mut self) -> Option<char> {
        if self.failed {
            None
        } else {
            self.buffer.text.pop()
        }
    }
    pub fn remaining(&self) -> usize {
        self.limit.saturating_sub(self.len())
    }
    pub fn failed(&self) -> bool {
        self.failed
    }
    pub fn reject_resource(&mut self) {
        self.refuse();
    }
    fn refuse(&mut self) {
        if !self.failed {
            REFUSED.fetch_add(1, Ordering::Relaxed);
        }
        self.failed = true;
    }
    fn append(&mut self, value: &str) -> Result<(), fmt::Error> {
        if self.failed {
            return Err(fmt::Error);
        }
        let Some(size) = self
            .len()
            .checked_add(value.len())
            .filter(|n| *n <= self.limit)
        else {
            self.refuse();
            return Err(fmt::Error);
        };
        if size > self.buffer.text.capacity() {
            let capacity = size
                .max(self.buffer.text.capacity().saturating_mul(2))
                .max(256)
                .min(self.limit);
            let Some(lease) = self.pool.take(capacity) else {
                self.refuse();
                return Err(fmt::Error);
            };
            let mut text = String::new();
            if text.try_reserve_exact(capacity).is_err() {
                self.refuse();
                return Err(fmt::Error);
            }
            let Some(extra) = self.pool.take(text.capacity().saturating_sub(capacity)) else {
                self.refuse();
                return Err(fmt::Error);
            };
            // The old buffer and the new capacity are both leased until the
            // copy finishes. No unaccounted realloc peak or Vec of leases.
            text.push_str(&self.buffer.text);
            self.buffer = Buffer {
                text,
                _leases: [Some(lease), Some(extra)],
            };
            HIGH.fetch_max(self.buffer.text.capacity(), Ordering::Relaxed);
        }
        self.buffer.text.push_str(value);
        Ok(())
    }
    // Existing serializers use infallible push methods. Failure latches and
    // finish rejects the entire capture; a partial prefix is never a frame.
    pub fn push_str(&mut self, value: &str) {
        let _ = self.append(value);
    }
    pub fn push(&mut self, value: char) {
        let mut bytes = [0u8; 4];
        self.push_str(value.encode_utf8(&mut bytes));
    }
    pub fn finish(self) -> io::Result<Self> {
        if self.failed {
            Err(io::Error::new(io::ErrorKind::OutOfMemory, CaptureLimit))
        } else {
            Ok(self)
        }
    }
    pub fn into_shared(self) -> io::Result<crate::transport_memory::SharedText> {
        let value = self.finish()?;
        let Buffer { text, _leases } = value.buffer;
        crate::transport_memory::adopt(&value.pool, text, _leases)
            .ok_or_else(|| io::Error::new(io::ErrorKind::OutOfMemory, CaptureLimit))
    }
}
impl Deref for CaptureText {
    type Target = str;
    fn deref(&self) -> &str {
        &self.buffer.text
    }
}
impl fmt::Write for CaptureText {
    fn write_str(&mut self, value: &str) -> fmt::Result {
        self.append(value)
    }
}
impl fmt::Display for CaptureText {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self)
    }
}
pub fn stats() -> String {
    format!(
        "capture-capacity-high={} capture-limit={} capture-refused={}",
        HIGH.load(Ordering::Relaxed),
        MAX_LAYOUT,
        REFUSED.load(Ordering::Relaxed)
    )
}

#[cfg(test)]
#[path = "capture_text_tests.rs"]
mod tests;
