// ASD original implementation, MIT. Retained replies, not PTY/history storage.
use crate::reply_flow::{Wake, RESOURCE_ERROR};
use std::fmt;
use std::ops::Deref;
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::sync::{mpsc, Arc, LazyLock};
use std::time::Duration;

pub const MAX_RETAINED_BYTES: usize = 32 * 1024 * 1024;
pub const MAX_CLIENT_BYTES: usize = MAX_RETAINED_BYTES / crate::reply_flow::MAX_VIEWS;
static GLOBAL: LazyLock<Arc<Bytes>> = LazyLock::new(|| Bytes::new(MAX_RETAINED_BYTES));
static REFUSALS: AtomicUsize = AtomicUsize::new(0);

struct Bytes {
    limit: usize,
    used: AtomicUsize,
    high: AtomicUsize,
    refused: AtomicUsize,
}
impl Bytes {
    fn new(limit: usize) -> Arc<Self> {
        Arc::new(Self {
            limit,
            used: AtomicUsize::new(0),
            high: AtomicUsize::new(0),
            refused: AtomicUsize::new(0),
        })
    }
    fn take(self: &Arc<Self>, size: usize) -> Option<Reservation> {
        match self
            .used
            .fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| {
                n.checked_add(size).filter(|n| *n <= self.limit)
            }) {
            Ok(previous) => {
                self.high.fetch_max(previous + size, Ordering::Relaxed);
                Some(Reservation {
                    bytes: Arc::clone(self),
                    size,
                })
            }
            Err(_) => {
                self.refused.fetch_add(1, Ordering::Relaxed);
                None
            }
        }
    }
}
struct Reservation {
    bytes: Arc<Bytes>,
    size: usize,
}
impl Drop for Reservation {
    fn drop(&mut self) {
        self.bytes.used.fetch_sub(self.size, Ordering::AcqRel);
    }
}
struct Charge {
    _global: Reservation,
    _local: Reservation,
}

#[derive(Clone)]
pub struct Allowance {
    local: Arc<Bytes>,
    global: Arc<Bytes>,
    failed: Arc<AtomicBool>,
}
impl Allowance {
    pub fn new() -> Self {
        Self {
            local: Bytes::new(MAX_CLIENT_BYTES),
            global: Arc::clone(&GLOBAL),
            failed: Arc::new(AtomicBool::new(false)),
        }
    }
    fn take(&self, size: usize) -> Option<Charge> {
        let global = self.global.take(size)?;
        let local = self.local.take(size)?;
        Some(Charge {
            _global: global,
            _local: local,
        })
    }
    pub fn failed(&self) -> bool {
        self.failed.load(Ordering::Acquire)
    }
    #[cfg(test)]
    fn with_limits(local: usize, global: usize) -> Self {
        Self {
            local: Bytes::new(local),
            global: Bytes::new(global),
            failed: Arc::new(AtomicBool::new(false)),
        }
    }
}

enum Text {
    Owned(String),
    Static(&'static str),
}
pub struct Reply {
    text: Text,
    _charge: Option<Charge>,
    failure: bool,
}
impl Reply {
    pub fn failed(&self) -> bool {
        self.failure
    }
}
impl Deref for Reply {
    type Target = str;
    fn deref(&self) -> &str {
        match &self.text {
            Text::Owned(v) => v,
            Text::Static(v) => v,
        }
    }
}
impl fmt::Display for Reply {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self)
    }
}

pub struct Sender {
    sender: mpsc::Sender<Reply>,
    alive: Arc<AtomicBool>,
    sent: AtomicBool,
    allowance: Allowance,
    wake: Option<mpsc::Sender<Wake>>,
}
pub struct Receiver {
    receiver: mpsc::Receiver<Reply>,
    alive: Arc<AtomicBool>,
}
pub fn channel(allowance: Allowance, wake: Option<mpsc::Sender<Wake>>) -> (Sender, Receiver) {
    let (sender, receiver) = mpsc::channel();
    let alive = Arc::new(AtomicBool::new(true));
    (
        Sender {
            sender,
            alive: Arc::clone(&alive),
            sent: AtomicBool::new(false),
            allowance,
            wake,
        },
        Receiver { receiver, alive },
    )
}
impl Sender {
    pub fn closed(&self) -> bool {
        !self.alive.load(Ordering::Acquire)
    }
    // Ok(true) means a retained payload was transferred, never native input acceptance.
    // Ok(false) is the reserved static resource error; no truncated payload is sent.
    pub fn send(&self, text: String) -> Result<bool, ()> {
        if self.closed() || self.sent.swap(true, Ordering::AcqRel) {
            return Err(());
        }
        let charge = text
            .capacity()
            .checked_add(std::mem::size_of::<Reply>())
            .and_then(|n| self.allowance.take(n));
        let reply = if let Some(charge) = charge {
            Reply {
                text: Text::Owned(text),
                _charge: Some(charge),
                failure: false,
            }
        } else {
            REFUSALS.fetch_add(1, Ordering::Relaxed);
            self.allowance.failed.store(true, Ordering::Release);
            Reply {
                text: Text::Static(RESOURCE_ERROR),
                _charge: None,
                failure: true,
            }
        };
        let accepted = !reply.failure;
        self.sender.send(reply).map_err(|_| ())?;
        if let Some(wake) = &self.wake {
            let _ = wake.send(Wake::Frame);
        }
        Ok(accepted)
    }
}
impl Receiver {
    pub fn recv(&self) -> Result<Reply, mpsc::RecvError> {
        self.receiver.recv()
    }
    pub fn recv_timeout(&self, timeout: Duration) -> Result<Reply, mpsc::RecvTimeoutError> {
        self.receiver.recv_timeout(timeout)
    }
    pub fn try_recv(&self) -> Result<Reply, mpsc::TryRecvError> {
        self.receiver.try_recv()
    }
}
impl Drop for Receiver {
    fn drop(&mut self) {
        self.alive.store(false, Ordering::Release);
    }
}
pub fn stats() -> String {
    format!(
        "reply-bytes={} reply-bytes-limit={} reply-bytes-high={} reply-bytes-refused={}",
        GLOBAL.used.load(Ordering::Acquire),
        MAX_RETAINED_BYTES,
        GLOBAL.high.load(Ordering::Relaxed),
        REFUSALS.load(Ordering::Relaxed)
    )
}

#[cfg(test)]
#[path = "reply_payload_tests.rs"]
mod tests;
