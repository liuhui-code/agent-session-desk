// ASD original MIT. A CONTROL parse batch owns its late Main requests.
use crate::control_queue::Sender;
use crate::reply_flow::Permit;
use crate::transport_memory::{global, Lease};
use crate::types::CtrlReq;
use std::cell::RefCell;
use std::sync::{mpsc, Arc, Mutex};
use std::time::{Duration, Instant};

// Includes coalesced send's <=3x hex projection and simultaneously live token,
// normalized/clustered argument vectors (including their geometric capacities).
const PARSE_BYTES_PER_INPUT_BYTE: usize = 256;
thread_local! { static CURRENT: RefCell<Option<Arc<Owner>>> = const { RefCell::new(None) }; }
struct Owner {
    client: Sender,
    expires: Instant,
    memory: Mutex<Lease>,
}
pub struct Scope {
    owner: Arc<Owner>,
    previous: Option<Arc<Owner>>,
}
pub struct Request {
    request: CtrlReq,
    owner: Arc<Owner>,
    _permit: Permit,
    _memory: Lease,
}
impl Scope {
    pub fn enter(client: &Sender, bytes: usize) -> Option<Self> {
        if bytes > crate::control_line::LIMIT {
            client.close();
            return None;
        }
        // Covers source/split/normalized token buffers, Vec/String descriptors
        // and target/argument copies. Outputs and native payloads retain their
        // own producer budgets; this is not a general allocator quota.
        let size = bytes
            .checked_mul(PARSE_BYTES_PER_INPUT_BYTE)?
            .checked_add(std::mem::size_of::<Owner>() + 512)?;
        let Some(memory) = global().take(size) else {
            client.close();
            return None;
        };
        let owner = Arc::new(Owner {
            client: client.clone(),
            expires: Instant::now() + Duration::from_secs(30),
            memory: Mutex::new(memory),
        });
        let previous = CURRENT.with(|slot| slot.replace(Some(owner.clone())));
        Some(Self { owner, previous })
    }
    pub fn alias(&self, bytes: usize) -> bool {
        let ok = bytes <= crate::control_line::LIMIT
            && bytes
                .checked_mul(PARSE_BYTES_PER_INPUT_BYTE)
                .is_some_and(|n| self.owner.memory.lock().is_ok_and(|mut m| m.grow(n)));
        if !ok {
            self.owner.client.close();
        }
        ok
    }
}
impl Drop for Scope {
    fn drop(&mut self) {
        CURRENT.with(|slot| {
            slot.replace(self.previous.take());
        });
    }
}
// The original sender remains the only FIFO. No proxy thread or secondary queue.
pub fn send(tx: &mpsc::Sender<CtrlReq>, request: CtrlReq) -> Result<(), mpsc::SendError<CtrlReq>> {
    let owner = CURRENT.with(|slot| slot.borrow().clone());
    let Some(owner) = owner else {
        return tx.send(request);
    };
    let size = std::mem::size_of::<Request>() + 128;
    let permit = owner.client.command();
    let memory = global().take(size);
    match (permit, memory) {
        (Some(permit), Some(memory))
            if !owner.client.closed() && Instant::now() < owner.expires =>
        {
            let client = owner.client.clone();
            let result = tx.send(CtrlReq::ControlOwned(Box::new(Request {
                request,
                owner,
                _permit: permit,
                _memory: memory,
            })));
            if result.is_err() {
                client.close();
            }
            result
        }
        _ => {
            owner.client.close();
            Err(mpsc::SendError(request))
        }
    }
}
pub fn unpack(request: CtrlReq) -> Option<(CtrlReq, Option<Guard>)> {
    unpack_at(request, Instant::now())
}
fn unpack_at(request: CtrlReq, now: Instant) -> Option<(CtrlReq, Option<Guard>)> {
    match request {
        CtrlReq::ControlOwned(request) => {
            let Request {
                request,
                owner,
                _permit,
                _memory,
            } = *request;
            if owner.client.failed() || now >= owner.expires {
                owner.client.close();
                return None;
            }
            Some((
                request,
                Some(Guard {
                    _owner: owner,
                    _permit,
                    _memory,
                }),
            ))
        }
        other => Some((other, None)),
    }
}
pub struct Guard {
    _owner: Arc<Owner>,
    _permit: Permit,
    _memory: Lease,
}
// Preserve Main's existing input-before-capture sort across the owner envelope.
pub fn peek(request: &CtrlReq) -> &CtrlReq {
    match request {
        CtrlReq::ControlOwned(request) => &request.request,
        other => other,
    }
}

#[cfg(test)]
#[path = "control_command_tests.rs"]
mod tests;
