// ASD original MIT. Complete LF records; never dispatch a truncated command.
use crate::transport_memory::{global, Lease};
use std::io::{self, BufRead};
use std::time::{Duration, Instant};

pub const LIMIT: usize = 64 * 1024;
pub struct Reader {
    bytes: Vec<u8>,
    complete: bool,
    started: Option<Instant>,
    limit: usize,
    _memory: Lease,
}
impl Reader {
    pub fn new() -> Option<Self> {
        Self::bounded(LIMIT)
    }
    pub fn bounded(limit: usize) -> Option<Self> {
        if limit == 0 || limit > 256 * 1024 {
            return None;
        }
        let memory = global().take(limit + std::mem::size_of::<Self>())?;
        let mut bytes = Vec::new();
        bytes.try_reserve_exact(limit).ok()?;
        if bytes.capacity() != limit {
            return None;
        }
        Some(Self {
            bytes,
            complete: false,
            started: None,
            limit,
            _memory: memory,
        })
    }
    pub fn read<'a>(&'a mut self, reader: &mut impl BufRead) -> io::Result<Option<&'a str>> {
        if self.complete {
            self.bytes.clear();
            self.started = None;
            self.complete = false;
        }
        loop {
            self.check_deadline(Instant::now())?;
            // fill_buf is the original socket read; retryable errors leave the
            // paid partial bytes intact, including a split UTF-8 scalar.
            let next = reader.fill_buf()?;
            self.check_deadline(Instant::now())?;
            if next.is_empty() {
                return if self.bytes.is_empty() {
                    Ok(None)
                } else {
                    Err(io::ErrorKind::UnexpectedEof.into())
                };
            }
            self.started.get_or_insert_with(Instant::now);
            let end = next.iter().position(|b| *b == b'\n').map(|n| n + 1);
            let n = end.unwrap_or(next.len());
            if n > self.limit - self.bytes.len() {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidData,
                    "CONTROL record limit",
                ));
            }
            self.bytes.extend_from_slice(&next[..n]);
            reader.consume(n);
            if end.is_some() {
                self.complete = true;
                return std::str::from_utf8(&self.bytes).map(Some).map_err(|_| {
                    io::Error::new(io::ErrorKind::InvalidData, "CONTROL record encoding")
                });
            }
            if self.bytes.len() == self.limit {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidData,
                    "CONTROL record limit",
                ));
            }
        }
    }
    fn check_deadline(&self, now: Instant) -> io::Result<()> {
        if self
            .started
            .is_some_and(|at| now.saturating_duration_since(at) >= Duration::from_secs(30))
        {
            Err(io::Error::new(
                io::ErrorKind::InvalidData,
                "CONTROL record deadline",
            ))
        } else {
            Ok(())
        }
    }
}
#[cfg(test)]
#[path = "control_line_tests.rs"]
mod tests;
