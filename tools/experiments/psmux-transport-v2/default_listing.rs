// ASD original MIT. Reuse the bounded evaluator; no second parser or producer.
use crate::format_context::Context;
pub const PANES: &str = "#{pane_index}: [#{pane_width}x#{pane_height}#{?pane_floating_flag, #{pane_x}#,#{pane_y}#,#{pane_z},}] [history #{history_size}/#{history_limit}, #{history_bytes} bytes] #{pane_id}#{?pane_active, (active),}";
pub const ALL: &str = "#{session_name}:#{window_index}: #{pane_id} [#{pane_width}x#{pane_height}]";
pub fn render(app: &impl Context, all: bool) -> String {
    let mut text = crate::format_text::Text::with_capacity(0);
    let windows = if all { 0..app.window_count() } else { app.active_idx()..app.active_idx()+1 };
    for window in windows {
        let value = crate::format::format_list_panes(app, if all { ALL } else { PANES }, window);
        if !value.is_empty() { text.push_str(&value); text.push('\n'); }
        if crate::format_budget::failed() { break; }
    }
    text.into_string()
}
// Only the default grammar has this error contract. An arbitrary -F value,
// even one identical to an error, is user data and never goes through here.
pub fn check(value: &str) -> std::io::Result<()> {
    let value = value.trim_end_matches(['\r', '\n']);
    for reason in ["busy", "target-changed", "job-timeout", "shell-output-limit",
        "shell-unavailable", "native-observation", "closed", "evaluation-failed", "resource-limit"] {
        let error = crate::wire_record::Error::new("control-format", reason, 0, 0);
        let message = crate::control_format_result::message(&error);
        if value.strip_prefix("ERROR: ") == Some(message) {
            return Err(std::io::Error::other(message));
        }
    }
    Ok(())
}
