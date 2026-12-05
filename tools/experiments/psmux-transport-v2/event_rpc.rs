// ASD original MIT. Actual Main installs the observer; no socket or clipboard I/O.
use crate::reply_flow::Permit;
use crate::transport_endpoint_rpc::Client;
use crate::transport_endpoint_state::{Shared, WakeOnDrop};
use crate::transport_memory::{global, Lease};
use crate::types::AppState;
use crate::wire_record::Error;
use std::sync::{mpsc, Arc, Weak};
use std::time::{Duration, Instant};

fn error(reason: &'static str) -> Error {
    Error::new("event", reason, 0, 0)
}
pub struct Request {
    client: Arc<Client>,
    shared: Weak<Shared>,
    result: mpsc::Sender<Result<bool, Error>>,
    until: Instant,
    _permit: Permit,
    _memory: Lease,
    _wake: WakeOnDrop,
    _state_allocation: Arc<Lease>,
}
pub struct Pending {
    pub dispatch: Option<Box<Request>>,
    receiver: mpsc::Receiver<Result<bool, Error>>,
    pub request: u64,
    pub until: Instant,
    pub ready: Option<bool>,
}
impl Pending {
    pub fn poll(&mut self) -> Result<(), Error> {
        if self.ready.is_none() {
            match self.receiver.try_recv() {
                Ok(result) => self.ready = Some(result?),
                Err(mpsc::TryRecvError::Disconnected) => return Err(error("producer-ended")),
                Err(mpsc::TryRecvError::Empty) => {}
            }
        }
        Ok(())
    }
}
pub fn request(client: &Arc<Client>, shared: &Arc<Shared>, id: u64) -> Result<Pending, Error> {
    let permit =
        crate::transport_endpoint_rpc::enter_request().ok_or_else(|| error("resource-limit"))?;
    let memory = global()
        .take(std::mem::size_of::<Request>() + 256)
        .ok_or_else(|| error("resource-limit"))?;
    let (tx, rx) = mpsc::channel();
    let until = Instant::now() + Duration::from_secs(3);
    Ok(Pending {
        dispatch: Some(Box::new(Request {
            client: client.clone(),
            shared: Arc::downgrade(shared),
            result: tx,
            until,
            _permit: permit,
            _memory: memory,
            _wake: WakeOnDrop(Some(shared.wake.clone())),
            _state_allocation: shared.retain_allocation(),
        })),
        receiver: rx,
        request: id,
        until,
        ready: None,
    })
}
pub fn handle(app: &mut AppState, r: Request) {
    let result = (|| {
        if Instant::now() >= r.until {
            return Err(error("producer-timeout"));
        }
        let shared = r.shared.upgrade().ok_or_else(|| error("closed"))?;
        r.client.subscribe_events(app, &shared)
    })();
    let _ = r.result.send(result);
}
pub fn policy(app: &mut AppState) {
    // Policy changes revoke old copy authority, including off/on ABA. A fresh
    // view cannot reauthorize a gesture admitted under the old host policy.
    app.asd_copy_authority.changed();
    fn visit(node: &mut crate::types::Node, allowed: bool) {
        match node {
            crate::types::Node::Leaf(p) => p.writer.transport_event_policy(allowed),
            crate::types::Node::Split { children, .. } => {
                for child in children {
                    visit(child, allowed);
                }
            }
        }
    }
    let allowed = app.set_clipboard != "off";
    for window in &mut app.windows {
        visit(&mut window.root, allowed);
    }
}
pub fn unsubscribe(app: &mut AppState, pane: u64, binding: crate::transport_identity::Epoch) {
    fn visit(node: &mut crate::types::Node, pane: u64, binding: crate::transport_identity::Epoch) {
        match node {
            crate::types::Node::Leaf(p) if p.id as u64 == pane => {
                p.writer.transport_event_unsubscribe(binding)
            }
            crate::types::Node::Split { children, .. } => {
                for child in children {
                    visit(child, pane, binding);
                }
            }
            _ => {}
        }
    }
    for window in &mut app.windows {
        visit(&mut window.root, pane, binding);
    }
}
