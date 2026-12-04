// ASD original MIT. Fixed reader/writer/supervisor, no per-message worker.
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
        let size = match socket.control(None) {
            Ok(Some(size)) => size,
            Ok(None) => {
                shared.finish(None);
                return Ok(());
            }
            Err(cause) => {
                shared.finish(Some(cause.clone()));
                return Err(cause);
            }
        };
        shared.transition(|state| {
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
                        ready: None,
                    });
                }
            }
            Ok(())
        })?;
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
    shared.state.lock().unwrap().view_until = active.as_ref().map(|v| v.end);
    shared.wake.pulse();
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
            let (pong, view_until) = {
                let mut state = shared.state.lock().unwrap();
                if state.closed {
                    return state.failure.clone().map_or(Ok(()), Err);
                }
                (state.next_pong(), state.view_until)
            };
            let Some((request, nonce)) = pong else {
                break;
            };
            output.control_until(
                format!(
                    "{{\"schema\":1,\"type\":\"pong\",\"request_id\":{},\"nonce\":{},\"binding\":\"{}\"}}",
                    request, nonce, binding
                )
                .as_bytes(),view_until,
            )?;
            if round.elapsed() >= Duration::from_millis(2) {
                break;
            }
        }
        if active.is_none() {
            // ACK can arrive before the last Write returns. Keep the accepted
            // next request as a descriptor until the old wire owner is gone.
            let dispatch = shared
                .transition(|state| Ok(state.pending.as_mut().and_then(|p| p.dispatch.take())))?;
            if let Some(request) = dispatch {
                tx.send(CtrlReq::TransportEndpoint(request))
                    .map_err(|_| error("producer-ended"))?;
            }
            let ready = shared.transition(|state| {
                Ok(if let Some(p) = &mut state.pending {
                    p.poll()?;
                    p.ready.take().map(|(view, info)| (view, info, p.request))
                } else {
                    None
                }
                .map(|v| {
                    state.pending = None;
                    v
                }))
            })?;
            if let Some((view, info, request)) = ready {
                let view = Active::new(view);
                {
                    let mut state = shared.state.lock().unwrap();
                    if state.closed {
                        return state.failure.clone().map_or(Ok(()), Err);
                    }
                    state.info = info;
                    state.phase = Phase::Publishing;
                    state.view_until = Some(view.end);
                }
                shared.wake.pulse();
                output.control_until(format!("{{\"schema\":1,\"type\":\"checkpoint_result\",\"request_id\":{},\"view_epoch\":{},\"seq\":{},\"binding\":\"{}\"}}",request,info.epoch,info.seq,binding).as_bytes(),Some(view.end))?;
                active = Some(view);
            }
        }
        if let Some(view) = &mut active {
            // Admit a new physical fragment only while the binding is open.
            // An already admitted OS Write remains bounded and may finish late.
            shared.transition(|_| Ok(()))?;
            if view.part(output)? {
                active = None;
                shared.transition(|state| {
                    state.view_until = None;
                    // An ACK may race the last socket write; never overwrite it.
                    if matches!(state.phase, Phase::Publishing) {
                        state.phase = Phase::AwaitAck(Instant::now() + Duration::from_secs(5));
                    }
                    Ok(())
                })?;
                shared.wake.pulse();
            }
            continue;
        }
        {
            let state = shared.state.lock().unwrap();
            if state.has_controls() {
                continue;
            }
        }
        // The supervisor owns mutable operation deadlines. Rechecking a copied
        // ACK/capture timer here could expire a stage that has already completed.
        shared.wake.wait(generation, Duration::from_secs(3600));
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
        let watch_shared = shared.clone();
        let watcher = std::thread::Builder::new()
            .name("asd-v2-watch".into())
            .stack_size(256 * 1024)
            .spawn_scoped(scope, move || {
                crate::transport_endpoint_watch::run(&watch_shared, client, tx)
            })
            .map_err(|_| error("supervisor-start"))?;
        let writer_shared = shared.clone();
        let writer = std::thread::Builder::new()
            .name("asd-v2-write".into())
            .stack_size(512 * 1024)
            .spawn_scoped(scope, move || {
                let shared = writer_shared;
                let result = write_loop(&mut output, &shared, first, tx);
                shared.finish(result.err());
                client.close(tx); // observe the I/O outcome before external cleanup
                let failure = shared.state.lock().unwrap().failure.clone();
                if let Some(e) = failure {
                    output.failure(&e);
                }
                output.shutdown(); // wake the original reader, then release admission
            });
        let writer = match writer {
            Ok(writer) => writer,
            Err(_) => {
                client.close(tx);
                shared.finish(Some(error("writer-start")));
                let _ = watcher.join();
                return Err(error("writer-start"));
            }
        };
        let result = receive(socket, &shared, client, allowance);
        shared.finish(result.err());
        client.close(tx);
        let writer_failed = writer.join().is_err();
        let watcher_failed = watcher.join().is_err();
        if writer_failed || watcher_failed {
            return Err(error("worker-ended"));
        }
        Ok(())
    })
}
