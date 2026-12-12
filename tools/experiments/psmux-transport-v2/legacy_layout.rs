// ASD original MIT. A complete legacy layout reply, owned until writer/handoff.
use crate::transport_memory::SharedText;
use crate::types::AppState;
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
    crate::native_popup::shared(app, title.into(), value, u16::MAX)
}
pub fn popup(app: &mut AppState, title: String, content: String) {
    crate::native_popup::plain(app, title, content, u16::MAX);
}
