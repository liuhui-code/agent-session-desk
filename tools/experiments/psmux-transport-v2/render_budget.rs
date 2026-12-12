// ASD original MIT. Bounded internal decoration, retained through frame assembly.
use crate::format_budget::{self as budget, Scope};
use crate::server::helpers::StatusFormats;
use crate::types::AppState;
use std::borrow::Cow;
use std::fmt::Write;
const ITEMS: usize = 64;
pub fn empty(rejected: bool) -> StatusFormats {
    StatusFormats { status_format_json: Cow::Borrowed("[]"), rejected, ..Default::default() }
}
pub fn words(values: &[String]) -> Option<Vec<String>> {
    if values.is_empty() { return None; }
    if values.len() > ITEMS { budget::refuse(); return None; }
    let bytes = values.iter().try_fold(0usize, |n, value| n.checked_add(value.len()));
    if !bytes.is_some_and(|n| n <= budget::STRING)
        || !budget::workspace(values.len().saturating_mul(4 * std::mem::size_of::<String>()))
        || !budget::allocation(bytes.unwrap_or(usize::MAX)) {
        budget::refuse(); return None;
    }
    Some(values.to_vec())
}
pub fn formats(app: &AppState) -> Cow<'static, str> {
    if app.status_format.len() > ITEMS { budget::refuse(); return Cow::Borrowed("[]"); }
    let mut text = crate::format_text::Text::with_capacity(0);
    text.push('[');
    for (i, format) in app.status_format.iter().enumerate() {
        if i != 0 { text.push(','); }
        let value = crate::format::expand_format(format, app);
        let _ = write!(&mut text, "\"{}\"", crate::frame_text::Escaped(&value));
        if budget::failed() { return Cow::Borrowed("[]"); }
    }
    text.push(']'); Cow::Owned(text.into_string())
}
pub fn finish(scope: Scope, mut value: StatusFormats, literal_ok: bool) -> StatusFormats {
    let (memory, failed) = match scope.retain_render() {
        Ok(value) => value, Err(_) => return empty(true),
    };
    if failed.is_some() {
        // Keep valid literal width/terminal metadata: dropping it on an
        // unrelated style failure would change the client's cell geometry.
        let mut fallback = empty(!literal_ok);
        if literal_ok {
            fallback.client_render_options.codepoint_widths = value.client_render_options.codepoint_widths.take();
            fallback.client_render_options.terminal_overrides = value.client_render_options.terminal_overrides.take();
            fallback.client_render_options.pane_border_indicators = value.client_render_options.pane_border_indicators.take();
        }
        drop(value); // Still covered by the original live memory lease.
        fallback.memory = Some(memory); return fallback;
    }
    value.memory = Some(memory); value
}
