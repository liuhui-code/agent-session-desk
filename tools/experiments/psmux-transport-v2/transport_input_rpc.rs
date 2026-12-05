// ASD original MIT. Original Main/pane-writer only; never wait for native I/O.
use crate::delivery_ledger::Ticket;
#[path = "transport_input_outcome.rs"]
mod outcome;
use crate::input_admission::MainPermit;
use crate::transport_endpoint_rpc::{self as rpc, Client};
use crate::transport_endpoint_state::{Shared, WakeOnDrop};
use crate::transport_input::Input;
use crate::transport_memory::Lease;
use crate::types::{AppState, Mode};
use crate::wire_record::Error;
use std::sync::{mpsc, Arc, Weak};
use std::time::{Duration, Instant};

#[path = "transport_mouse_rpc.rs"]
mod mouse;
#[path = "transport_wheel.rs"]
mod wheel;
fn error(reason: &'static str) -> Error {
    Error::new("input", reason, 0, 0)
}
pub struct Request {
    client: Arc<Client>,
    shared: Weak<Shared>,
    input: Input,
    response: mpsc::SyncSender<Submission>,
    release: Option<Box<crate::native_mouse_release::Reservation>>,
    copy_release: Option<Box<crate::transport_copy_gesture::Reservation>>,
    release_queried: bool,
    mode: Option<crate::native_mode::Observation>,
    until: Instant,
    _permit: MainPermit,
    _capacity: Arc<crate::transport_input::capacity::Capacity>,
    _wake: WakeOnDrop,
    _state: Arc<Lease>,
}
// A protected frame has 4KiB plus 4KiB prepaid protocol metadata. This size
// guard does not claim the socket/parser integration or actual RSS is closed.
const _: () = assert!(
    std::mem::size_of::<Request>()
        + std::mem::size_of::<Input>()
        + std::mem::size_of::<Submission>()
        + 512
        <= crate::native_mouse_release::PROTOCOL_BYTES - crate::native_mouse_release::FRAME_BYTES
);
pub enum Submission {
    Preparing(Box<Request>, crate::native_mode::Ticket),
    PreparingRelease(Box<Request>),
    Rejected(&'static str),
    Native(Ticket, bool),
    Wheel(Ticket,bool,crate::transport_copy::Applied),
    Applied(StateApplied),
}
#[derive(Clone, Copy)]
pub enum StateApplied {
    Viewport(crate::transport_viewport::Applied),
    Copy(crate::transport_copy::Applied),
    Wheel(wheel::Applied),
}
impl Request {
    pub fn changes_copy(&self) -> bool {
        self.input.copy.is_some()
    }
}
pub struct Pending {
    _capacity: Arc<crate::transport_input::capacity::Capacity>,
    pub dispatch: Option<Box<Request>>,
    receiver: Option<mpsc::Receiver<Submission>>,
    ticket: Option<Ticket>,
    wheel: Option<crate::transport_copy::Applied>,
    preparing: Option<(Box<Request>, crate::native_mode::Ticket)>,
    preparing_release: Option<Box<Request>>,
    gesture: Option<(
        crate::native_mouse_release::Scope,
        crate::transport_input::mouse::Action,
    )>,
    gesture_finished: bool,
    mouse: bool,
    failed: bool,
    pub request: u64,
    pub seq: u64,
    pub encoded: usize,
    pub until: Instant,
    pub received: bool,
    pub result: Option<(&'static str, u64)>,
    pub mutation: bool,
    pub applied: Option<StateApplied>,
}
impl Pending {
    pub fn poll(&mut self) -> Result<(), Error> {
        if let Some(rx) = &self.receiver {
            match rx.try_recv() {
                Ok(Submission::Preparing(request, ticket)) => {
                    self.preparing = Some((request, ticket));
                }
                Ok(Submission::PreparingRelease(request)) => {
                    self.preparing_release = Some(request);
                }
                Ok(Submission::Rejected(reason)) => {
                    self.result = Some((reason, 0));
                    self.receiver = None;
                }
                Ok(Submission::Applied(applied)) => {
                    self.applied = Some(applied);
                    self.result = Some((
                        match applied {
                            StateApplied::Viewport(_) => "viewport_result",
                            StateApplied::Copy(_) => "copy_state_result",
                            StateApplied::Wheel(_) => "wheel_result",
                        },
                        0,
                    ));
                    self.receiver = None;
                }
                Ok(Submission::Wheel(ticket,failed,state))=>{
                    self.wheel=Some(state);self.ticket=Some(ticket);self.failed=failed;self.receiver=None;
                    if failed {return Err(error("handler-uncertain"));}
                }
                Ok(Submission::Native(ticket, failed)) => {
                    self.ticket = Some(ticket);
                    self.failed = failed;
                    self.receiver = None;
                    if failed {
                        return Err(error("handler-uncertain"));
                    }
                }
                Err(mpsc::TryRecvError::Disconnected) => return Err(error("producer-ended")),
                Err(mpsc::TryRecvError::Empty) => {}
            }
        }
        if self
            .preparing
            .as_ref()
            .is_some_and(|(_, ticket)| ticket.native_failure().is_some())
        {
            return Err(error("native-uncertain"));
        }
        if let Some(result) = self
            .preparing
            .as_ref()
            .and_then(|(_, ticket)| ticket.poll())
        {
            let mode = result.map_err(|_| error("mode-query-unavailable"))?;
            let (mut request, _ticket) = self.preparing.take().unwrap();
            request.mode = Some(mode);
            self.dispatch = Some(request);
        }
        if let Some(request) = &self.preparing_release {
            let release = request
                .release
                .as_ref()
                .ok_or_else(|| error("mouse-release-owner"))?;
            if release.prior_failure().is_some() {
                return Err(error("native-uncertain"));
            }
            if let Some(result) = release.mode() {
                result.map_err(|_| error("mode-query-unavailable"))?;
                self.dispatch = self.preparing_release.take();
            }
        }
        if self.result.is_none() {
            if let Some(outcome) = self.ticket.as_ref().and_then(|t| t.try_result()) {
                let result=outcome::classify(outcome,self.failed,self.mouse)?;
                if result.0=="input_written" {
                    if let Some(state)=self.wheel.take(){self.applied=Some(StateApplied::Wheel(wheel::Applied{state,native:true,queued:result.1}));}
                }
                self.result = Some(result);
            }
        }
        Ok(())
    }
    pub fn finish_gesture(
        &mut self,
        gestures: &mut crate::transport_mouse_gestures::Gestures,
    ) -> Result<(), Error> {
        if self.gesture_finished || self.result.is_none() {
            return Ok(());
        }
        if let Some((scope, action)) = self.gesture {
            use crate::transport_input::mouse::Action;
            let written = self
                .result
                .is_some_and(|(reason, _)| reason == "input_written");
            match action {
                Action::Press if gestures.contains(scope) => gestures
                    .press_result(scope, written)
                    .map_err(|_| error("mouse-gesture-state"))?,
                Action::Press if written => return Err(error("mouse-gesture-state")),
                Action::Release if !outcome::release_may_retire(self.result.unwrap().0) => {
                    return Err(error("mouse-release-unconfirmed"))
                }
                Action::Release => gestures
                    .release_result(scope)
                    .map_err(|_| error("mouse-gesture-state"))?,
                _ => {}
            }
        }
        self.gesture_finished = true;
        Ok(())
    }
    pub fn timeout_reason(&self) -> &'static str {
        if self.preparing.is_some() || self.preparing_release.is_some() {
            "input-mode-timeout"
        } else if self.dispatch.is_some() {
            "input-queue-timeout"
        } else if self.receiver.is_some() {
            "input-main-timeout"
        } else {
            "input-native-timeout"
        }
    }
    pub fn blocks_following(&self) -> bool {
        self.result.is_none() && self.ticket.is_none()
    }
    pub fn admitted(&self) -> bool {
        self.ticket.is_some()
    }
}
pub fn request(
    client: &Arc<Client>,
    shared: &Arc<Shared>,
    input: Input,
    capacity: Arc<crate::transport_input::capacity::Capacity>,
    mut release: Option<Box<crate::native_mouse_release::Reservation>>,
    mut copy_release: Option<Box<crate::transport_copy_gesture::Reservation>>,
) -> Result<Pending, Error> {
    let (tx, rx) = mpsc::sync_channel(1);
    let until = Instant::now() + Duration::from_secs(3);
    let gesture = input.mouse.and_then(|m| {
        crate::native_mouse_release::Scope::new(
            client.check_binding(),
            m.event.gesture,
            m.event.button,
        )
        .map(|scope| (scope, m.event.action))
    });
    let permit = if let Some(resource) = copy_release.as_mut() {
        Some(resource.take_main()?)
    } else if let Some(resource) = release.as_mut() {
        Some(
            resource
                .take_main(gesture.ok_or_else(|| error("mouse-gesture-state"))?.0)
                .map_err(|_| error("mouse-release-owner"))?,
        )
    } else {
        rpc::enter_request().map(MainPermit::Ordinary)
    };
    let mut pending = Pending {
        _capacity: capacity.clone(),
        dispatch: None,
        receiver: Some(rx),
        ticket: None,
        wheel:None,
        preparing: None,
        preparing_release: None,
        gesture,
        gesture_finished: false,
        mouse: input.mouse.is_some(),
        failed: false,
        request: input.request,
        seq: input.seq,
        encoded: input.encoded,
        until,
        received: false,
        result: None,
        mutation: input.viewport.is_some() || input.copy.is_some() || matches!(input.operation,crate::transport_input::Operation::Wheel),
        applied: None,
    };
    if let Some(permit) = permit {
        pending.dispatch = Some(Box::new(Request {
            client: client.clone(),
            shared: Arc::downgrade(shared),
            input,
            response: tx,
            release,
            copy_release,
            release_queried: false,
            mode: None,
            until,
            _permit: permit,
            _capacity: capacity,
            _wake: WakeOnDrop(Some(shared.wake.clone())),
            _state: shared.retain_allocation(),
        }));
    } else {
        pending.receiver = None;
        pending.result = Some(("resource-refused", 0));
    }
    Ok(pending)
}
enum StartPhase {
    Ready(Option<Option<u32>>),
    Query(crate::native_mode::Ticket),
    ReleaseQuery,
    Rejected(&'static str),
}
fn prepare(app: &mut AppState, r: &mut Request) -> Result<StartPhase, Error> {
    if Instant::now() >= r.until {
        return Ok(StartPhase::Rejected("expired"));
    }
    let shared = r.shared.upgrade().ok_or_else(|| error("closed"))?;
    r.client.check_input(app)?;
    shared.transition(|_| Ok(()))?;
    let wheel=matches!(r.input.operation,crate::transport_input::Operation::Wheel);
    if !(matches!(app.mode, Mode::Passthrough) || wheel&&app.mode.in_copy())
        || app.sync_input
        || app.windows[app.active_idx].floating_focus.is_some()
    {
        return Ok(StartPhase::Rejected("mode-refused"));
    }
    let win = &mut app.windows[app.active_idx];
    let p = crate::tree::active_pane_mut(&mut win.root, &win.active_path)
        .ok_or_else(|| error("target-missing"))?;
    if p.dead || !p.accepts_input() {
        return Ok(StartPhase::Rejected("input-disabled"));
    }
    if wheel && shared.transition(|s|Ok(s.gestures.is_open()))? {return Ok(StartPhase::Rejected("mode-refused"));}
    if wheel && app.mode.in_copy() {return Ok(StartPhase::Ready(None));}
    if r.release.is_some() {
        return mouse::prepare_release(p, r);
    }
    Ok(
        match crate::transport_input_prepare::prepare(
            p,
            &r.input,
            r.mode.take(),
            shared.wake.clone(),
        ) {
            Ok(crate::transport_input_prepare::Prepared::Ready(snapshot)) => {
                StartPhase::Ready(snapshot)
            }
            Ok(crate::transport_input_prepare::Prepared::Query(ticket)) => {
                StartPhase::Query(ticket)
            }
            Err(reason) => StartPhase::Rejected(reason),
        },
    )
}
fn perform(
    app: &mut AppState,
    r: &mut Request,
    snapshot: Option<Option<u32>>,
) -> Result<Submission, Error> {
    let shared = r.shared.upgrade().ok_or_else(|| error("closed"))?;
    // No Main request interleaves preparation and this synchronous handoff.
    r.client.check_input(app)?;
    shared.transition(|_| Ok(()))?;
    if Instant::now() >= r.until {
        return Ok(Submission::Rejected("expired"));
    }
    if matches!(r.input.operation,crate::transport_input::Operation::Wheel){return wheel::perform(app,r,&shared,snapshot);}
    let win = &mut app.windows[app.active_idx];
    let p = crate::tree::active_pane_mut(&mut win.root, &win.active_path)
        .ok_or_else(|| error("target-missing"))?;
    if r.input.mouse.is_some() {
        return mouse::perform(p, r, &shared, snapshot);
    }
    let reservation = if matches!(r.input.operation, crate::transport_input::Operation::Paste) {
        p.writer.begin_paste_delivery(r.input.text.len())
    } else {
        p.writer.begin_text_delivery(r.input.text.len().max(128))
    };
    let start = match reservation {
        Ok(start) => start,
        Err(crate::delivery_ledger::Refusal::Resource) => {
            return Ok(Submission::Rejected("native-capacity"))
        }
        Err(crate::delivery_ledger::Refusal::Unavailable) => {
            return Ok(Submission::Rejected("native-unsupported"))
        }
        Err(_) => return Err(error("native-unavailable")),
    };
    start.notify(shared.wake.clone());
    let text = std::mem::take(&mut r.input.text);
    let result = crate::input_observation::run(|| {
        crate::native_mode::with_snapshot(snapshot, || {
            use crate::input_operation::Input as Native;
            use crate::transport_input::Operation;
            let input = match r.input.operation {
                Operation::Text => Native::Text(text),
                Operation::Key => Native::Key(text),
                Operation::Keys => Native::Keys(vec![text], false),
                Operation::Paste => Native::Paste(text),
                Operation::Resize | Operation::Copy | Operation::Mouse | Operation::Wheel => {
                    return Err(std::io::ErrorKind::InvalidInput.into())
                }
            };
            input.perform(app)
        })
    });
    let win = &mut app.windows[app.active_idx];
    let p = crate::tree::active_pane_mut(&mut win.root, &win.active_path)
        .ok_or_else(|| error("target-missing"))?;
    let ticket = p
        .writer
        .finish_text_delivery(start)
        .map_err(|_| error("native-fence-missing"))?;
    Ok(Submission::Native(ticket, result.is_err()))
}
fn deliver(response: &mpsc::SyncSender<Submission>, shared: &Weak<Shared>, value: Submission) {
    let accepted = response.try_send(value).is_ok();
    if let Some(shared) = shared.upgrade() {
        if !accepted {
            shared.finish(Some(error("submission-unavailable")));
        }
        shared.wake.pulse();
    }
}
pub fn handle(app: &mut AppState, mut r: Box<Request>) {
    if !r.input.copy.is_some_and(|v| v.action.pointer()) {
        if let Some(shared) = r.shared.upgrade() {
            if shared.transition(|s| { s.copy_gesture.cancel(); Ok(()) }).is_err() { return; }
        }
    }
    if r.input.viewport.is_some() || r.input.copy.is_some() {
        let result = (|| {
            let shared = r.shared.upgrade().ok_or_else(|| error("closed"))?;
            shared.transition(|_| Ok(()))?;
            if Instant::now() >= r.until {
                return Ok(Submission::Rejected("expired"));
            }
            if shared.transition(|s| Ok(s.gestures.is_open()))? {
                return Ok(Submission::Rejected("mode-refused"));
            }
            if let Some(viewport) = r.input.viewport {
                return r
                    .client
                    .resize_viewport(app, viewport)
                    .map(|value| Submission::Applied(StateApplied::Viewport(value)));
            }
            match crate::transport_copy::apply(
                &r.client,
                app,
                r.input.copy.ok_or_else(|| error("operation"))?,
                &r.input.text,
                &shared,
                r.input.request,
                r.copy_release.take(),
            )? {
                Ok(value) => Ok(Submission::Applied(StateApplied::Copy(value))),
                Err(reason) => Ok(Submission::Rejected(reason)),
            }
        })();
        match result {
            Ok(value) => {
                deliver(&r.response, &r.shared, value);
            }
            Err(e) => {
                if let Some(shared) = r.shared.upgrade() {
                    shared.finish(Some(e));
                }
            }
        }
        return;
    }
    let phase = prepare(app, &mut r);
    let response = r.response.clone();
    let owner = r.shared.clone();
    let result = match phase {
        Ok(StartPhase::Query(ticket)) => {
            deliver(&response, &owner, Submission::Preparing(r, ticket));
            return;
        }
        Ok(StartPhase::ReleaseQuery) => {
            deliver(&response, &owner, Submission::PreparingRelease(r));
            return;
        }
        Ok(StartPhase::Rejected(reason)) => Ok(Submission::Rejected(reason)),
        Ok(StartPhase::Ready(snapshot)) => perform(app, &mut r, snapshot),
        Err(e) => Err(e),
    };
    match result {
        Ok(value) => {
            deliver(&response, &owner, value);
        }
        Err(e) => {
            if let Some(shared) = r.shared.upgrade() {
                shared.finish(Some(e));
            }
        }
    }
}
