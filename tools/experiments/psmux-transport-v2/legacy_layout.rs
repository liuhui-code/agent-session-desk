// ASD original MIT. A complete legacy layout reply, owned until writer/handoff.
use crate::transport_memory::{SharedText, Text};
use crate::types::{AppState, Mode};
use std::{fmt, io};
pub enum Reply { Value(SharedText), Busy, Resource, Invalid }
impl Reply {
    pub fn result(value: io::Result<SharedText>) -> Self {
        match value {
            Ok(value) => Self::Value(value),
            Err(error) if error.kind() == io::ErrorKind::WouldBlock => Self::Busy,
            Err(error) if error.kind() == io::ErrorKind::OutOfMemory || crate::capture_text::is_limit(&error) => Self::Resource,
            Err(_) => Self::Invalid,
        }
    }
}
impl fmt::Display for Reply {
    fn fmt(&self, out: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Value(value) => fmt::Display::fmt(value, out),
            Self::Busy => out.write_str("ERROR: terminal layout parser busy"),
            Self::Resource => out.write_str("ERROR: terminal layout resource limit"),
            Self::Invalid => out.write_str("ERROR: terminal layout unavailable"),
        }
    }
}
// Native popup is semantic core storage, distinct from a transport reply.
// Transfer the single owned String at Main; no unpaid full-text clone. A
// shared owner cannot be converted and must not silently copy or replay.
pub fn native(app: &mut AppState, value: SharedText) -> bool {
    native_named(app, "dump-layout", value)
}
pub fn native_named(app: &mut AppState, title: &'static str, value: SharedText) -> bool {
    match Text::into_semantic(value) {
        Ok(content) => { popup(app, title.into(), content); true }
        Err(_) => false,
    }
}
pub fn popup(app: &mut AppState, title: String, content: String) {
    // Same pinned popup dimensions, without a Vec<&str> proportional to text
    // or u16 wrap on a single long JSON line / many lines.
    let mut width = 40usize; let mut height = 0usize;
    for line in content.lines() {
        if height == 0 { width = line.len(); } else { width = width.max(line.len()); }
        height = height.saturating_add(1);
    }
    let width = width.max(20).saturating_add(4).min(120) as u16;
    let height = height.saturating_add(2).max(5).min(u16::MAX as usize) as u16;
    app.mode = Mode::PopupMode {
        command: title, output: content, process: None, width, height,
        close_on_exit: false, popup_pane: None, scroll_offset: 0,
    };
}
