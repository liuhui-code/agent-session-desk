// ASD original MIT. One fixed supervisor; deadlines never depend on an empty
// control queue or a socket Write returning. This grants no pane/input liveness.
use crate::transport_endpoint_rpc::Client;
use crate::transport_endpoint_state::{error, Phase, Shared, State};
use crate::types::CtrlReq;
use std::sync::{mpsc, Arc};
use std::time::{Duration, Instant};

fn earlier(
    a: Option<(Instant, &'static str)>,
    b: Option<(Instant, &'static str)>,
) -> Option<(Instant, &'static str)> {
    match (a, b) {
        (Some(a), Some(b)) => Some(if a.0 <= b.0 { a } else { b }),
        (a, b) => a.or(b),
    }
}
pub fn deadline(state: &State) -> Option<(Instant, &'static str)> {
    let operation = match state.phase {
        Phase::AwaitAck(at) => Some((at, "consumer-stalled")),
        Phase::Capturing => state
            .pending
            .as_ref()
            .filter(|p| p.ready.is_none())
            .map(|p| (p.until, "producer-timeout")),
        _ => None,
    };
    let events = earlier(
        state.event_until.map(|at| (at, "event-send-timeout")),
        state
            .events
            .deadline()
            .map(|at| (at, "event-receive-timeout")),
    );
    let subscription = state
        .subscription
        .as_ref()
        .filter(|p| p.ready.is_none())
        .map(|p| (p.until, "producer-timeout"));
    earlier(
        earlier(state.inputs.deadline(), earlier(events, subscription)),
        earlier(
            state.view_until.map(|at| (at, "view-send-timeout")),
            operation,
        ),
    )
}
fn poll(state: &mut State) -> Result<Duration, crate::wire_record::Error> {
    // Cell metadata alone does not retire a stage. The handoff and first cause
    // are observed under the same short State mutex as deadline arbitration.
    if let Some(p) = &mut state.pending {
        p.poll()?;
    }
    if let Some(p) = &mut state.subscription {
        p.poll()?;
    }
    state.inputs.poll(&mut state.gestures)?;
    let next = deadline(state);
    if let Some((_, reason)) = next.filter(|(at, _)| Instant::now() >= *at) {
        return Err(error(reason));
    }
    Ok(next
        .map(|(at, _)| at.saturating_duration_since(Instant::now()))
        .unwrap_or(Duration::from_secs(3600)))
}
fn step(
    shared: &Arc<Shared>,
    tx: &mpsc::Sender<CtrlReq>,
) -> Result<Duration, crate::wire_record::Error> {
    let round = Instant::now();
    for _ in 0..8 {
        let request = shared.transition(|state| {
            poll(state)?;
            Ok(crate::transport_input_runtime::dispatch(state))
        })?;
        let Some(request) = request else {
            break;
        };
        // Original Main channel and fixed pending permits; never socket/native
        // I/O or channel send under State. Main revalidates scope before acting.
        if tx.send(request).is_err() {
            return shared.transition(|_| Err(error("producer-ended")));
        }
        if round.elapsed() >= Duration::from_millis(2) {
            break;
        }
    }
    shared.transition(|state| {
        let wait = poll(state)?;
        Ok(if crate::transport_input_runtime::dispatchable(state) {
            Duration::ZERO // bounded batch yielded with actual work remaining
        } else {
            wait
        })
    })
}
pub fn run(shared: &Arc<Shared>, client: &Arc<Client>, tx: &mpsc::Sender<CtrlReq>) {
    loop {
        let generation = shared.wake.generation();
        let wait = match step(shared, tx) {
            Ok(wait) => wait,
            Err(_) => {
                client.close(tx);
                // Only the writer may finish a bounded record/report and close
                // the socket. Read-half shutdown can reset away the last cause.
                return;
            }
        };
        shared.wake.wait(generation, wait);
    }
}
