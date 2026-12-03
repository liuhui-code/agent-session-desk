// ASD original MIT. Active native pane capture; VT/history remain backend-owned.
use crate::snapshot::Snapshot;
use crate::transport_view::{Decoration, Identity, Metadata, Selection, View};
use crate::types::AppState;
use crate::wire_record::Error;
use std::sync::atomic::Ordering;

pub struct Captured {
    pub session: String,
    pub pane: u64,
    pub meta: Metadata,
    pub status: String,
    pub prompt: Option<(usize, usize)>,
    pub selection: Option<Selection>,
    pub cursor: Option<(u16, u16)>,
    pub highlights: Vec<[u16; 4]>,
    // Drop after metadata: its single lease covers both rows and metadata.
    pub cells: Snapshot,
}
fn error(reason: &'static str) -> Error {
    Error::new("view-capture", reason, 0, 0)
}
impl Captured {
    pub fn view(
        &self,
        binding: [u8; 16],
        backend: [u8; 16],
        pane_epoch: [u8; 16],
        epoch: u64,
        seq: u64,
    ) -> View<'_> {
        View {
            identity: Identity {
                session: &self.session,
                pane: self.pane,
                binding,
                backend,
                pane_epoch,
            },
            epoch,
            seq,
            meta: self.meta,
            cells: &self.cells,
            decoration: Decoration {
                status: &self.status,
                prompt: self.prompt,
                selection: self.selection,
                cursor: self.cursor,
                highlights: &self.highlights,
            },
        }
    }
}
pub fn capture(app: &mut AppState, pane_id: u64) -> Result<Captured, Error> {
    // Validate the target before syncing existing native copy state. Never
    // silently capture whichever other pane happens to have acquired focus.
    let p = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.id as u64 != pane_id {
        return Err(error("target-mismatch"));
    }
    if p.last_cols == 0 || p.last_cols > 500 || p.last_rows == 0 || p.last_rows > 200 {
        return Err(error("bounds"));
    }
    let in_copy = app.mode.in_copy();
    crate::copy_mode::sync_copy_snapshot(app);
    crate::layout::sync_copy_freeze(app, in_copy);
    let p = app
        .windows
        .get_mut(app.active_idx)
        .and_then(|w| crate::tree::active_pane_mut(&mut w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.id as u64 != pane_id {
        return Err(error("target-mismatch"));
    }
    let (cols, rows) = (p.last_cols, p.last_rows);
    let shape = p.cursor_shape.load(Ordering::Acquire);
    let squelched = if p.squelch_until.is_some() {
        let arrived = p
            .term
            .lock()
            .map_err(|_| error("parser-unavailable"))?
            .take_squelch_cleared();
        if arrived
            || p.squelch_until
                .is_some_and(|t| std::time::Instant::now() >= t)
        {
            p.squelch_until = None;
            false
        } else {
            true
        }
    } else {
        false
    };
    let (meta, mut cells) = if squelched {
        (
            Metadata {
                cols,
                rows,
                cursor_row: 0,
                cursor_col: 0,
                cursor_shape: 0,
                hide_cursor: true,
                alternate: false,
                mouse: false,
                copy: false,
                offset: 0,
            },
            Snapshot::blank_v2(rows, cols).map_err(|_| error("resource-limit"))?,
        )
    } else {
        let parser = p.term.lock().map_err(|_| error("parser-unavailable"))?;
        let screen = parser.screen();
        let (cursor_row, cursor_col) = screen.cursor_position();
        let copy = in_copy || p.copy_state.is_some();
        let offset = if in_copy {
            app.copy_scroll_offset as u64
        } else {
            screen.scrollback() as u64
        };
        let meta = Metadata {
            cols,
            rows,
            cursor_row,
            cursor_col,
            cursor_shape: shape,
            hide_cursor: screen.hide_cursor(),
            alternate: screen.alternate_screen(),
            mouse: screen.mouse_protocol_mode() != vt100::MouseProtocolMode::None,
            copy,
            offset,
        };
        let cells =
            Snapshot::capture_v2(screen, rows, cols).map_err(|_| error("resource-limit"))?;
        (meta, cells)
    }; // Parser mutex ends before metadata formatting and view encoding.
    let memory = cells
        .metadata_budget()
        .ok_or_else(|| error("resource-limit"))?;
    let session = memory
        .text(&app.session_name)
        .map_err(|_| error("resource-limit"))?;
    let (status, prompt) = crate::transport_capture_meta::status(app, memory)?;
    let selection = if meta.copy {
        crate::transport_capture_meta::selection(app, cols, rows)
    } else {
        None
    };
    let cursor = app
        .copy_pos
        .filter(|&(r, c)| meta.copy && r < rows && c < cols);
    let highlights = if meta.copy {
        crate::transport_capture_meta::highlights(app, memory, rows, cols, meta.offset as usize)?
    } else {
        Vec::new()
    };
    Ok(Captured {
        session,
        pane: pane_id,
        meta,
        status,
        prompt: if meta.copy { prompt } else { None },
        selection,
        cursor,
        highlights,
        cells,
    })
}
