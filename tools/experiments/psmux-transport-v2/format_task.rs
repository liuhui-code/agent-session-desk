// ASD original MIT. Four fixed workers, four outstanding jobs; same Main FIFO.
use crate::control_command::{Detached, Guard, Witness};
use crate::format::eval_frame::Frame;
use crate::format_task_context::Remote;
use crate::format_task_rpc::Read;
use crate::format_task_topology::Topology;
use crate::reply_flow::{Gate, Permit};
use crate::transport_memory::{global, Lease};
use crate::types::{AppState, CtrlReq};
use crate::wire_record::Error;
use std::sync::{Arc, Weak, Mutex, OnceLock, mpsc, atomic::{AtomicBool, Ordering}};
use std::time::{Duration, Instant};
const WORKERS: usize = 4;
const STACK: usize = 512 * 1024;
const JOB_BYTES: usize = 256 * 1024 + 256 * 1024 + 8192;
static JOBS: OnceLock<Arc<Gate>> = OnceLock::new();
static WORK: OnceLock<Option<mpsc::SyncSender<Work>>> = OnceLock::new();
enum Work { Format(Job), Background(Box<crate::format_background::Job>), Native(Box<crate::render_native::Job>), RunShell(Box<crate::run_shell_jobs::Job>) }
static TRACKED: Mutex<[Weak<State>; WORKERS]> = Mutex::new([const { Weak::new() }; WORKERS]);
static NATIVE: Mutex<[Option<(usize, usize)>; WORKERS]> = Mutex::new([None; WORKERS]);
pub fn error(reason: &'static str) -> Error { Error::new("control-format", reason, 0, 0) }
pub struct NativePermit(usize);
impl Drop for NativePermit { fn drop(&mut self) { NATIVE.lock().unwrap()[self.0] = None; } }
pub fn native_slot(key: Option<(usize, usize)>) -> Option<NativePermit> {
    let key = key.unwrap_or((usize::MAX, 0));
    let mut slots = NATIVE.lock().unwrap();
    if slots.contains(&Some(key)) { return None; }
    let at = slots.iter().position(Option::is_none)?;
    slots[at] = Some(key); Some(NativePermit(at))
}
pub struct State {
    pub topology: Topology, pub witness: Witness, pub deadline: Instant, cancelled: AtomicBool,
    response: Response, finished: AtomicBool,
    _slot: Permit, _memory: Lease, // Payloads retire before their final lease.
}
impl State {
    fn fail(&self, error: Error) {
        if !self.finished.swap(true, Ordering::AcqRel) {
            let _origin = self.witness.observe();
            self.witness.format_failed();
            self.response.fail(error);
        }
    }
    pub fn live(&self) -> Result<(), Error> {
        if Instant::now() >= self.deadline { return Err(error("job-timeout")); }
        if !self.witness.valid() { return Err(error("closed")); }
        if self.cancelled.load(Ordering::Acquire) { return Err(error("target-changed")); }
        Ok(())
    }
    pub fn valid(&self, app: &AppState) -> Result<(), Error> { self.live()?; self.topology.valid(app) }
}
#[derive(Clone)]
enum Response { Text(mpsc::Sender<String>), Checked(mpsc::Sender<crate::format_expansion::Reply>) }
impl Response {
    fn send(&self, value: String) { match self {
        Self::Text(tx) => { let _ = tx.send(value); }
        Self::Checked(tx) => { let _ = tx.send(Ok(value)); }
    }}
    fn fail(&self, error: Error) { match self {
        Self::Text(tx) => crate::control_format_result::failure(tx, error),
        Self::Checked(tx) => { crate::control_command::format_failed(); let _ = tx.send(Err(error)); }
    }}
}
enum Kind { DefaultPanes(bool), Expand(bool), Display(Option<usize>), ById(usize), Sessions, Windows, Panes, AllPanes, Clients(Option<String>), Buffers }
struct Job {
    format: String, kind: Kind, frame: Frame, response: Response,
    status: bool, duration: Option<u64>, owner: Option<Detached>, remote: Remote,
}
pub struct Complete {
    result: Result<String, Error>, response: Response,
    status: bool, duration: Option<u64>, owner: Detached, state: Arc<State>,
}
impl Complete {
    pub fn finish(self, app: &mut AppState) -> bool {
        let _guard = self.owner.enter();
        if self.state.finished.swap(true, Ordering::AcqRel) { return false; }
        let result = self.state.valid(app).and(self.result);
        match result {
            Ok(value) => {
                if self.status { app.status_message = Some((value.clone(), Instant::now(), self.duration)); }
                self.response.send(value); self.status
            }
            Err(error) => { self.response.fail(error); false }
        }
    }
}
impl Job {
    fn evaluate(&self) -> String {
        let remote = &self.remote;
        match &self.kind {
            Kind::DefaultPanes(all) => crate::default_listing::render(remote, *all),
            Kind::Expand(true) => crate::format::expand_format_untimed(&self.format, remote),
            Kind::Expand(false) => crate::format::expand_format(&self.format, remote),
            Kind::Display(Some(pane)) => crate::format::expand_format_for_pane(&self.format, remote, remote.state.topology.active, *pane),
            Kind::Display(None) => crate::format::expand_format(&self.format, remote),
            Kind::ById(id) => crate::format::expand_format_for_pane_by_id(&self.format, remote, *id),
            Kind::Windows => crate::format::format_list_windows(remote, &self.format),
            Kind::Sessions => {
                let value = crate::format::format_list_sessions(remote, &self.format);
                let mut text = crate::format_text::Text::with_capacity(value.len() + 1);
                text.push_str(&value); text.push('\n'); text.into_string()
            }
            Kind::Panes => crate::format::format_list_panes(remote, &self.format, remote.state.topology.active),
            Kind::AllPanes => {
                let mut text = crate::format_text::Text::with_capacity(0);
                for wi in 0..remote.state.topology.windows.len() {
                    if wi != 0 { text.push('\n'); }
                    text.push_str(&crate::format::format_list_panes(remote, &self.format, wi));
                    if crate::format_budget::failed() { break; }
                }
                text.into_string()
            }
            Kind::Clients(filter) => crate::format::format_list_clients(remote, &self.format, filter.as_deref()),
            Kind::Buffers => {
                let mut text = crate::format_text::Text::with_capacity(0);
                let mut first = true;
                for index in 0..remote.state.topology.buffers {
                    if !first { text.push('\n'); } first = false;
                    crate::format::set_buffer_idx_override(Some(index));
                    text.push_str(&crate::format::expand_format(&self.format, remote));
                    crate::format::set_buffer_idx_override(None);
                    if crate::format_budget::failed() { break; }
                }
                for name in &remote.state.topology.named {
                    if !first { text.push('\n'); } first = false;
                    if !crate::format_budget::allocation(name.len()) { break; }
                    crate::format::set_named_buffer_override(Some(name.clone()));
                    text.push_str(&crate::format::expand_format(&self.format, remote));
                    crate::format::set_named_buffer_override(None);
                    if crate::format_budget::failed() { break; }
                }
                text.into_string()
            }
        }
    }
    fn run(mut self) {
        struct FailureReply { state: Arc<State>, armed: bool }
        impl Drop for FailureReply {
            fn drop(&mut self) {
                if self.armed {
                    self.state.fail(error("evaluation-failed"));
                }
            }
        }
        let mut failure = FailureReply { state: self.remote.state.clone(), armed: true };
        let guard = self.owner.take().unwrap().enter();
        let frame = std::mem::replace(&mut self.frame, crate::format::eval_frame::capture());
        let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| crate::format_task_fault::guarded(|| frame.run(|| {
            let scope = crate::format_budget::Scope::enter()?;
            self.remote.state.live()?;
            let value = self.evaluate();
            self.remote.read(self.remote.state.topology.active, Read::Validate);
            scope.finish_control(value)
        })))).unwrap_or_else(|_| Err(error("evaluation-failed")));
        let owner = guard.detach();
        let state = self.remote.state.clone();
        let main = self.remote.main.clone();
        let complete = Complete { state, owner, response: self.response, result, status: self.status, duration: self.duration };
        drop(self.format); drop(self.kind); // Before the source owner is retired.
        failure.armed = main.send(CtrlReq::FormatComplete(Box::new(complete))).is_err();
    }
}
struct Lifetime { _threads: Vec<std::thread::JoinHandle<()>>, _stacks: Vec<Lease>, _memory: Lease }
static LIFETIME: OnceLock<Lifetime> = OnceLock::new();
pub fn initialize() -> bool {
    WORK.get_or_init(|| {
        crate::format_task_fault::install();
        let memory = global().take(512 * 1024 + 16384)?;
        let (send, receive) = mpsc::sync_channel::<Work>(WORKERS);
        let receive = Arc::new(Mutex::new(receive));
        let mut threads = Vec::with_capacity(WORKERS);
        let mut stacks = Vec::with_capacity(WORKERS);
        for _ in 0..WORKERS {
            let stack = global().take(STACK);
            let spawn = match stack {
                Some(stack) => {
                    let receive = receive.clone();
                    match std::thread::Builder::new().name("asd-format".into()).stack_size(STACK).spawn(move || {
                        loop {
                            let job = receive.lock().unwrap().recv();
                            match job {
                                Ok(job) => { let _ = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| crate::format_task_fault::guarded(|| match job { Work::Format(job) => job.run(), Work::Background(job) => job.run(), Work::Native(job) => job.run(), Work::RunShell(job) => job.run() }))); }
                                Err(_) => break,
                            }
                        }
                    }) {
                        Ok(thread) => { stacks.push(stack); threads.push(thread); true }
                        Err(_) => false,
                    }
                }
                None => false,
            };
            if !spawn {
                drop(send); drop(receive);
                for thread in threads { let _ = thread.join(); }
                drop(stacks); // Never refund stacks before the actual joins.
                return None;
            }
        }
        // Successful workers remain process-owned. Their stack and cache
        // leases cannot retire merely because a client or job disappears.
        LIFETIME.set(Lifetime { _threads: threads, _stacks: stacks, _memory: memory }).ok()?;
        Some(send)
    }).is_some()
}
// One indefinite run-shell leaves the other background position available to
// native/search/cache observations, in addition to the two foreground slots.
// Gate descriptors are covered by initialize's permanent worker root lease.
static RUN_SHELL: OnceLock<Arc<Gate>> = OnceLock::new();
pub struct RunShellPermit { _background: Permit, _class: Permit }
pub fn run_shell_slot() -> Option<RunShellPermit> {
    if !initialize() { return None; }
    let class = RUN_SHELL.get_or_init(|| Gate::new(1)).enter()?;
    let background = JOBS.get_or_init(|| Gate::new(WORKERS)).enter_reserved(2)?;
    Some(RunShellPermit { _background: background, _class: class })
}
pub fn background_slot() -> Option<Permit> {
    if !initialize() { return None; }
    JOBS.get_or_init(|| Gate::new(WORKERS)).enter_reserved(2)
}
pub fn background(job: Box<crate::format_background::Job>) -> Result<(), Box<crate::format_background::Job>> {
    match WORK.get().and_then(Option::as_ref).unwrap().try_send(Work::Background(job)) {
        Ok(()) => Ok(()),
        Err(error) => match error {
            mpsc::TrySendError::Full(Work::Background(job)) | mpsc::TrySendError::Disconnected(Work::Background(job)) => Err(job),
            _ => unreachable!("background enqueue"),
        }
    }
}
pub fn native_background(job: Box<crate::render_native::Job>) -> Result<(), Box<crate::render_native::Job>> {
    match WORK.get().and_then(Option::as_ref).unwrap().try_send(Work::Native(job)) {
        Ok(()) => Ok(()),
        Err(error) => match error {
            mpsc::TrySendError::Full(Work::Native(job)) | mpsc::TrySendError::Disconnected(Work::Native(job)) => Err(job),
            _ => unreachable!("native background enqueue"),
        }
    }
}
pub fn run_shell(job: Box<crate::run_shell_jobs::Job>) -> Result<(), Box<crate::run_shell_jobs::Job>> {
    match WORK.get().and_then(Option::as_ref).unwrap().try_send(Work::RunShell(job)) {
        Ok(()) => Ok(()),
        Err(error) => match error {
            mpsc::TrySendError::Full(Work::RunShell(job)) | mpsc::TrySendError::Disconnected(Work::RunShell(job)) => Err(job),
            _ => unreachable!("run-shell enqueue"),
        },
    }
}
pub fn supports(request: &CtrlReq) -> bool {
    matches!(request, CtrlReq::ListPanes(_) | CtrlReq::ListAllPanes(_) | CtrlReq::ExpandChecked { .. } | CtrlReq::DisplayMessage(..) | CtrlReq::DisplayMessageById(..) |
        CtrlReq::SessionInfoFormat(..) | CtrlReq::ListWindowsFormat(..) | CtrlReq::ListPanesFormat(..) |
        CtrlReq::ListAllPanesFormat(..) | CtrlReq::ListClients(..) | CtrlReq::ListClientsFormat(..) | CtrlReq::ListBuffersFormat(..))
}
pub fn submit(request: CtrlReq, app: &AppState, guard: Guard) {
    let (response, format, kind, status, duration, client) = match request {
        CtrlReq::ListPanes(response) => (Response::Text(response), String::new(), Kind::DefaultPanes(false), false, None, None),
        CtrlReq::ListAllPanes(response) => (Response::Text(response), String::new(), Kind::DefaultPanes(true), false, None, None),
        CtrlReq::ExpandChecked { response, format, untimed, client } => (Response::Checked(response), format, Kind::Expand(untimed), false, None, client),
        CtrlReq::DisplayMessage(response, format, pane, status, duration, client) => (Response::Text(response), format, Kind::Display(pane), status, duration, client),
        CtrlReq::DisplayMessageById(response, format, pane, status, duration, client) => (Response::Text(response), format, Kind::ById(pane), status, duration, client),
        CtrlReq::SessionInfoFormat(response, format) => (Response::Text(response), format, Kind::Sessions, false, None, None),
        CtrlReq::ListWindowsFormat(response, format) => (Response::Text(response), format, Kind::Windows, false, None, None),
        CtrlReq::ListPanesFormat(response, format) => (Response::Text(response), format, Kind::Panes, false, None, None),
        CtrlReq::ListAllPanesFormat(response, format) => (Response::Text(response), format, Kind::AllPanes, false, None, None),
        CtrlReq::ListClients(response) => (Response::Text(response), crate::format::default_list_clients_format().to_string(), Kind::Clients(None), false, None, None),
        CtrlReq::ListClientsFormat(response, format, filter) => (Response::Text(response), format, Kind::Clients(filter), false, None, None),
        CtrlReq::ListBuffersFormat(response, format) => (Response::Text(response), format, Kind::Buffers, false, None, None),
        _ => unreachable!("format job admission"),
    };
    let reserved = if crate::control_command::observing() { 2 } else { 0 };
    let owner = guard.detach();
    let result = (|| {
        if !initialize() || format.len() > 65536 { return Err(error("resource-limit")); }
        let slot = JOBS.get_or_init(|| Gate::new(WORKERS)).enter_reserved(reserved).ok_or_else(|| error("busy"))?;
        let memory = global().take(JOB_BYTES).ok_or_else(|| error("resource-limit"))?;
        let scope = crate::format_budget::Scope::enter()?;
        let mut frame = crate::format::eval_frame::capture();
        frame.client = client.as_ref().and_then(|sel| crate::format::resolve_client_sel(app, sel))
            .or_else(|| crate::format::format_client(app).map(|client| client.id));
        let topology = Topology::capture(app, matches!(kind, Kind::Clients(_)), matches!(kind, Kind::Buffers))?;
        scope.finish_value(String::new())?;
        let main = app.control_tx.clone().ok_or_else(|| error("closed"))?;
        let state = Arc::new(State { topology, witness: owner.witness(), deadline: owner.witness().deadline().min(Instant::now() + Duration::from_secs(3)), cancelled: AtomicBool::new(false), response: response.clone(), finished: AtomicBool::new(false), _slot: slot, _memory: memory });
        {
            let mut tracked = TRACKED.lock().unwrap();
            let slot = tracked.iter_mut().find(|slot| slot.strong_count() == 0).ok_or_else(|| error("resource-limit"))?;
            *slot = Arc::downgrade(&state);
        }
        Ok((Remote { state, main }, frame))
    })();
    let (remote, frame) = match result {
        Ok(value) => value,
        Err(error) => { let _guard = owner.enter(); response.fail(error); return; }
    };
    let job = Job { remote, owner: Some(owner), frame, kind, format, response, status, duration };
    match WORK.get().and_then(Option::as_ref).unwrap().try_send(Work::Format(job)) {
        Ok(()) => {}
        Err(error) => {
            let mut job = match error { mpsc::TrySendError::Full(Work::Format(job)) | mpsc::TrySendError::Disconnected(Work::Format(job)) => job, _ => unreachable!("format enqueue") }; let _guard = job.owner.take().unwrap().enter();
            job.response.fail(self::error("busy"));
        }
    }
}

// Four fixed weak descriptors, prepaid with the process-lifetime scheduler.
// Never run owners/destructors or native calls while holding the registry lock.
pub fn poll(app: &AppState) {
    let active: [Option<Arc<State>>; WORKERS] = {
        let tracked = TRACKED.lock().unwrap();
        std::array::from_fn(|i| tracked[i].upgrade())
    };
    for state in active.into_iter().flatten() {
        if let Err(error) = state.valid(app) {
            state.cancelled.store(true, Ordering::Release);
            // Caller deadline/cancellation is independent of an opaque native
            // function returning. Its State/permit/lease remain owned by the
            // worker; the one-shot reply is never repeated by late Complete.
            state.fail(error);
        }
    }
}
