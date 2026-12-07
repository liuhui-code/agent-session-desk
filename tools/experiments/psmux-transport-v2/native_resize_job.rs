// ASD original MIT. Resize runs on the pane's ORIGINAL writer FIFO. No worker
// replacement, second PTY or successful receipt before physical completion.
use crate::native_payload::{Hold, State as Owner};
use crate::reply_flow::{Gate, Permit};
use crate::transport_memory::{global, Lease};
use crate::types::Pane;
use crate::wire_record::Error;
use portable_pty::{PtySize, ResizeHandle};
use std::sync::{atomic::Ordering, Arc, LazyLock, Mutex, Weak};
use std::time::Instant;
const MAX_HANDLES: usize = 16;
static HANDLES: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(MAX_HANDLES));
type Parser = Arc<Mutex<vt100::Parser>>;
pub fn storage_bytes() -> usize { std::mem::size_of::<Gate>() + 2 * std::mem::size_of::<usize>() }
#[derive(Clone, Copy)]
pub struct Facts { pub size: PtySize, pub offset: Option<usize> }
struct Progress { native: Option<Result<Facts, ()>>, applied: Option<Result<(), ()>>, next: Option<PtySize> }
struct State {
    owner: Weak<Owner>,
    terms: [Option<Weak<Mutex<vt100::Parser>>>; 2],
    progress: Mutex<Progress>,
    _memory: Lease,
}
#[derive(Clone)]
pub struct Ticket(Arc<State>);
pub struct Job {
    handle: Box<dyn ResizeHandle>,
    terms: [Option<Weak<Mutex<vt100::Parser>>>; 2],
    size: PtySize,
    copy: bool,
    ticket: Ticket,
    requester: Option<Weak<crate::transport_endpoint_rpc::Client>>,
    until: Instant,
    _hold: Hold,
    _handle_slot: Permit,
}
fn bad(reason: &'static str) -> Error { Error::new("viewport", reason, 0, 0) }
impl Ticket {
    pub fn for_owner(&self, owner: &Arc<Owner>) -> bool {
        self.0.owner.ptr_eq(&Arc::downgrade(owner))
    }
    pub fn native(&self) -> Option<Result<Facts, ()>> { self.0.progress.lock().unwrap().native }
    pub fn applied(&self) -> Option<Result<(), ()>> { self.0.progress.lock().unwrap().applied }
    pub fn finish(&self, result: Result<(), ()>) { self.0.progress.lock().unwrap().applied = Some(result); }
    pub fn next(&self, size: PtySize) { self.0.progress.lock().unwrap().next = Some(size); }
    pub fn take_next(&self) -> Option<PtySize> { self.0.progress.lock().unwrap().next.take() }
    pub fn matches(&self, p: &Pane) -> bool {
        p.each_term().all(|term| self.0.terms.iter().flatten()
            .any(|old| old.ptr_eq(&Arc::downgrade(term))))
    }
}
impl Job {
    pub fn prepare(p: &Pane, size: PtySize, requester: Option<Weak<crate::transport_endpoint_rpc::Client>>, until: Instant) -> Result<Box<Self>, Error> {
        let owner = p.writer.resize_owner().ok_or_else(|| bad("native-unsupported"))?;
        let slot = HANDLES.enter().ok_or_else(|| bad("native-capacity"))?;
        let hold = Hold::new(&owner, 0, std::mem::size_of::<Self>() + 128)
            .ok_or_else(|| bad("native-capacity"))?;
        let memory = global().take(std::mem::size_of::<State>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| bad("native-capacity"))?;
        let handle = p.master.try_clone_resizer().map_err(|_| bad("native-unsupported"))?;
        let terms = [Some(p.term.clone()), p.live_term.clone()];
        let ticket = Ticket(Arc::new(State {
            owner: Arc::downgrade(&owner),
            terms: std::array::from_fn(|i| terms[i].as_ref().map(Arc::downgrade)),
            progress: Mutex::new(Progress { native: None, applied: None, next: None }),
            _memory: memory,
        }));
        let terms = std::array::from_fn(|i| terms[i].as_ref().map(Arc::downgrade));
        Ok(Box::new(Self { handle, terms, size, copy: p.live_term.is_some(), ticket, requester, until,
            _hold: hold, _handle_slot: slot }))
    }
    pub fn ticket(&self) -> Ticket { self.ticket.clone() }
    pub fn run(mut self: Box<Self>) {
        let result = (|| {
            let owner = self.ticket.0.owner.upgrade().ok_or(())?;
            let requester = match &self.requester {
                Some(requester) => Some(requester.upgrade().ok_or(())?), None => None,
            };
            if owner.load(Ordering::Acquire) || requester.as_ref().is_some_and(|r| r.closed.load(Ordering::Acquire))
                || Instant::now() >= self.until { return Err(()); }
            self.handle.resize(self.size).map_err(|_| ())?;
            let mut offset = None;
            for (i, term) in self.terms.iter().enumerate() {
                let Some(term) = term else { continue };
                // Do not retain an entire old history while waiting on a
                // parser or OS call. Only the fixed weak identity is queued.
                loop {
                    if owner.load(Ordering::Acquire) || requester.as_ref().is_some_and(|r| r.closed.load(Ordering::Acquire))
                        || Instant::now() >= self.until { return Err(()); }
                    let term = term.upgrade().ok_or(())?;
                    let done = match term.try_lock() {
                        Ok(mut parser) => {
                            let old_filled = parser.screen().scrollback_filled();
                            let old_offset = parser.screen().scrollback();
                            parser.screen_mut().set_size(self.size.rows, self.size.cols);
                            if i == 0 && self.copy {
                                let after = crate::copy_mode::offset_after_trim(old_offset, old_filled,
                                    parser.screen().scrollback_filled());
                                parser.screen_mut().set_scrollback(after);
                                offset = Some(parser.screen().scrollback());
                            }
                            true
                        }
                        Err(std::sync::TryLockError::Poisoned(_)) => return Err(()),
                        Err(std::sync::TryLockError::WouldBlock) => false,
                    };
                    if done { break; }
                    drop(term);
                    std::thread::sleep(std::time::Duration::from_millis(1));
                }
            }
            Ok(Facts { size: self.size, offset })
        })();
        let ticket = self.ticket.clone();
        // The OS handle and original queue/descriptor leases may have a real
        // destructor. Main may admit the next job only AFTER they retire.
        drop(self);
        ticket.0.progress.lock().unwrap().native = Some(result);
        crate::types::wake_server_loop();
    }
}
