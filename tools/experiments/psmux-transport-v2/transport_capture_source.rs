// ASD original MIT. Capture touches only its target; a busy parser is deferred.
use crate::types::AppState;
use crate::wire_record::Error;
use std::sync::{Arc, Mutex, MutexGuard, TryLockError};

pub fn parser(term: &Mutex<vt100::Parser>) -> Result<MutexGuard<'_, vt100::Parser>, Error> {
    term.try_lock().map_err(|e| match e {
        TryLockError::WouldBlock => Error::new("view-capture", "parser-busy", 0, 0),
        TryLockError::Poisoned(_) => Error::new("view-capture", "parser-unavailable", 0, 0),
    })
}
pub fn prepare(app: &mut AppState, pane: u64) -> Result<(), Error> {
    let copy = app.mode.in_copy();
    let p = app.windows.get_mut(app.active_idx)
        .and_then(|w| crate::tree::active_pane_mut(&mut w.root, &w.active_path))
        .filter(|p| p.id as u64 == pane)
        .ok_or_else(|| Error::new("view-capture", "target-mismatch", 0, 0))?;
    if p.writer.resize_ticket().is_some() {
        return Err(Error::new("view-capture", "parser-busy", 0, 0));
    }
    if p.writer.resize_failed() {
        return Err(Error::new("view-capture", "native-uncertain", 0, 0));
    }
    if copy && p.live_term.is_none() {
        let snapshot = parser(&p.term)?.snapshot();
        p.live_term = Some(p.term.clone());
        p.term = Arc::new(Mutex::new(snapshot));
    } else if !copy {
        p.leave_copy_snapshot();
    }
    Ok(())
}
