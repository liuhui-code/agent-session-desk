// ASD original MIT. Active native pane capture; VT/history remain backend-owned.
use crate::snapshot::Snapshot;
use crate::transport_view::{Decoration, Identity, Metadata, Selection, View};
use crate::types::AppState;
use crate::wire_record::Error;
use std::sync::atomic::Ordering;

pub struct Captured {
    program: Option<[u64;9]>,
    pub observed: crate::transport_view_notify::Key,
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
            program: self.program,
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
    // The legacy layout walk synchronizes every pane, including unrelated
    // busy background parsers. A single-pane view never needs that walk.
    crate::transport_capture_source::prepare(app, pane_id)?;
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
    let mut parser = crate::transport_capture_source::parser(&p.term)?;
    if parser.screen().frozen() != in_copy {
        parser.screen_mut().set_frozen(in_copy);
        if !in_copy {
            parser.screen_mut().set_scrollback(0);
        }
    }
    if in_copy {
        let offset = parser.screen().scrollback();
        if app.copy_scroll_offset != offset {
            app.asd_copy_authority.changed();
            app.copy_scroll_offset = offset;
        }
    }
    app.copy_pos_published = if in_copy { app.copy_anchor.and(app.copy_pos) } else { None };
    let copy_stamp = app.asd_copy_authority.stamp();
    let mut blank_revision = 0;
    let mut blank_offset = 0;
    let squelched = if p.squelch_until.is_some() {
        blank_revision = parser.view_revision();
        blank_offset = parser.screen().scrollback() as u64;
        let arrived = parser.take_squelch_cleared();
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
    let (meta, mut cells, revision) = if squelched {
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
            blank_revision,
        )
    } else {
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
        (meta, cells, parser.view_revision())
    };
    let program=Some(parser.program_observation().ok_or_else(||error("parser-busy"))?);
    let history = parser.screen().scrollback_filled();
    drop(parser); // Ends before metadata formatting and view encoding.
       // Change detection describes the source, including while the published
       // grid is deliberately blank during respawn squelch. It must not claim
       // blank cursor/mode metadata is the live parser's source stamp.
    let observed_meta = Metadata {
        cursor_shape: shape,
        copy: in_copy || p.copy_state.is_some(),
        offset: if squelched {
            if in_copy {
                app.copy_scroll_offset as u64
            } else {
                blank_offset
            }
        } else {
            meta.offset
        },
        ..meta
    };
    let observed = crate::transport_view_notify::Key::captured(
        &p.term,
        revision,
        observed_meta,
        copy_stamp,
        p.squelch_until,
    ).with_program(program, in_copy);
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
        crate::transport_capture_meta::highlights(app, memory, rows, cols, meta.offset as usize, history)?
    } else {
        Vec::new()
    };
    Ok(Captured {
        program,
        observed,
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
