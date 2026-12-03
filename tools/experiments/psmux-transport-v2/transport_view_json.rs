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
pub(super) fn write(out: &mut impl Write, v: &View<'_>) -> fmt::Result {
    let id = v.identity;
    let m = v.meta;
    let d = &v.decoration;
    write!(out,concat!("{{\"schema\":1,\"type\":\"checkpoint\",\"binding\":\"{}\",\"backend_epoch\":\"{}\",\"pane_epoch\":\"{}\",",
        "\"session_name\":\"{}\",\"pane_id\":{},\"view_epoch\":{},\"seq\":{},\"base_seq\":0,",
        "\"cols\":{},\"rows\":{},\"cursor_row\":{},\"cursor_col\":{},\"hide_cursor\":{},\"cursor_shape\":{},",
        "\"alternate_screen\":{},\"wants_mouse\":{},\"copy_mode\":{},\"scroll_offset\":{},\"status_message\":\"{}\""),
        Hex(&id.binding),Hex(&id.backend),Hex(&id.pane_epoch),id.session,id.pane,v.epoch,v.seq,m.cols,m.rows,m.cursor_row,m.cursor_col,m.hide_cursor,m.cursor_shape,m.alternate,m.mouse,m.copy,m.offset,Escaped(d.status))?;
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
    out.write_str(",\"rows_v2\":[")?;
    for (i, row) in v.cells.rows_v2.iter().enumerate() {
        if i != 0 {
            out.write_char(',')?
        };
        out.write_str("{\"runs\":[")?;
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
    }
    out.write_str("]}")
}
