// ASD original MIT. One existing reader + one fixed writer, no per-message worker.
use crate::reply_payload::{Allowance, Reply};
use crate::transport_endpoint_control::{self, Control};
use crate::transport_endpoint_io::{Output, Socket};
use crate::transport_endpoint_rpc::{self as rpc, Client, Info};
use crate::transport_endpoint_state::{error, Pending, Phase, Shared};
use crate::types::CtrlReq;
use crate::wire_record::{Error, Kind, HEADER_BYTES, MAX_RECORD};
use std::sync::{mpsc, Arc};
use std::time::{Duration, Instant};

fn receive(
    socket: &mut Socket,
    shared: &Arc<Shared>,
    client: &Arc<Client>,
    allowance: &Allowance,
) -> Result<(), Error> {
    loop {
        let Some(size) = socket.control(None)? else {
            return Ok(());
        };
        let mut state = shared.state.lock().unwrap();
        if state.closed {
            return Ok(());
        }
        let command = transport_endpoint_control::parse(
            socket.payload(size),
            state.info.scope.binding.bytes(),
            state.last_request,
        )?;
        match command {
            Control::Ping { id, nonce } => {
                state.pong(id, nonce)?;
                state.last_request = id;
            }
            Control::Ack { id, epoch, seq } => {
                if epoch != state.info.epoch
                    || seq != state.info.seq
                    || !matches!(state.phase, Phase::Publishing | Phase::AwaitAck(_))
                {
                    return Err(error("control-order"));
                }
                state.phase = Phase::Idle;
                state.last_request = id;
            }
            Control::Checkpoint { id } => {
                if !matches!(state.phase, Phase::Idle) {
                    return Err(error("view-credit"));
                }
                let seq = state
                    .info
                    .seq
                    .checked_add(1)
                    .ok_or_else(|| error("sequence-exhausted"))?;
                let (request, receiver, info) = rpc::request(
                    client,
                    false,
                    state.info.epoch,
                    seq,
                    Some(state.info.meta),
                    allowance.clone(),
                    Some(shared.wake.clone()),
                )?;
                state.phase = Phase::Capturing;
                state.last_request = id;
                state.pending = Some(Pending {
                    dispatch: Some(Box::new(request)),
                    receiver,
                    info,
                    request: id,
                    until: Instant::now() + Duration::from_secs(3),
                });
                drop(state);
                shared.wake.pulse();
                continue;
            }
        }
        drop(state);
        shared.wake.pulse();
    }
}
struct Active {
    view: Reply,
    offset: usize,
    id: Option<u64>,
    end: Instant,
}
impl Active {
    fn new(view: Reply) -> Self {
        Self {
            view,
            offset: 0,
            id: None,
            end: Instant::now() + Duration::from_secs(30),
        }
    }
    fn part(&mut self, output: &mut Output) -> Result<bool, Error> {
        let id = match self.id {
            Some(id) => id,
            None => {
                let id = output.id()?;
                self.id = Some(id);
                id
            }
        };
        let end = (self.offset + MAX_RECORD - HEADER_BYTES).min(self.view.len());
        output.part(
            Kind::View,
            id,
            self.offset,
            self.view.len(),
            &self.view.as_bytes()[self.offset..end],
            self.end,
        )?;
        self.offset = end;
        Ok(end == self.view.len())
    }
}
fn write_loop(
    output: &mut Output,
    shared: &Arc<Shared>,
    first: Reply,
    tx: &mpsc::Sender<CtrlReq>,
) -> Result<(), Error> {
    let mut active = Some(Active::new(first));
    let binding = format!(
        "{:032x}",
        u128::from_be_bytes(shared.state.lock().unwrap().info.scope.binding.bytes())
    );
    loop {
        let generation = shared.wake.generation();
        {
            let state = shared.state.lock().unwrap();
            if state.closed {
                return state.failure.clone().map_or(Ok(()), Err);
            }
        }
        // Control work is bounded, then at least one view fragment gets a turn.
        let round = Instant::now();
        for _ in 0..8 {
            let pong = shared.state.lock().unwrap().next_pong();
            let Some((request, nonce)) = pong else {
                break;
            };
            output.control(
                format!(
                    "{{\"schema\":1,\"type\":\"pong\",\"request_id\":{},\"nonce\":{},\"binding\":\"{}\"}}",
                    request, nonce, binding
                )
                .as_bytes(),
            )?;
            if round.elapsed() >= Duration::from_millis(2) {
                break;
            }
        }
        if active.is_none() {
            // ACK can arrive before the last Write returns. Keep the accepted
            // next request as a descriptor until the old wire owner is gone.
            let dispatch = shared
                .state
                .lock()
                .unwrap()
                .pending
                .as_mut()
                .and_then(|p| p.dispatch.take());
            if let Some(request) = dispatch {
                tx.send(CtrlReq::TransportEndpoint(request))
                    .map_err(|_| error("producer-ended"))?;
            }
            let ready = {
                let mut state = shared.state.lock().unwrap();
                if let Some(p) = &state.pending {
                    match p.receiver.try_recv() {
                        Ok(view) => Some((view, p.info.get()?, p.request)),
                        Err(mpsc::TryRecvError::Disconnected) => {
                            return Err(error("producer-ended"))
                        }
                        Err(mpsc::TryRecvError::Empty) if Instant::now() >= p.until => {
                            return Err(error("producer-timeout"))
                        }
                        Err(mpsc::TryRecvError::Empty) => None,
                    }
                } else {
                    None
                }
                .map(|v| {
                    state.pending = None;
                    v
                })
            };
            if let Some((view, info, request)) = ready {
                if view.failed() || !view.starts_with('{') {
                    return Err(error("resource-limit"));
                }
                {
                    let mut state = shared.state.lock().unwrap();
                    state.info = info;
                    state.phase = Phase::Publishing;
                }
                output.control(format!("{{\"schema\":1,\"type\":\"checkpoint_result\",\"request_id\":{},\"view_epoch\":{},\"seq\":{},\"binding\":\"{}\"}}",request,info.epoch,info.seq,binding).as_bytes())?;
                active = Some(Active::new(view));
            }
        }
        if let Some(view) = &mut active {
            if view.part(output)? {
                active = None;
                let mut state = shared.state.lock().unwrap();
                // An ACK may race the last socket write; never overwrite it.
                if matches!(state.phase, Phase::Publishing) {
                    state.phase = Phase::AwaitAck(Instant::now() + Duration::from_secs(5));
                }
            }
            continue;
        }
        let wait = {
            let state = shared.state.lock().unwrap();
            if state.has_controls() {
                continue;
            }
            let due = match state.phase {
                Phase::AwaitAck(end) => Some(end),
                Phase::Capturing => state.pending.as_ref().map(|p| p.until),
                _ => None,
            };
            match due {
                Some(end) => end
                    .checked_duration_since(Instant::now())
                    .filter(|v| !v.is_zero())
                    .ok_or_else(|| {
                        error(if matches!(state.phase, Phase::Capturing) {
                            "producer-timeout"
                        } else {
                            "consumer-stalled"
                        })
                    })?,
                None => Duration::from_secs(3600),
            }
        };
        shared.wake.wait(generation, wait);
    }
}
pub fn run(
    socket: &mut Socket,
    tx: &mpsc::Sender<CtrlReq>,
    client: &Arc<Client>,
    allowance: &Allowance,
    first: Reply,
    info: Info,
    request: u64,
) -> Result<(), Error> {
    let shared = Shared::new(info, request)?;
    let mut output = socket.output()?;
    std::thread::scope(|scope| {
        let writer_shared = shared.clone();
        let writer = std::thread::Builder::new()
            .name("asd-v2-write".into())
            .stack_size(512 * 1024)
            .spawn_scoped(scope, move || {
                let shared = writer_shared;
                let result = write_loop(&mut output, &shared, first, tx);
                client.close(tx); // revoke before failure output and socket shutdown
                shared.finish(result.err());
                let failure = shared.state.lock().unwrap().failure.clone();
                if let Some(e) = failure {
                    output.failure(&e);
                }
                output.shutdown(); // wake the original reader, then release admission
            })
            .map_err(|_| error("writer-start"))?;
        let result = receive(socket, &shared, client, allowance);
        client.close(tx);
        shared.finish(result.err());
        if writer.join().is_err() {
            return Err(error("writer-ended"));
        }
        Ok(())
    })
}
