// ASD original MIT. Bounded decoration/output for original WindowDump.
// Layout capture itself is still the original producer and a separate gate.
use crate::{format_budget as budget, transport_memory::SharedText, types::AppState};
use std::{fmt, io};
pub enum Reply { Value(SharedText), Empty, Resource }
impl Reply {
    pub fn result(value: io::Result<SharedText>) -> Self {
        match value {
            Ok(value) => Self::Value(value),
            Err(error) if crate::capture_text::is_limit(&error) || error.kind() == io::ErrorKind::OutOfMemory => Self::Resource,
            Err(_) => Self::Empty, // Existing missing/invalid-preview contract.
        }
    }
}
impl fmt::Display for Reply {
    fn fmt(&self, out: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            Self::Value(value) => fmt::Display::fmt(value, out),
            Self::Empty => out.write_str("{}"),
            Self::Resource => out.write_str("ASD-VIEW-ERROR resource-limit"),
        }
    }
}
fn resource() -> io::Error { io::Error::from(io::ErrorKind::OutOfMemory) }
fn literal(app: &AppState, name: &str, default: &str) -> io::Result<String> {
    // Preserve get_option_value's priority and empty-value default, borrowing
    // before the first copy (including hidden session/global environment).
    let raw = app.user_options.get(name).or_else(|| app.environment.get(name)).map(String::as_str)
        .or_else(|| app.env_scopes.hidden_value_ref(name)).filter(|value| !value.is_empty()).unwrap_or(default);
    if !budget::allocation(raw.len()) { return Err(resource()); }
    Ok(raw.to_owned())
}
pub fn layout(value: &crate::layout::LayoutJson) -> io::Result<SharedText> {
    crate::frame_json::encode(value)?.into_shared().map_err(|_| resource())
}
pub fn state(app: &AppState, wid: usize, layout: crate::layout::LayoutJson) -> io::Result<SharedText> {
    let scope = budget::Scope::enter().map_err(|_| resource())?;
    if !budget::steps(app.windows.len()) { return Err(resource()); }
    let wi = app.windows.iter().position(|window| window.id == wid)
        .ok_or_else(|| io::Error::from(io::ErrorKind::NotFound))?;
    let border_lines = literal(app, "pane-border-lines", crate::border_lines::DEFAULT)?;
    let indicators = literal(app, "pane-border-indicators", crate::pane_border::INDICATORS_DEFAULT)?;
    let border_indicators = crate::pane_border::PaneBorderIndicators::parse(&indicators)
        .map_err(|_| io::Error::from(io::ErrorKind::InvalidInput))?;
    let _async = crate::format::AsyncFormatGuard::new();
    let mut border = crate::format::expand_format_for_window(&app.pane_border_style, app, wi);
    let mut active = crate::format::expand_format_for_window(&app.pane_active_border_style, app, wi);
    // Retain ALL temporary/field capacity until serialized or dropped. Only
    // decorations may fall back: literal geometry/options must stay exact.
    let (memory, failed) = scope.retain_render().map_err(|_| resource())?;
    if failed.is_some() { border = String::new(); active = String::new(); }
    let value = crate::types::PreviewWindowState {
        layout, border_lines, border_indicators,
        pane_border_style: Some(border), pane_active_border_style: Some(active),
        floating_pane_focused: app.windows[wi].floating_focus.is_some(),
    };
    let result = crate::frame_json::encode(&value)?.into_shared().map_err(|_| resource());
    drop(value); // Literal/decorative fields retire before their original quote.
    drop(memory);
    result
}
