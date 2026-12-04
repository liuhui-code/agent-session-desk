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
    earlier(
        state.view_until.map(|at| (at, "view-send-timeout")),
        operation,
    )
}
pub fn run(shared: &Arc<Shared>, client: &Arc<Client>, tx: &mpsc::Sender<CtrlReq>) {
    loop {
        let generation = shared.wake.generation();
        let mut state = shared.state.lock().unwrap();
        if state.closed {
            return;
        }
        // A metadata Cell can be set before Main transfers its result. Inspect
        // the real nonblocking result channel; retain the paid Reply in State.
        let native_error = state.pending.as_mut().and_then(|p| p.poll().err());
        let next = deadline(&state);
        let expired = next
            .filter(|(at, _)| Instant::now() >= *at)
            .map(|(_, reason)| error(reason));
        if let Some(cause) = native_error.or(expired) {
            state.failure = Some(cause);
            state.closed = true;
            drop(state);
            client.close(tx); // revoke before waking the original reader/writer
            shared.wake.pulse();
            // Revocation is immediate. Only the writer closes the socket after
            // its bounded current record/error output. Shutting down Read here
            // can discard a racing valid request and reset away the final cause.
            // Ingress rechecks closed after its bounded record read; no new work
            // is accepted. No parallel error write or artificial truncation.
            return;
        }
        let wait = next
            .map(|(at, _)| at.saturating_duration_since(Instant::now()))
            .unwrap_or(Duration::from_secs(3600));
        drop(state);
        shared.wake.wait(generation, wait);
    }
}
