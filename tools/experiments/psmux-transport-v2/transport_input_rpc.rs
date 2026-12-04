// ASD original MIT. Original Main/pane-writer only; never wait for native I/O.
use crate::delivery_ledger::{Outcome, Ticket};
use crate::reply_flow::Permit;
use crate::transport_endpoint_rpc::{self as rpc, Client};
use crate::transport_endpoint_state::{Shared, WakeOnDrop};
use crate::transport_input::Input;
use crate::transport_memory::{global, Lease};
use crate::types::{AppState, Mode};
use crate::wire_record::Error;
use std::sync::{mpsc, Arc, Weak};
use std::time::{Duration, Instant};

fn error(reason: &'static str) -> Error {
    Error::new("input", reason, 0, 0)
}
pub struct Request {
    client: Arc<Client>,
    shared: Weak<Shared>,
    input: Input,
    response: mpsc::Sender<Submission>,
    until: Instant,
    _permit: Permit,
    _memory: Lease,
    _wake: WakeOnDrop,
    _state: Arc<Lease>,
}
pub enum Submission {
    Rejected(&'static str),
    Native(Ticket, bool),
}
pub struct Pending {
    pub dispatch: Option<Box<Request>>,
    receiver: Option<mpsc::Receiver<Submission>>,
    ticket: Option<Ticket>,
    failed: bool,
    pub request: u64,
    pub seq: u64,
    pub encoded: usize,
    pub until: Instant,
    pub received: bool,
    pub result: Option<(&'static str, u64)>,
}
impl Pending {
    pub fn poll(&mut self) -> Result<(), Error> {
        if let Some(rx) = &self.receiver {
            match rx.try_recv() {
                Ok(Submission::Rejected(reason)) => {
                    self.result = Some((reason, 0));
                    self.receiver = None;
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
        if self.result.is_none() {
            if let Some(outcome) = self.ticket.as_ref().and_then(|t| t.try_result()) {
                self.result = Some(match outcome {
                    Outcome::Written { queued_items } if !self.failed => {
                        ("input_written", queued_items)
                    }
                    Outcome::Failed {
                        stage: crate::delivery_ledger::Stage::ConsoleControl,
                        ..
                    } => return Err(error("control-uncertain")),
                    Outcome::Failed {
                        stage: crate::delivery_ledger::Stage::ConsoleWrite,
                        ..
                    } => return Err(error("console-uncertain")),
                    _ => return Err(error("native-uncertain")),
                });
            }
        }
        Ok(())
    }
    pub fn timeout_reason(&self) -> &'static str {
        if self.dispatch.is_some() {
            "input-queue-timeout"
        } else if self.receiver.is_some() {
            "input-main-timeout"
        } else {
            "input-native-timeout"
        }
    }
    pub fn admitted(&self) -> bool {
        self.ticket.is_some()
    }
}
pub fn request(client: &Arc<Client>, shared: &Arc<Shared>, input: Input) -> Result<Pending, Error> {
    let memory = global()
        .take(std::mem::size_of::<Request>() + std::mem::size_of::<Submission>() + 256)
        .ok_or_else(|| error("resource-limit"))?;
    let (tx, rx) = mpsc::channel();
    let until = Instant::now() + Duration::from_secs(3);
    let mut pending = Pending {
        dispatch: None,
        receiver: Some(rx),
        ticket: None,
        failed: false,
        request: input.request,
        seq: input.seq,
        encoded: input.encoded,
        until,
        received: false,
        result: None,
    };
    if let Some(permit) = rpc::enter_request() {
        pending.dispatch = Some(Box::new(Request {
            client: client.clone(),
            shared: Arc::downgrade(shared),
            input,
            response: tx,
            until,
            _permit: permit,
            _memory: memory,
            _wake: WakeOnDrop(Some(shared.wake.clone())),
            _state: shared.retain_allocation(),
        }));
    } else {
        pending.receiver = None;
        pending.result = Some(("resource-refused", 0));
    }
    Ok(pending)
}
pub fn handle(app: &mut AppState, r: Request) {
    let result = (|| -> Result<Submission, Error> {
        if Instant::now() >= r.until {
            return Ok(Submission::Rejected("expired"));
        }
        let shared = r.shared.upgrade().ok_or_else(|| error("closed"))?;
        r.client.check_input(app)?;
        shared.transition(|_| Ok(()))?;
        // These old routes consume copy UI, float-focus or broadcast. Until
        // their own ordered contracts are connected, do not retarget the text.
        if !matches!(app.mode, Mode::Passthrough)
            || app.sync_input
            || app.windows[app.active_idx].floating_focus.is_some()
        {
            return Ok(Submission::Rejected("mode-refused"));
        }
        let win = &mut app.windows[app.active_idx];
        let p = crate::tree::active_pane_mut(&mut win.root, &win.active_path)
            .ok_or_else(|| error("target-missing"))?;
        if p.dead || !p.accepts_input() {
            return Ok(Submission::Rejected("input-disabled"));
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
        let result = crate::input_observation::run(|| {
            use crate::input_operation::Input as Native;
            use crate::transport_input::Operation;
            let input = match r.input.operation {
                Operation::Text => Native::Text(r.input.text),
                Operation::Key => Native::Key(r.input.text),
                Operation::Keys => Native::Keys(vec![r.input.text], false),
                Operation::Paste => Native::Paste(r.input.text),
            };
            input.perform(app)
        });
        let win = &mut app.windows[app.active_idx];
        let p = crate::tree::active_pane_mut(&mut win.root, &win.active_path)
            .ok_or_else(|| error("target-missing"))?;
        let ticket = p
            .writer
            .finish_text_delivery(start)
            .map_err(|_| error("native-fence-missing"))?;
        Ok(Submission::Native(ticket, result.is_err()))
    })();
    let response = match result {
        Ok(value) => value,
        Err(e) => {
            if let Some(s) = r.shared.upgrade() {
                s.finish(Some(e));
            }
            return;
        }
    };
    let _ = r.response.send(response);
}
