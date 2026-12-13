// ASD original MIT. Borrowed v2 checkpoint projection, not a VT/history owner.
use crate::capture_text::CaptureText;
use crate::snapshot::Snapshot;
use crate::wire_record::Error;

#[derive(Clone, Copy)]
pub struct Identity<'a> {
    pub session: &'a str,
    pub pane: u64,
    pub binding: [u8; 16],
    pub backend: [u8; 16],
    pub pane_epoch: [u8; 16],
}
#[derive(Clone, Copy)]
pub struct Metadata {
    pub cols: u16,
    pub rows: u16,
    pub cursor_row: u16,
    pub cursor_col: u16,
    pub cursor_shape: u8,
    pub hide_cursor: bool,
    pub alternate: bool,
    pub mouse: bool,
    pub copy: bool,
    pub offset: u64,
}
#[derive(Clone, Copy)]
pub struct Selection {
    pub start_row: u16,
    pub start_col: u16,
    pub end_row: u16,
    pub end_col: u16,
    pub mode: &'static str,
}
pub struct Decoration<'a> {
    pub status: &'a str,
    pub prompt: Option<(usize, usize)>,
    pub selection: Option<Selection>,
    pub cursor: Option<(u16, u16)>,
    pub highlights: &'a [[u16; 4]],
}
pub struct View<'a> {
    pub program: Option<[u64;9]>,
    pub identity: Identity<'a>,
    pub epoch: u64,
    pub seq: u64,
    pub meta: Metadata,
    pub decoration: Decoration<'a>,
    pub cells: &'a Snapshot,
}
#[path = "transport_view_json.rs"]
mod json;
#[path = "transport_line.rs"]
pub mod line;
#[path = "transport_view_validate.rs"]
mod validation;
struct Count(usize);
impl std::fmt::Write for Count {
    fn write_str(&mut self, text: &str) -> std::fmt::Result {
        self.0 = self.0.checked_add(text.len()).ok_or(std::fmt::Error)?;
        Ok(())
    }
}
pub fn encode(view: &View<'_>) -> Result<CaptureText, Error> {
    validation::validate(view)?;
    // Confirm complete logical size from immutable borrowed data before any
    // frame allocation or first fragment. No giant format! or legacy tree.
    let mut count = Count(0);
    json::write(&mut count, view)
        .map_err(|_| Error::new("view-encode", "length-overflow", count.0, 0))?;
    if count.0 > crate::wire_record::MAX_VIEW {
        return Err(Error::new("view-encode", "message-limit", count.0, 0));
    }
    let mut out = CaptureText::new();
    json::write(&mut out, view)
        .map_err(|_| Error::new("view-encode", "resource-limit", count.0, 0))?;
    let out = out
        .finish()
        .map_err(|_| Error::new("view-encode", "resource-limit", count.0, 0))?;
    if out.len() != count.0 {
        return Err(Error::new(
            "view-encode",
            "length-changed",
            count.0,
            out.len(),
        ));
    }
    Ok(out)
}
#[cfg(test)]
#[path = "transport_view_tests.rs"]
mod tests;

pub fn indexed(
    view: &View<'_>,
) -> Result<(crate::transport_memory::SharedText, line::Index), Error> {
    validation::validate(view)?;
    let mut count = Count(0);
    json::write(&mut count, view)
        .map_err(|_| Error::new("view-encode", "length-overflow", count.0, 0))?;
    if count.0 > crate::wire_record::MAX_VIEW {
        return Err(Error::new("view-encode", "message-limit", count.0, 0));
    }
    let mut out = CaptureText::exact(count.0)
        .map_err(|_| Error::new("view-encode", "resource-limit", count.0, 0))?;
    let mut index = line::Index::default();
    json::project(&mut out, view, None, Some(&mut index))
        .map_err(|_| Error::new("view-encode", "resource-limit", count.0, 0))?;
    let out = out
        .finish()
        .map_err(|_| Error::new("view-encode", "resource-limit", count.0, 0))?;
    if out.len() != count.0 {
        return Err(Error::new(
            "view-encode",
            "length-changed",
            count.0,
            out.len(),
        ));
    }
    Ok((
        out.into_shared()
            .map_err(|_| Error::new("view-encode", "resource-limit", 0, 0))?,
        index,
    ))
}
