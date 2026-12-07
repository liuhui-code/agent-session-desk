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
        let size = match socket.message(None, client.features.0 & 16 != 0) {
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
        let size = match size {
            crate::transport_ingress::Incoming::InputStart => {
                let until = socket.input_until().ok_or_else(|| error("input-order"))?;
                shared.transition(|s| {
                    if !matches!(s.phase, Phase::Idle) {
                        return Err(error("input-baseline"));
                    }
                    s.inputs.begin(s.last_request, until)
                })?;
                shared.wake.pulse();
                continue;
            }
            crate::transport_ingress::Incoming::Input(_) => {
                crate::transport_input_runtime::receive(shared, client, socket.input_payload())?;
                shared.wake.pulse();
                continue;
            }
            crate::transport_ingress::Incoming::Control(n) => n,
        };
        shared.transition(|state| {
            let command = transport_endpoint_control::parse(
                socket.payload(size),
                state.info.scope.binding.bytes(),
                state.last_request,
            )?;
            let incoming_id = match &command {
                Control::Ping { id, .. }
                | Control::Ack { id, .. }
                | Control::Checkpoint { id }
                | Control::Update { id, .. }
                | Control::Resync { id, .. }
                | Control::Subscribe { id }
                | Control::Received { id, .. }
                | Control::Consumed { id, .. } => *id,
            };
            state.inputs.following(incoming_id);
            if client.features.0 & (64 | 128 | 256) != 0
                && state.inputs.barrier.is_some()
                && matches!(
                    command,
                    Control::Checkpoint { .. } | Control::Update { .. } | Control::Subscribe { .. }
                )
            {
                return Err(error("mutation-baseline"));
            }
            match command {
                Control::Ping { id, nonce } => {
                    state.pong(id, nonce)?;
                    state.last_request = id;
                }
                Control::Ack { id, epoch, seq } => {
                    if client.features.0 & 8192 != 0
                        && epoch <= state.ack_epoch
                        && seq <= state.ack_seq
                    {
                        state.last_request = id;
                        return Ok(());
                    }
                    if epoch != state.info.epoch
                        || seq != state.info.seq
                        || !matches!(state.phase, Phase::Publishing | Phase::AwaitAck(_))
                    {
                        return Err(error("control-order"));
                    }
                    state.ack_epoch = epoch;
                    state.ack_seq = seq;
                    if state.last_update {
                        state.resyncs = 0;
                    }
                    client.acknowledge(seq);
                    state.phase = Phase::Idle;
                    state.last_request = id;
                }
                Control::Checkpoint { id }
                | Control::Update { id, .. }
                | Control::Resync { id, .. } => {
                    let update = matches!(command, Control::Update { .. });
                    let resync = matches!(command, Control::Resync { .. });
                    if let Control::Resync { epoch, seq, .. } = command {
                        if client.features.0 & 8192 == 0
                            || epoch != state.info.epoch
                            || seq != state.info.seq
                            || state.resyncs >= 2
                            || state.pending.is_some()
                            || state.inputs.barrier.is_some()
                            || !matches!(
                                state.phase,
                                Phase::Idle | Phase::Publishing | Phase::AwaitAck(_)
                            )
                        {
                            return Err(error("resync-order"));
                        }
                    }
                    if let Control::Update { epoch, seq, .. } = command {
                        if client.features.0 & 32 == 0
                            || !matches!(state.phase, Phase::Idle)
                            || epoch != state.info.epoch
                            || seq != state.info.seq
                        {
                            return Err(error("update-baseline"));
                        }
                    }
                    if !resync && !matches!(state.phase, Phase::Idle | Phase::NeedsView) {
                        return Err(error("view-credit"));
                    }
                    let seq = state
                        .info
                        .seq
                        .checked_add(1)
                        .ok_or_else(|| error("sequence-exhausted"))?;
                    let (mut request, receiver, info) = rpc::request(
                        client,
                        false,
                        if resync || matches!(state.phase, Phase::NeedsView) {
                            state
                                .info
                                .epoch
                                .checked_add(1)
                                .ok_or_else(|| error("sequence-exhausted"))?
                        } else {
                            state.info.epoch
                        },
                        seq,
                        if resync || matches!(state.phase, Phase::NeedsView) {
                            None
                        } else {
                            Some(state.info.meta)
                        },
                        allowance.clone(),
                        Some(shared.wake.clone()),
                    )?;
                    request.update = update;
                    if resync {
                        state.resyncs += 1;
                    }
                    state.phase = Phase::Capturing;
                    state.last_request = id;
                    state.pending = Some(Pending {
                        update,
                        resync,
                        dispatch: Some(Box::new(request)),
                        receiver,
                        info,
                        request: id,
                        until: Instant::now() + Duration::from_secs(3),
                        ready: None,
                    });
                }
                Control::Subscribe { id } => {
                    if !matches!(state.phase, Phase::Idle) || state.events_started {
                        return Err(error("control-order"));
                    }
                    state.subscription = Some(crate::event_rpc::request(client, shared, id)?);
                    state.events_started = true;
                    state.last_request = id;
                }
                Control::Received { id, seq } => {
                    state.events.received(seq)?;
                    state.last_request = id;
                }
                Control::Consumed { id, seq } => {
                    state.events.consumed(seq)?;
                    state.last_request = id;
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
    client: &Client,
) -> Result<(), Error> {
    let mut active = Some(Active::new(first));
    let mut event: Option<crate::event_send::Active> = None;
    let mut initial_sent = false;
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
        for _ in 0..2 {
            let (pong, view_until) = {
                let mut state = shared.state.lock().unwrap();
                if state.closed {
                    return state.failure.clone().map_or(Ok(()), Err);
                }
                (
                    state.next_pong(),
                    match (state.view_until, state.event_until) {
                        (Some(a), Some(b)) => Some(a.min(b)),
                        (a, b) => a.or(b),
                    },
                )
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
            // The supervisor alone dispatches Main descriptors. This writer
            // only publishes results after the previous wire owner is gone.
            let subscribed = shared.transition(|s| {
                if let Some(p) = &mut s.subscription {
                    p.poll()?;
                }
                let ready = s
                    .subscription
                    .as_ref()
                    .and_then(|p| p.ready.map(|enabled| (p.request, enabled)));
                if ready.is_some() {
                    s.subscription = None;
                }
                Ok(ready)
            })?;
            if let Some((id, enabled)) = subscribed {
                output.control(format!("{{\"schema\":1,\"type\":\"event_subscription\",\"request_id\":{},\"binding\":\"{}\",\"enabled\":{}}}",id,binding,enabled).as_bytes())?;
                shared.transition(|s| {
                    s.events_confirmed = enabled;
                    if !enabled {
                        s.events_started = false;
                    }
                    Ok(())
                })?;
            }
            let ready = shared.transition(|state| {
                Ok(if let Some(p) = &mut state.pending {
                    p.poll()?;
                    p.ready
                        .take()
                        .map(|(view, info)| (view, info, p.request, p.update, p.resync))
                } else {
                    None
                }
                .map(|v| {
                    state.pending = None;
                    v
                }))
            })?;
            if let Some((view, info, request, update, resync)) = ready {
                let view = Active::new(view);
                {
                    let mut state = shared.state.lock().unwrap();
                    if state.closed {
                        return state.failure.clone().map_or(Ok(()), Err);
                    }
                    state.info = info;
                    state.last_update = update;
                    state.phase = Phase::Publishing;
                    state.view_until = Some(view.end);
                }
                shared.wake.pulse();
                output.control_until(format!("{{\"schema\":1,\"type\":\"{}\",\"request_id\":{},\"view_epoch\":{},\"seq\":{},\"binding\":\"{}\"}}",if resync {"view_resync_result"} else if update { "view_update_result" } else { "checkpoint_result" },request,info.epoch,info.seq,binding).as_bytes(),Some(view.end))?;
                active = Some(view);
            }
        }
        crate::transport_input_runtime::write(output, shared, &binding)?;
        crate::transport_view_notify::write(output, shared, client.watch.as_ref(), &binding)?;
        if initial_sent {
            let round = Instant::now();
            for _ in 0..8 {
                if event.is_none() {
                    let next = shared.transition(|s| {
                        Ok(if s.events_confirmed {
                            s.events.next()
                        } else {
                            None
                        })
                    })?;
                    if let Some((seq, item)) = next {
                        event = Some(crate::event_send::Active::new(seq, item, shared)?);
                    }
                }
                let Some(current) = &mut event else {
                    break;
                };
                if current.part(output, shared)? {
                    event = None;
                }
                if round.elapsed() >= Duration::from_millis(2) {
                    break;
                }
            }
        }
        if let Some(view) = &mut active {
            // Admit a new physical fragment only while the binding is open.
            // An already admitted OS Write remains bounded and may finish late.
            shared.transition(|_| Ok(()))?;
            if view.part(output)? {
                active = None;
                initial_sent = true;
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
            if state.has_controls()
                || state.inputs.has_work()
                || event.is_some()
                || state.events_confirmed && state.events.has_queued()
            {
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
    client.encoder.subscribe(client.id, &shared)?;
    if let Some(watch) = &client.watch {
        watch.attach(&shared);
    }
    let mut output = socket.output()?;
    let _worker_memory =
        crate::transport_worker_memory::reserve(&crate::transport_memory::global())
            .ok_or_else(|| error("resource-limit"))?;
    std::thread::scope(|scope| {
        let watch_shared = shared.clone();
        let watcher = std::thread::Builder::new()
            .name("asd-v2-watch".into())
            .stack_size(crate::transport_worker_memory::WATCH_STACK)
            .spawn_scoped(scope, move || {
                crate::transport_endpoint_watch::run(&watch_shared, client, tx)
            })
            .map_err(|_| error("supervisor-start"))?;
        let writer_shared = shared.clone();
        let writer = std::thread::Builder::new()
            .name("asd-v2-write".into())
            .stack_size(crate::transport_worker_memory::WRITER_STACK)
            .spawn_scoped(scope, move || {
                let shared = writer_shared;
                let result = write_loop(&mut output, &shared, first, client);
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
