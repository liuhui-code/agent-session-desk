// ASD original MIT. Stateful service candidate; production entry is NOT registered.
// The test build registers this same function behind the original AUTH path.
use crate::reply_flow;
use crate::reply_payload::{Allowance, Reply};
use crate::transport_bind::{self, Bound};
use crate::transport_capability::{Features, BASE};
use crate::transport_endpoint_io::Socket;
use crate::transport_endpoint_rpc::{self as rpc, Client, Info};
use crate::types::CtrlReq;
use crate::wire_record::{Error, Kind};
use std::io::BufReader;
use std::net::TcpStream;
use std::sync::{mpsc, Arc};
use std::time::{Duration, Instant};

fn error(reason: &'static str) -> Error {
    Error::new("endpoint", reason, 0, 0)
}
struct Guard {
    client: Arc<Client>,
    tx: mpsc::Sender<CtrlReq>,
    _encoder: crate::transport_encode_runtime::Attachment,
}
impl Drop for Guard {
    fn drop(&mut self) {
        self.client.close(&self.tx);
    }
}
fn capture(
    client: &Arc<Client>,
    first: bool,
    epoch: u64,
    seq: u64,
    prior: Option<crate::transport_view::Metadata>,
    allowance: &Allowance,
    tx: &mpsc::Sender<CtrlReq>,
) -> Result<(Reply, Info), Error> {
    let (req, receiver, info) =
        rpc::request(client, first, epoch, seq, prior, allowance.clone(), None)?;
    tx.send(CtrlReq::TransportEndpoint(Box::new(req)))
        .map_err(|_| error("producer-ended"))?;
    let reply = receiver
        .recv_timeout(Duration::from_secs(3))
        .map_err(|e| match e {
            mpsc::RecvTimeoutError::Timeout => error("producer-timeout"),
            mpsc::RecvTimeoutError::Disconnected => error("producer-ended"),
        })?;
    let info = info.get()?;
    if reply.failed() || !reply.starts_with('{') {
        return Err(error("resource-limit"));
    }
    Ok((reply, info))
}

fn run(
    socket: &mut Socket,
    tx: &mpsc::Sender<CtrlReq>,
    id: u64,
    permit: &mut Option<reply_flow::Permit>,
    guard: &mut Option<Guard>,
) -> Result<(), Error> {
    if permit.is_none() {
        return Err(error("resource-limit"));
    }
    socket.acknowledgement()?;
    let size = socket
        .control(Some(Instant::now() + Duration::from_secs(3)))?
        .ok_or_else(|| error("bind-missing"))?;
    let (client, request_id, features, attachment) = {
        let r = transport_bind::parse_request(
            socket.payload(size),
            Features(BASE | 16 | 64 | 128 | 256 | 512),
        )?;
        let attachment =
            crate::transport_encode_runtime::attach(tx, Instant::now() + Duration::from_secs(3))?;
        (
            Client::new(id, r, permit, attachment.encoder.clone())?,
            r.id,
            r.features,
            attachment,
        )
    };
    *guard = Some(Guard {
        client: client.clone(),
        tx: tx.clone(),
        _encoder: attachment,
    });
    let allowance = Allowance::new().ok_or_else(|| error("resource-limit"))?;
    let (view, info) = capture(&client, true, 1, 1, None, &allowance, tx)?;
    let bound = transport_bind::encode_bound(Bound {
        request: client.bound_request(request_id, features, info.meta),
        binding: info.scope.binding.bytes(),
        backend: info.scope.backend.bytes(),
        pane: info.scope.pane.bytes(),
    })?;
    // Encode the complete same-capture view before publishing bound or bytes.
    socket.send(Kind::Control, &bound)?;
    crate::transport_endpoint_runtime::run(socket, tx, &client, &allowance, view, info, request_id)
}
pub fn serve(reader: BufReader<TcpStream>, tx: mpsc::Sender<CtrlReq>, id: u64) {
    // No capability response or new selector is installed by normal prepare.
    // Event/input/health/credit prerequisites must finish before registration.
    let mut permit = reply_flow::view();
    if let Ok(mut socket) = Socket::new(reader) {
        let mut guard = None;
        let result = run(&mut socket, &tx, id, &mut permit, &mut guard);
        // Revoke before error output, but keep the admission owner until the
        // original socket is shut down and any native request/close is reaped.
        if let Some(owner) = &guard {
            owner.client.close(&owner.tx);
        }
        if let Err(e) = result {
            socket.failure(&e);
        }
        drop(socket);
        drop(guard);
    }
}
