// ASD original MIT. Paid, loss-intolerant legacy CONTROL notifications.
use crate::capture_text::CaptureText;
use crate::control_output::Notification;
use crate::reply_flow::{Gate, Permit};
use crate::transport_memory::{global, Lease, Pool};
use crate::types::ControlNotification;
use std::fmt::{self, Write};
use std::net::{Shutdown, TcpStream};
use std::sync::{
    atomic::{AtomicBool, AtomicUsize, Ordering},
    mpsc, Arc, LazyLock,
};
use std::time::Duration;

pub const ITEMS: usize = 64;
pub const BYTES: usize = 1024 * 1024;
pub const RECORD: usize = 256 * 1024;
static CLIENTS: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(4));
static REFUSED: [AtomicUsize; 4] = [const { AtomicUsize::new(0) }; 4];
#[derive(Clone, Copy)]
enum Failure {
    Record = 0,
    Bytes = 1,
    Shared = 2,
    Items = 3,
}
pub fn stats() -> String {
    format!("control-notify-record={} control-notify-bytes={} control-notify-shared={} control-notify-items={}",
 REFUSED[0].load(Ordering::Acquire),REFUSED[1].load(Ordering::Acquire),REFUSED[2].load(Ordering::Acquire),REFUSED[3].load(Ordering::Acquire))
}
struct State {
    closed: AtomicBool,
    bytes: Arc<Pool>,
    socket: Option<TcpStream>,
    _client: Permit,
    _memory: Lease,
}
impl State {
    fn close(&self) -> bool {
        if !self.closed.swap(true, Ordering::AcqRel) {
            if let Some(socket) = &self.socket {
                let _ = socket.shutdown(Shutdown::Both);
            }
            true
        } else {
            false
        }
    }
}
#[derive(Clone)]
pub struct Sender {
    tx: mpsc::SyncSender<Envelope>,
    state: Arc<State>,
}
pub struct Receiver {
    rx: mpsc::Receiver<Envelope>,
    state: Arc<State>,
}
pub struct Envelope {
    pub text: CaptureText,
    pub exit: bool,
    _bytes: Lease,
    _owner: Arc<State>,
}
struct Measure(usize);
impl Write for Measure {
    fn write_str(&mut self, s: &str) -> fmt::Result {
        self.0 = self
            .0
            .checked_add(s.len())
            .filter(|n| *n <= RECORD)
            .ok_or(fmt::Error)?;
        Ok(())
    }
}
pub fn channel(socket: Option<TcpStream>) -> Option<(Sender, Receiver)> {
    let client = CLIENTS.enter()?;
    // Fixed channel/Arc bookkeeping, every descriptor and original writer's
    // requested stack plus the admitted connection reader. Remains paid through join and late Main deregistration.
    let memory = global().take(
        crate::transport_worker_memory::READER_STACK
            + crate::transport_worker_memory::WRITER_STACK
            + ITEMS * (std::mem::size_of::<Envelope>() + 64)
            + 4096,
    )?;
    let state = Arc::new(State {
        closed: AtomicBool::new(false),
        bytes: Pool::new(BYTES),
        socket,
        _client: client,
        _memory: memory,
    });
    let (tx, rx) = mpsc::sync_channel(ITEMS);
    Some((
        Sender {
            tx,
            state: state.clone(),
        },
        Receiver { rx, state },
    ))
}
impl Sender {
    pub fn close(&self) {
        self.state.close();
    }
    pub fn closed(&self) -> bool {
        self.state.closed.load(Ordering::Acquire)
    }
    pub fn try_send(&self, notif: &ControlNotification) -> Result<(), ()> {
        self.enqueue(
            Notification(notif),
            matches!(notif, ControlNotification::Exit { .. }),
        )
    }
    pub fn try_output(&self, pane: usize, age: Option<u64>, data: &str) -> Result<(), ()> {
        self.enqueue(crate::control_output::Output { pane, age, data }, false)
    }
    fn enqueue(&self, value: impl fmt::Display, exit: bool) -> Result<(), ()> {
        if self.closed() {
            return Err(());
        }
        let result = (|| {
            let mut size = Measure(0);
            write!(&mut size, "{}\n", value).map_err(|_| Failure::Record)?;
            let bytes = self.state.bytes.take(size.0).ok_or(Failure::Bytes)?;
            let mut text = CaptureText::exact(size.0).map_err(|_| Failure::Shared)?;
            write!(&mut text, "{}\n", value).map_err(|_| Failure::Shared)?;
            if text.failed() || text.len() != size.0 {
                return Err(Failure::Shared);
            }
            self.tx
                .try_send(Envelope {
                    text,
                    exit,
                    _bytes: bytes,
                    _owner: self.state.clone(),
                })
                .map_err(|_| Failure::Items)
        })();
        match result {
            Ok(()) => Ok(()),
            Err(failure) => {
                if self.state.close() {
                    REFUSED[failure as usize].fetch_add(1, Ordering::AcqRel);
                }
                Err(())
            }
        }
    }
}
impl Receiver {
    pub fn recv(&self) -> Result<Envelope, ()> {
        loop {
            if self.state.closed.load(Ordering::Acquire) {
                return Err(());
            }
            match self.rx.recv_timeout(Duration::from_millis(100)) {
                Ok(item) => return Ok(item),
                Err(mpsc::RecvTimeoutError::Timeout) => {}
                Err(_) => return Err(()),
            }
        }
    }
    #[cfg(test)]
    pub fn try_recv(&self) -> Result<Envelope, ()> {
        if self.state.closed.load(Ordering::Acquire) {
            return Err(());
        }
        self.rx.try_recv().map_err(|_| ())
    }
}
#[cfg(test)]
#[path = "control_queue_tests.rs"]
mod tests;

impl Drop for Receiver {
    fn drop(&mut self) {
        self.state.close();
    }
}
