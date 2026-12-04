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
pub fn run(shared: &Arc<Shared>, client: &Arc<Client>, tx: &mpsc::Sender<CtrlReq>) {
    loop {
        let generation = shared.wake.generation();
        let wait = shared.transition(|state| {
            // Cell metadata alone is not a completed handoff. Native result
            // errors and elapsed stages share the same first-cause arbiter.
            if let Some(p) = &mut state.pending {
                p.poll()?;
            }
            if let Some(p) = &mut state.subscription {
                p.poll()?;
            }
            state.inputs.poll()?;
            let next = deadline(state);
            if let Some((_, reason)) = next.filter(|(at, _)| Instant::now() >= *at) {
                return Err(error(reason));
            }
            Ok(next
                .map(|(at, _)| at.saturating_duration_since(Instant::now()))
                .unwrap_or(Duration::from_secs(3600)))
        });
        let wait = match wait {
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
