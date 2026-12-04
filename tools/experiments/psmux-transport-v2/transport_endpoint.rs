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
use serde::Deserialize;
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
    let (req, receiver, info) = rpc::request(client, first, epoch, seq, prior, allowance.clone())?;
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
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct RawControl<'a> {
    schema: u8,
    #[serde(rename = "type")]
    kind: &'a str,
    request_id: u64,
    binding: &'a str,
    #[serde(default, deserialize_with = "present_integer")]
    view_epoch: Option<u64>,
    #[serde(default, deserialize_with = "present_integer")]
    seq: Option<u64>,
}
fn present_integer<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<u64>, D::Error> {
    u64::deserialize(d).map(Some)
}
enum Control {
    Ack(u64),
    Checkpoint(u64),
}
fn control(
    data: &[u8],
    binding: [u8; 16],
    prior: u64,
    epoch: u64,
    seq: u64,
) -> Result<Control, Error> {
    crate::wire_json::inspect(Kind::Control, data)?;
    if data.contains(&b'\\') {
        return Err(error("control-schema"));
    }
    let r: RawControl<'_> = serde_json::from_slice(data).map_err(|_| error("control-schema"))?;
    if r.schema != 1
        || r.request_id <= prior
        || transport_bind::id(r.binding).map_err(|_| error("control-binding"))? != binding
    {
        return Err(error("control-order"));
    }
    match r.kind {
        "view_ack" if r.view_epoch == Some(epoch) && r.seq == Some(seq) => {
            Ok(Control::Ack(r.request_id))
        }
        "checkpoint" if r.view_epoch.is_none() && r.seq.is_none() => {
            Ok(Control::Checkpoint(r.request_id))
        }
        _ => Err(error("control-schema")),
    }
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
    let (client, request_id, features) = {
        let r = transport_bind::parse_request(socket.payload(size), Features(BASE))?;
        (Client::new(id, r, permit)?, r.id, r.features)
    };
    *guard = Some(Guard {
        client: client.clone(),
        tx: tx.clone(),
    });
    let allowance = Allowance::new();
    let (view, mut info) = capture(&client, true, 1, 1, None, &allowance, tx)?;
    let bound = transport_bind::encode_bound(Bound {
        request: client.bound_request(request_id, features, info.meta),
        binding: info.scope.binding.bytes(),
        backend: info.scope.backend.bytes(),
        pane: info.scope.pane.bytes(),
    })?;
    // Encode the complete same-capture view before publishing bound or bytes.
    socket.send(Kind::Control, &bound)?;
    socket.send(Kind::View, view.as_bytes())?;
    drop(view);
    let mut ack_due = Instant::now() + Duration::from_secs(5);
    let mut last_request = request_id;
    let mut received = false;
    loop {
        let Some(size) = socket.control(if received { None } else { Some(ack_due) })? else {
            return Ok(());
        };
        match control(
            socket.payload(size),
            info.scope.binding.bytes(),
            last_request,
            info.epoch,
            info.seq,
        )? {
            Control::Ack(id) => {
                last_request = id;
                received = true;
            }
            Control::Checkpoint(id) => {
                if !received {
                    return Err(error("view-credit"));
                }
                let next = info
                    .seq
                    .checked_add(1)
                    .ok_or_else(|| error("sequence-exhausted"))?;
                let (view, next_info) = capture(
                    &client,
                    false,
                    info.epoch,
                    next,
                    Some(info.meta),
                    &allowance,
                    tx,
                )?;
                let result=format!("{{\"schema\":1,\"type\":\"checkpoint_result\",\"request_id\":{},\"view_epoch\":{},\"seq\":{}}}",id,next_info.epoch,next_info.seq);
                socket.send(Kind::Control, result.as_bytes())?;
                socket.send(Kind::View, view.as_bytes())?;
                drop(view);
                info = next_info;
                last_request = id;
                received = false;
                ack_due = Instant::now() + Duration::from_secs(5);
            }
        }
    }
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
