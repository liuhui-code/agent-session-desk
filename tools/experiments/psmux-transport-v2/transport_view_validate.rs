// ASD original MIT. Validates source metadata before encoding or allocating.
use super::View;
use crate::wire_record::Error;
fn error(reason: &'static str) -> Error {
    Error::new("view-encode", reason, 0, 0)
}
pub(super) fn validate(v: &View<'_>) -> Result<(), Error> {
    let id = v.identity;
    let m = v.meta;
    let d = &v.decoration;
    if id.binding == [0; 16]
        || id.backend == [0; 16]
        || id.pane_epoch == [0; 16]
        || id.session.is_empty()
        || id.session.len() > 256
        || id.session.contains(['"', '\\'])
        || id.session.chars().any(char::is_control)
    {
        return Err(error("identity"));
    }
    if v.epoch == 0 || v.seq == 0 || m.cols == 0 || m.cols > 500 || m.rows == 0 || m.rows > 200 {
        return Err(error("bounds"));
    }
    if m.cursor_row >= m.rows || m.cursor_col > m.cols {
        return Err(error("cursor-bounds"));
    }
    // Native CURSOR_SHAPE_UNSET: no DECSCUSR received, retain host default.
    // This is distinct from DECSCUSR 0, which explicitly requests a default.
    if m.cursor_shape > 6 && m.cursor_shape != 255 {
        return Err(error("cursor-shape"));
    }
    if v.cells.rows_v2.len() != m.rows as usize {
        return Err(error("row-count"));
    }
    if d.status.len() > 65536 || d.status.chars().any(char::is_control) {
        return Err(error("status"));
    }
    if !m.copy
        && (d.prompt.is_some()
            || d.selection.is_some()
            || d.cursor.is_some()
            || !d.highlights.is_empty())
    {
        return Err(error("copy-state"));
    }
    if let Some((label, cursor)) = d.prompt {
        if label > cursor
            || cursor > d.status.len()
            || !d.status.is_char_boundary(label)
            || !d.status.is_char_boundary(cursor)
        {
            return Err(error("prompt"));
        }
    }
    if let Some(s) = d.selection {
        if s.start_row > s.end_row
            || s.end_row >= m.rows
            || s.start_col >= m.cols
            || s.end_col >= m.cols
            || !matches!(s.mode, "char" | "line" | "rect")
        {
            return Err(error("selection"));
        }
    }
    if let Some((row, col)) = d.cursor {
        if row >= m.rows || col >= m.cols {
            return Err(error("copy-cursor"));
        }
    }
    if d.highlights.len() > m.cols as usize * m.rows as usize * 4 {
        return Err(error("highlights"));
    }
    for h in d.highlights {
        if h[0] >= m.rows || h[1] > h[2] || h[2] >= m.cols || h[3] > 3 {
            return Err(error("highlights"));
        }
    }
    let mut links = 0usize;
    for row in &v.cells.rows_v2 {
        if row.runs.len() > m.cols as usize {
            return Err(error("run-count"));
        }
        let mut width = 0u32;
        for r in &row.runs {
            width += u32::from(r.width);
            if width > u32::from(m.cols)
                || (r.width == 0 && !r.text.is_empty())
                || r.text.chars().any(char::is_control)
                || r.ul > 5
            {
                return Err(error("run"));
            }
            if let Some(link) = r.link.as_deref() {
                links += link.len();
                if link.len() > 4096 || links > 65536 || link.chars().any(char::is_control) {
                    return Err(error("link"));
                }
            }
        }
    }
    Ok(())
}
