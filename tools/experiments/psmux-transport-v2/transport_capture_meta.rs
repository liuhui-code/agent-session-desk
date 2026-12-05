// Selection/highlight projection adapted from pinned psmux layout/copy_mode.
// MIT License
// Copyright (c) 2025 Godwin Sam Josh
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE. New capacity integration by ASD.
use crate::snapshot_memory::Budget;
use crate::transport_view::Selection;
use crate::types::{AppState, Mode, SelectionMode};
use crate::wire_record::Error;
fn error(reason: &'static str) -> Error {
    Error::new("view-capture", reason, 0, 0)
}
// Borrowed bounded metadata shared by capture and change detection. No text
// allocation, hash, elapsed-clock identity or parser scan is required here.
pub struct StatusParts<'a> {
    pub label: &'a str,
    pub input: &'a str,
    pub prompt: bool,
    pub back: usize,
}
impl StatusParts<'_> {
    pub fn len(&self) -> usize {
        self.label.len().saturating_add(self.input.len())
    }
    pub fn cursor(&self) -> Option<(usize, usize)> {
        if !self.prompt {
            return None;
        }
        let tail: usize = self
            .input
            .chars()
            .rev()
            .take(self.back)
            .map(char::len_utf8)
            .sum();
        Some((self.label.len(), self.len() - tail))
    }
}
pub fn status_parts(app: &AppState) -> StatusParts<'_> {
    let parts = match &app.mode {
        Mode::CopySearch { input, forward } => Some((
            if *forward {
                "(search down) "
            } else {
                "(search up) "
            },
            input.as_str(),
            app.copy_prompt_back,
        )),
        Mode::CopyGoto { input } => Some(("(goto line) ", input.as_str(), app.copy_prompt_back)),
        Mode::CopyCommandPrompt(p) => Some((
            p.prompts.get(p.current).map(|p| p.0.as_str()).unwrap_or(""),
            p.input.as_str(),
            0,
        )),
        _ => None,
    };
    if let Some((label, input, back)) = parts {
        return StatusParts {
            label,
            input,
            back,
            prompt: true,
        };
    }
    let text = app
        .status_message
        .as_ref()
        .filter(|(_, since, duration)| {
            let n = duration.unwrap_or(app.display_time_ms);
            n == 0 || since.elapsed().as_millis() < n as u128
        })
        .map(|(s, _, _)| s.as_str())
        .unwrap_or("");
    StatusParts {
        label: "",
        input: text,
        back: 0,
        prompt: false,
    }
}
pub fn status(
    app: &AppState,
    memory: &mut Budget,
) -> Result<(String, Option<(usize, usize)>), Error> {
    let parts = status_parts(app);
    if parts.len() > 65536
        || parts
            .label
            .chars()
            .chain(parts.input.chars())
            .any(char::is_control)
    {
        return Err(error("status-limit"));
    }
    if !parts.prompt {
        return Ok((
            memory
                .text(parts.input)
                .map_err(|_| error("resource-limit"))?,
            None,
        ));
    }
    let mut text = memory
        .text(parts.label)
        .map_err(|_| error("resource-limit"))?;
    memory
        .append(&mut text, parts.input)
        .map_err(|_| error("resource-limit"))?;
    Ok((text, parts.cursor()))
}
pub fn selection(app: &AppState, cols: u16, rows: u16) -> Option<Selection> {
    let ((ar, ac), (pr, pc)) = (app.copy_anchor?, app.copy_pos?);
    let display = |r: u16, recorded: usize| -> u16 {
        (r as i128 + app.copy_scroll_offset as i128 - recorded as i128).clamp(0, rows as i128 - 1)
            as u16
    };
    let ar = display(ar, app.copy_anchor_scroll_offset);
    let pr = display(
        pr,
        app.copy_pos_scroll_offset.unwrap_or(app.copy_scroll_offset),
    );
    let (sr, sc, er, ec, mode) = match app.copy_selection_mode {
        SelectionMode::Char => {
            let (sc, ec) = if ar <= pr { (ac, pc) } else { (pc, ac) };
            (ar.min(pr), sc, ar.max(pr), ec, "char")
        }
        SelectionMode::Rect => (ar.min(pr), ac.min(pc), ar.max(pr), ac.max(pc), "rect"),
        SelectionMode::Line => (ar.min(pr), 0, ar.max(pr), cols - 1, "line"),
    };
    Some(Selection {
        start_row: sr,
        start_col: sc,
        end_row: er,
        end_col: ec,
        mode,
    })
}
pub fn highlights(
    app: &AppState,
    memory: &mut Budget,
    rows: u16,
    cols: u16,
    offset: usize,
) -> Result<Vec<[u16; 4]>, Error> {
    let p = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    let hist = p
        .term
        .lock()
        .map_err(|_| error("parser-unavailable"))?
        .screen()
        .scrollback_filled();
    let offset = offset.min(hist);
    let mut out = Vec::new();
    let mut push = |v| {
        if out.len() >= rows as usize * cols as usize * 4 {
            return Err(error("highlight-limit"));
        };
        memory
            .push(&mut out, v)
            .map_err(|_| error("resource-limit"))
    };
    if let Some((mark, r, c)) = app.copy_mark {
        let r = r as i128 + offset as i128 - mark as i128;
        if r >= 0 && r < rows as i128 {
            push([r as u16, 0, cols - 1, crate::copy_mode::HL_MARK_LINE])?;
            push([
                r as u16,
                c.min(cols - 1),
                c.min(cols - 1),
                crate::copy_mode::HL_MARK_CELL,
            ])?;
        }
    }
    if app.copy_search_marks {
        let top = hist - offset;
        let (cr, cc) = app.copy_pos.unwrap_or((u16::MAX, 0));
        for &(r, c0, c1) in &app.copy_search_matches {
            if r < top || r >= top + rows as usize || c1 <= c0 || c0 >= cols {
                continue;
            }
            let row = (r - top) as u16;
            let last = (c1 - 1).min(cols - 1);
            let kind = if row == cr && cc >= c0 && cc <= last {
                crate::copy_mode::HL_CURRENT_MATCH
            } else {
                crate::copy_mode::HL_MATCH
            };
            push([row, c0, last, kind])?;
        }
    }
    Ok(out)
}
