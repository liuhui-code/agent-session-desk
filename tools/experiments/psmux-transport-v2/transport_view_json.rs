// ASD original MIT. Writes only the consumed v2 projection, with borrowed text.
use super::View;
use crate::frame_text::Escaped;
use std::fmt::{self, Write};
struct Hex<'a>(&'a [u8; 16]);
impl fmt::Display for Hex<'_> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        for byte in self.0 {
            write!(f, "{byte:02x}")?
        }
        Ok(())
    }
}
struct Color(vt100::Color);
impl fmt::Display for Color {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self.0 {
            vt100::Color::Default => f.write_str("default"),
            vt100::Color::Idx(i) => write!(f, "idx:{i}"),
            vt100::Color::Rgb(r, g, b) => write!(f, "rgb:{r},{g},{b}"),
        }
    }
}
struct Tracked<'a, W: Write> {
    inner: &'a mut W,
    bytes: usize,
}
impl<W: Write> Write for Tracked<'_, W> {
    fn write_str(&mut self, s: &str) -> fmt::Result {
        self.inner.write_str(s)?;
        self.bytes = self.bytes.checked_add(s.len()).ok_or(fmt::Error)?;
        Ok(())
    }
}
pub(super) fn write(out: &mut impl Write, v: &View<'_>) -> fmt::Result {
    project(out, v, None, None)
}
pub(super) fn project(
    out: &mut impl Write,
    v: &View<'_>,
    delta: Option<(u64, &[bool; 200])>,
    mut index: Option<&mut super::line::Index>,
) -> fmt::Result {
    let mut out = Tracked {
        inner: out,
        bytes: 0,
    };
    let kind = if delta.is_some() {
        "delta"
    } else {
        "checkpoint"
    };
    let base = delta.map_or(0, |(seq, _)| seq);
    let id = v.identity;
    let m = v.meta;
    let d = &v.decoration;
    write!(out,concat!("{{\"schema\":1,\"type\":\"{}\",\"binding\":\"{}\",\"backend_epoch\":\"{}\",\"pane_epoch\":\"{}\",",
        "\"session_name\":\"{}\",\"pane_id\":{},\"view_epoch\":{},\"seq\":{},\"base_seq\":{},",
        "\"cols\":{},\"rows\":{},\"cursor_row\":{},\"cursor_col\":{},\"hide_cursor\":{},\"cursor_shape\":{},",
        "\"alternate_screen\":{},\"wants_mouse\":{},\"copy_mode\":{},\"scroll_offset\":{},\"status_message\":\"{}\""),
        kind,Hex(&id.binding),Hex(&id.backend),Hex(&id.pane_epoch),id.session,id.pane,v.epoch,v.seq,base,m.cols,m.rows,m.cursor_row,m.cursor_col,m.hide_cursor,m.cursor_shape,m.alternate,m.mouse,m.copy,m.offset,Escaped(d.status))?;
    if let Some(p)=v.program {
        write!(out,",\"output_seq\":{},\"bell_seq\":{},\"program_revision\":{},\"program_occurrence\":{},\"program_state\":{},\"program_source\":{},\"program_kind\":{},\"program_incomplete\":{},\"output_age_ms\":{}",p[0],p[1],p[2],p[3],p[4],p[5],p[6],p[7]!=0,p[8])?;
    }
    if let Some((label, cursor)) = d.prompt {
        write!(out, ",\"status_label\":{label},\"status_cursor\":{cursor}")?;
    }
    if let Some(s) = d.selection {
        write!(out,",\"selection\":{{\"start_row\":{},\"start_col\":{},\"end_row\":{},\"end_col\":{},\"mode\":\"{}\"}}",s.start_row,s.start_col,s.end_row,s.end_col,s.mode)?;
    }
    if let Some((row, col)) = d.cursor {
        write!(out, ",\"copy_cursor\":{{\"row\":{row},\"col\":{col}}}")?;
    }
    if !d.highlights.is_empty() {
        out.write_str(",\"copy_hl\":[")?;
        for (i, h) in d.highlights.iter().enumerate() {
            if i != 0 {
                out.write_char(',')?
            };
            write!(out, "[{},{},{},{}]", h[0], h[1], h[2], h[3])?;
        }
        out.write_char(']')?;
    }
    out.write_str(if delta.is_some() {
        ",\"changes\":["
    } else {
        ",\"rows_v2\":["
    })?;
    let mut comma = false;
    for (i, row) in v.cells.rows_v2.iter().enumerate() {
        if delta.is_some_and(|(_, changed)| !changed[i]) {
            continue;
        }
        if comma {
            out.write_char(',')?;
        }
        comma = true;
        let start = out.bytes;
        if delta.is_some() {
            write!(out, "{{\"row\":{i},\"runs\":[")?;
        } else {
            out.write_str("{\"runs\":[")?;
        }
        for (j, r) in row.runs.iter().enumerate() {
            if j != 0 {
                out.write_char(',')?
            };
            write!(
                out,
                "{{\"text\":\"{}\",\"fg\":\"{}\",\"bg\":\"{}\",\"flags\":{},\"width\":{}",
                Escaped(&r.text),
                Color(r.fg),
                Color(r.bg),
                r.flags,
                r.width
            )?;
            if r.ul != 0 {
                write!(out, ",\"ul\":{}", r.ul)?;
            }
            if r.ulc != vt100::Color::Default {
                write!(out, ",\"ulc\":\"{}\"", Color(r.ulc))?;
            }
            if let Some(link) = r.link.as_deref() {
                write!(out, ",\"link\":\"{}\"", Escaped(link))?;
            }
            out.write_char('}')?;
        }
        out.write_str("]}")?;
        if let Some(index) = index.as_deref_mut() {
            index.rows[i] = (start as u32, out.bytes as u32);
        }
    }
    out.write_str("]}")
}
