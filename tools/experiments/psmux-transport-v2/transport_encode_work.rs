// ASD original MIT. Main capture -> fixed encoder -> Main publication, one Box.
pub use crate::reply_payload::Receiver;
use crate::reply_payload::{self, Allowance};
use crate::transport_capture::Captured;
use crate::transport_endpoint_rpc::{self as rpc, Cell, Client, Info, Request};
use crate::transport_endpoint_state::{error, Notify, WakeOnDrop};
use crate::transport_memory::{global, SharedText};
use crate::transport_view::Metadata;
use crate::types::CtrlReq;
use crate::wire_record::Error;
use std::sync::{atomic::Ordering, mpsc, Arc};
use std::time::{Duration, Instant};

pub(crate) enum Step {
    Capture,
    Encode(Captured, Info),
    Publish(Captured, Info, Result<SharedText, Error>),
}
pub fn request(
    client: &Arc<Client>,
    first: bool,
    epoch: u64,
    seq: u64,
    prior: Option<Metadata>,
    allowance: Allowance,
    wake: Option<Arc<Notify>>,
) -> Result<(Request, Receiver, Arc<Cell>), Error> {
    if client.closed.load(Ordering::Acquire) || epoch == 0 || seq == 0 {
        return Err(error("closed"));
    }
    let permit = rpc::enter_request().ok_or_else(|| error("resource-limit"))?;
    let memory = global()
        .take(
            std::mem::size_of::<Request>()
                + if client.features.0 & 32 != 0 {
                    3 * std::mem::size_of::<crate::transport_view::line::Index>() + 2048
                } else {
                    0
                },
        )
        .ok_or_else(|| error("resource-limit"))?;
    let info = Cell::new()?;
    let (response, receiver) =
        reply_payload::channel(allowance, None).ok_or_else(|| error("resource-limit"))?;
    Ok((
        Request {
            update: false,
            client: client.clone(),
            first,
            initialized: false,
            epoch,
            seq,
            prior,
            response,
            info: info.clone(),
            until: Instant::now() + Duration::from_secs(3),
            _permit: Some(permit),
            _memory: memory,
            _wake: WakeOnDrop(wake),
            step: Step::Capture,
        },
        receiver,
        info,
    ))
}
pub fn enqueue(
    mut r: Box<Request>,
    captured: Captured,
    info: Info,
) -> Result<(), (Box<Request>, Error)> {
    r._permit.take();
    r.step = Step::Encode(captured, info);
    let encoder = r.client.encoder.clone();
    encoder
        .jobs
        .push(r.client.id, r)
        .map_err(|(r, reason)| (r, error(reason)))
}
pub fn encode(mut r: Box<Request>, tx: &mpsc::Sender<CtrlReq>) {
    let Step::Encode(captured, info) = std::mem::replace(&mut r.step, Step::Capture) else {
        return;
    };
    let result = (|| {
        if r.response.closed() || r.client.closed.load(Ordering::Acquire) {
            return Err(error("closed"));
        }
        if Instant::now() >= r.until {
            return Err(error("producer-timeout"));
        }
        let c = &r.client;
        let mut view = captured.view(
            info.scope.binding.bytes(),
            info.scope.backend.bytes(),
            info.scope.pane.bytes(),
            info.epoch,
            r.seq,
        );
        if c.features.0 & 16384==0 {view.program=None;}
        let shared = if c.features.0 & 32 != 0 {
            let (full, index) = crate::transport_view::indexed(&view)?;
            c.lines.lock().unwrap().choose(
                &view,
                full,
                index,
                c.acknowledged.load(Ordering::Acquire),
                r.update,
            )?
        } else {
            crate::transport_view::encode(&view)?
                .into_shared()
                .map_err(|_| error("resource-limit"))?
        };
        if Instant::now() >= r.until {
            return Err(error("producer-timeout"));
        }
        Ok(shared)
    })();
    if r.client.closed.load(Ordering::Acquire) || r.response.closed() {
        r.client.lines.lock().unwrap().clear();
        return;
    }
    r.step = Step::Publish(captured, info, result);
    let _ = tx.send(CtrlReq::TransportEndpoint(r));
}
