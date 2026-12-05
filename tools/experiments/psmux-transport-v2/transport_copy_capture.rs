// ASD original MIT. Preflight the original copy engine's selection without
// allocating text or leaving its parser at a different scrollback position.
use crate::types::{AppState, SelectionMode};
use crate::wire_record::Error;
const LIMIT: usize = 65536;
fn bad(reason: &'static str) -> Error {
    Error::new("copy", reason, 0, 0)
}
fn row_size(
    screen: &vt100::Screen,
    row: u16,
    range: std::ops::Range<u16>,
    visits: &mut usize,
) -> Result<(usize, usize), Error> {
    let (mut raw, mut trimmed) = (0usize, 0);
    for col in range {
        *visits += 1;
        if *visits > LIMIT {
            return Err(bad("selection-work-limit"));
        }
        let text = match screen.cell(row, col) {
            Some(c) if c.is_wide_continuation() => continue,
            Some(c) if c.has_contents() => c.contents(),
            _ => " ",
        };
        let next = raw
            .checked_add(text.len())
            .filter(|n| *n <= LIMIT)
            .ok_or_else(|| bad("selection-text-limit"))?;
        let end = text.trim_end().len();
        if end != 0 {
            trimmed = raw + end
        };
        raw = next;
    }
    Ok((raw, trimmed))
}
pub fn allocation(app: &mut AppState) -> Result<usize, Error> {
    let (Some(a), Some(p)) = (app.copy_anchor, app.copy_pos) else {
        return Ok(0);
    };
    let mode = app.copy_selection_mode;
    let offset = app.copy_scroll_offset;
    let aoffset =
        i64::try_from(app.copy_anchor_scroll_offset).map_err(|_| bad("selection-bounds"))?;
    let poffset = i64::try_from(app.copy_pos_scroll_offset.unwrap_or(offset))
        .map_err(|_| bad("selection-bounds"))?;
    let aa = i64::from(a.0) - aoffset;
    let pp = i64::from(p.0) - poffset;
    let top = aa.min(pp);
    let bottom = aa.max(pp);
    let total = bottom
        .checked_sub(top)
        .and_then(|n| n.checked_add(1))
        .filter(|n| *n <= LIMIT as i64)
        .ok_or_else(|| bad("selection-work-limit"))? as usize;
    let w = &mut app.windows[app.active_idx];
    let pane = crate::tree::active_pane_mut(&mut w.root, &w.active_path)
        .ok_or_else(|| bad("target-missing"))?;
    let (rows, cols) = (pane.last_rows, pane.last_cols);
    if rows == 0
        || rows > 200
        || cols == 0
        || cols > 500
        || a.0 >= rows
        || p.0 >= rows
        || a.1 >= cols
        || p.1 >= cols
    {
        return Err(bad("selection-bounds"));
    }
    let mut parser = pane.term.lock().map_err(|_| bad("parser-unavailable"))?;
    let original = parser.screen().scrollback();
    let result = (|| {
        let (mut at, mut done, mut bytes, mut maxrow, mut visits) =
            (top, 0usize, 0usize, 0usize, 0usize);
        while at <= bottom {
            parser.screen_mut().set_scrollback((-at).max(0) as usize);
            let sb =
                i64::try_from(parser.screen().scrollback()).map_err(|_| bad("selection-bounds"))?;
            let start = at.max(-sb);
            let end = bottom.min(-sb + i64::from(rows) - 1);
            if start > end {
                return Err(bad("selection-stale"));
            }
            for absolute in start..=end {
                let first = done == 0;
                let last = done + 1 == total;
                let range = match mode {
                    SelectionMode::Rect => a.1.min(p.1)..a.1.max(p.1).saturating_add(1),
                    SelectionMode::Line => 0..cols,
                    SelectionMode::Char if total == 1 => {
                        a.1.min(p.1)..a.1.max(p.1).saturating_add(1)
                    }
                    SelectionMode::Char => {
                        let (tc, bc) = if aa <= pp { (a.1, p.1) } else { (p.1, a.1) };
                        (if first { tc } else { 0 })..(if last {
                            bc.saturating_add(1)
                        } else {
                            cols
                        })
                    }
                };
                let (raw, trimmed) =
                    row_size(parser.screen(), (absolute + sb) as u16, range, &mut visits)?;
                maxrow = maxrow.max(raw);
                let add = if matches!(mode, SelectionMode::Char) && total == 1 {
                    raw
                } else {
                    trimmed
                };
                let newline = matches!(mode, SelectionMode::Line) || !last;
                bytes = bytes
                    .checked_add(add)
                    .and_then(|n| n.checked_add(usize::from(newline)))
                    .filter(|n| *n <= LIMIT)
                    .ok_or_else(|| bad("selection-text-limit"))?;
                done += 1;
            }
            at = end + 1;
        }
        if done != total {
            return Err(bad("selection-stale"));
        }
        // Native String growth, temporary row and clone overlap are prepaid.
        // Native paste buffers/registers are semantic core storage, not this
        // temporary transport lease or a claim about overall backend RSS.
        Ok(4 * bytes + 2 * maxrow + 1024)
    })();
    parser.screen_mut().set_scrollback(original);
    result
}

pub fn end_allocation(app: &mut AppState, row: u16, col: u16) -> Result<usize, Error> {
    let w = &mut app.windows[app.active_idx];
    let pane = crate::tree::active_pane_mut(&mut w.root, &w.active_path)
        .ok_or_else(|| bad("target-missing"))?;
    if row >= pane.last_rows || col >= pane.last_cols || pane.last_cols > 500 {
        return Err(bad("selection-bounds"));
    }
    let parser = pane.term.lock().map_err(|_| bad("parser-unavailable"))?;
    let (raw, trimmed) = row_size(parser.screen(), row, col..pane.last_cols, &mut 0)?;
    Ok(4 * trimmed + 2 * raw + 1024)
}
