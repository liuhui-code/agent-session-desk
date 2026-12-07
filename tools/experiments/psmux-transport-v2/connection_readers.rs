// ASD original MIT. Admit and pay before the original connection thread exists.
use crate::transport_memory::{global, Lease};
use std::sync::atomic::{AtomicUsize, Ordering};
use std::thread::{self, JoinHandle};
pub const CLIENTS: usize = 12; // Four views, queries and legacy CONTROL owners.
const RECORD_MEMORY: usize = 1024 * 1024;
static LIVE: AtomicUsize = AtomicUsize::new(0);
static REFUSED: AtomicUsize = AtomicUsize::new(0);
pub fn stats() -> String {
    format!(
        "connection-readers={} connection-refused={}",
        LIVE.load(Ordering::Acquire),
        REFUSED.load(Ordering::Acquire)
    )
}
struct Worker {
    thread: JoinHandle<()>,
    _memory: Lease,
}
pub struct Readers {
    workers: Vec<Worker>,
    _memory: Lease,
}
impl Readers {
    pub fn new() -> Option<Self> {
        let memory = global().take(CLIENTS * std::mem::size_of::<Worker>() + 1024)?;
        let mut workers = Vec::new();
        workers.try_reserve_exact(CLIENTS).ok()?;
        if workers.capacity() != CLIENTS {
            return None;
        }
        Some(Self {
            workers,
            _memory: memory,
        })
    }
    pub fn reap(&mut self) {
        let mut i = 0;
        while i < self.workers.len() {
            if self.workers[i].thread.is_finished() {
                let Worker { thread, _memory } = self.workers.swap_remove(i);
                let _ = thread.join();
                LIVE.fetch_sub(1, Ordering::AcqRel);
                // Thread returned AND native join completed before payment retires.
                drop(_memory);
            } else {
                i += 1;
            }
        }
    }
    pub fn spawn(&mut self, work: impl FnOnce() + Send + 'static) -> bool {
        self.reap();
        if self.workers.len() >= CLIENTS {
            REFUSED.fetch_add(1, Ordering::Relaxed);
            return false;
        }
        let Some(memory) = global().take(
            crate::transport_worker_memory::READER_STACK
                + RECORD_MEMORY
                + std::mem::size_of::<Worker>(),
        ) else {
            REFUSED.fetch_add(1, Ordering::Relaxed);
            return false;
        };
        let Ok(thread) = thread::Builder::new()
            .name("asd-connection-input".into())
            .stack_size(crate::transport_worker_memory::READER_STACK)
            .spawn(work)
        else {
            REFUSED.fetch_add(1, Ordering::Relaxed);
            return false;
        };
        LIVE.fetch_add(1, Ordering::AcqRel);
        self.workers.push(Worker {
            thread,
            _memory: memory,
        });
        true
    }
}
impl Drop for Readers {
    fn drop(&mut self) {
        // This is the original accept loop's lifetime, normally the backend's
        // whole life. Never detach a still-running reader and release its fee.
        for Worker { thread, _memory } in self.workers.drain(..) {
            let _ = thread.join();
            LIVE.fetch_sub(1, Ordering::AcqRel);
            drop(_memory);
        }
    }
}
// AUTH and the initial legacy command have no partial-command semantics. A
// timeout/EOF without LF rejects the whole record; no prefix reaches Main.
pub fn initial(
    reader: &mut impl std::io::BufRead,
    line: &mut String,
    limit: usize,
) -> std::io::Result<()> {
    use std::io::{BufRead, Read};
    line.clear();
    reader.take(limit as u64 + 1).read_line(line)?;
    if line.len() > limit || !line.ends_with('\n') {
        Err(std::io::Error::new(
            std::io::ErrorKind::InvalidData,
            "connection record limit or boundary",
        ))
    } else {
        Ok(())
    }
}
// PERSISTENT/TARGET and one-shot follow-up records use the same complete LF
// semantics as CONTROL, with room for a 64KiB native payload's hex projection.
// Initial mode/capability queries never allocate this lazy buffer.
pub fn legacy(
    state: &mut Option<crate::control_line::Reader>,
    reader: &mut impl std::io::BufRead,
    line: &mut String,
) -> std::io::Result<usize> {
    if state.is_none() {
        *state = Some(
            crate::control_line::Reader::bounded(256 * 1024)
                .ok_or_else(|| std::io::Error::from(std::io::ErrorKind::OutOfMemory))?,
        );
    }
    line.clear();
    match state.as_mut().unwrap().read(reader)? {
        Some(record) => {
            line.push_str(record);
            Ok(record.len())
        }
        None => Ok(0),
    }
}
#[cfg(test)]
#[path = "connection_readers_tests.rs"]
mod tests;
