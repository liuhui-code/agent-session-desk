// ASD original MIT. Bind identity to the original native writer, not labels,
// pane numbers alone, frozen parser allocations or an Agent's output.
use crate::transport_identity::{current_backend_epoch, Epoch};
use crate::transport_scope::{Scope, Seed};
use crate::types::AppState;
use crate::wire_record::Error;

fn error(reason: &'static str) -> Error {
    Error::new("identity", reason, 0, 0)
}
pub fn establish(app: &mut AppState, target: &str, pane: u64, seed: Seed) -> Result<Scope, Error> {
    if app.session_name != target || current_backend_epoch()? != Some(seed.backend) {
        return Err(error("target-mismatch"));
    }
    let p = app
        .windows
        .get_mut(app.active_idx)
        .and_then(|w| crate::tree::active_pane_mut(&mut w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.id as u64 != pane {
        return Err(error("target-mismatch"));
    }
    let epoch = p.writer.establish_transport_epoch(seed.candidate_pane)?;
    Ok(Scope {
        binding: seed.binding,
        backend: seed.backend,
        pane: epoch,
    })
}
// One guard only: the endpoint must additionally verify authentication,
// configured capabilities, local Session/Run/delete generation and credits.
pub fn check(
    app: &AppState,
    target: &str,
    pane: u64,
    connection: Epoch,
    scope: Scope,
) -> Result<(), Error> {
    if app.session_name != target
        || connection != scope.binding
        || current_backend_epoch()? != Some(scope.backend)
    {
        return Err(error("stale-scope"));
    }
    let p = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.id as u64 != pane || p.writer.transport_epoch() != Some(scope.pane) {
        return Err(error("stale-scope"));
    }
    Ok(())
}
