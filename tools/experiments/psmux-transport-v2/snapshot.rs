// Adapted cell projection from the fixed psmux layout.rs; budget integration by ASD.
// MIT License
//
// Copyright (c) 2025 Godwin Sam Josh
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

use crate::snapshot_memory::Budget;
use vt100::{Color, Screen};

pub struct Run {
    pub text: String,
    pub fg: Color,
    pub bg: Color,
    pub flags: u8,
    pub width: u16,
    pub link: Option<String>,
    pub ul: u8,
    pub ulc: Color,
}
pub struct Row {
    pub runs: Vec<Run>,
}
pub struct CopyCell {
    pub text: String,
    pub fg: Color,
    pub bg: Color,
    pub bold: bool,
    pub italic: bool,
    pub underline: bool,
    pub inverse: bool,
    pub dim: bool,
    pub blink: bool,
    pub hidden: bool,
    pub strikethrough: bool,
    pub width: u16,
}
pub struct Snapshot {
    pub rows_v2: Vec<Row>,
    pub content: Vec<Vec<CopyCell>>,
    _memory: Option<Budget>,
}
#[derive(PartialEq, Eq)]
struct Style {
    fg: Color,
    bg: Color,
    flags: u8,
    link: u32,
    ul: u8,
    ulc: Color,
}
fn flags(cell: &vt100::Cell) -> u8 {
    (cell.dim() as u8)
        | ((cell.bold() as u8) << 1)
        | ((cell.italic() as u8) << 2)
        | ((cell.underline() as u8) << 3)
        | ((cell.inverse() as u8) << 4)
        | ((cell.blink() as u8) << 5)
        | ((cell.hidden() as u8) << 6)
        | ((cell.strikethrough() as u8) << 7)
}
fn style(palette: Option<&vt100::ColourPalette>, cell: Option<&vt100::Cell>) -> Style {
    let resolve = |c| palette.map_or(c, |p| p.resolve(c));
    match cell {
        Some(c) => Style {
            fg: resolve(c.fgcolor()),
            bg: resolve(c.bgcolor()),
            flags: flags(c),
            link: c.hyperlink_id(),
            ul: c.underline_style().sgr_subparam(),
            ulc: resolve(c.underline_color()),
        },
        None => Style {
            fg: Color::Default,
            bg: Color::Default,
            flags: 0,
            link: 0,
            ul: 0,
            ulc: Color::Default,
        },
    }
}
impl Snapshot {
    pub fn empty() -> Self {
        Self {
            rows_v2: Vec::new(),
            content: Vec::new(),
            _memory: None,
        }
    }
    pub fn capture(
        screen: &Screen,
        rows: u16,
        cols: u16,
        want_rows: bool,
        need_content: bool,
    ) -> Result<Self, ()> {
        if !want_rows && !need_content {
            return Ok(Self::empty());
        }
        let palette = screen.colour_palette();
        let mut memory = Budget::new();
        let mut value = Self::empty();
        for r in 0..rows {
            let mut runs: Vec<Run> = Vec::new();
            let mut cells = Vec::new();
            let mut previous = None;
            let mut c = 0u16;
            while c < cols {
                let cell = screen.cell(r, c);
                let text = cell
                    .map(|c| c.contents())
                    .filter(|t| !t.is_empty())
                    .unwrap_or(" ");
                let width = if cell.is_some_and(|c| c.is_wide()) {
                    2
                } else {
                    1
                };
                let current = style(palette, cell);
                if want_rows {
                    if previous.as_ref() == Some(&current) {
                        let last = runs.last_mut().unwrap();
                        memory.append(&mut last.text, text)?;
                        last.width += width;
                    } else {
                        let link = if current.link != 0 {
                            screen
                                .hyperlink_uri(current.link)
                                .map(|value| memory.text(value))
                                .transpose()?
                        } else {
                            None
                        };
                        let text = memory.text(text)?;
                        memory.push(
                            &mut runs,
                            Run {
                                text,
                                fg: current.fg,
                                bg: current.bg,
                                flags: current.flags,
                                width,
                                link,
                                ul: current.ul,
                                ulc: current.ulc,
                            },
                        )?;
                    }
                }
                if need_content {
                    let f = current.flags;
                    let text = memory.text(text)?;
                    memory.push(
                        &mut cells,
                        CopyCell {
                            text,
                            fg: current.fg,
                            bg: current.bg,
                            bold: f & 2 != 0,
                            italic: f & 4 != 0,
                            underline: f & 8 != 0,
                            inverse: f & 16 != 0,
                            dim: f & 1 != 0,
                            blink: f & 32 != 0,
                            hidden: f & 64 != 0,
                            strikethrough: f & 128 != 0,
                            width,
                        },
                    )?;
                }
                previous = Some(current);
                c = c.saturating_add(width);
            }
            if want_rows {
                memory.push(&mut value.rows_v2, Row { runs })?;
            }
            if need_content {
                memory.push(&mut value.content, cells)?;
            }
        }
        value._memory = Some(memory);
        Ok(value)
    }
}
#[cfg(test)]
#[path = "snapshot_tests.rs"]
mod tests;
