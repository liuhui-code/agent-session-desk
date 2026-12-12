// ASD original MIT. Nonblocking native snapshot reconciliation under observation.
use crate::{preview_capture, types::Pane};
use std::sync::{Arc, Mutex};
pub fn refresh(p: &mut Pane) -> Option<(usize, usize, usize, u16, u16)> {
    let live = p.live_term.as_ref()?;
    let (old_filled, old_offset, snapshot) = {
        let old = preview_capture::parser(&p.term).ok()?;
        let filled = old.screen().scrollback_filled(); let offset = old.screen().scrollback();
        let snapshot = if Arc::ptr_eq(&p.term, live) { old.snapshot() }
            else { preview_capture::parser(live).ok()?.snapshot() };
        (filled, offset, snapshot)
    };
    let filled = snapshot.screen().scrollback_filled();
    // Do not drop the old copy view until both original parsers were observed.
    // This is native semantic snapshot storage, not a transport history clone.
    p.term = Arc::new(Mutex::new(snapshot));
    Some((old_filled, old_offset, filled, p.last_rows, p.last_cols))
}
