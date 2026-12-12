// ASD original MIT. Internal tab decoration has the same producer limits as
// status formats. Literal window identities survive a rejected decoration.
use crate::{capture_text::CaptureText, format_budget as budget, types::AppState, util::WinInfo};
use std::io;
fn refused() -> io::Error { io::Error::other("terminal tab metadata resource limit") }
pub fn encode(app: &AppState) -> io::Result<CaptureText> {
    let _scope = budget::Scope::enter().map_err(|_| refused())?;
    let _async = crate::format::AsyncFormatGuard::new();
    if app.windows.len() > crate::format_task_topology::MAX
        || !budget::workspace(app.windows.len().saturating_mul(std::mem::size_of::<WinInfo>())) {
        return Err(refused());
    }
    let mut windows = Vec::with_capacity(app.windows.len());
    // Collect and pay for ALL immutable fields before evaluating a format.
    // Otherwise a bad early decoration could conceal a later bad identity.
    for (i, w) in app.windows.iter().enumerate() {
        let name = crate::format_text::copy(&w.name);
        if budget::failed() { return Err(refused()); }
        windows.push(WinInfo {
            id: w.id, name, active: i == app.active_idx, activity: w.activity_flag,
            bell: w.bell_flag, last: i == app.last_window_idx,
            tab_text: String::new(), idx: app.win_display_index(i),
            ws_style: None, wsc_style: None, wsa_style: None, wsb_style: None, wsl_style: None,
        });
    }
    for (i, w) in windows.iter_mut().enumerate() {
        let local = |name: &str| crate::server::options::window_local_option(app, i, name);
        let fmt = if w.active {
            local("window-status-current-format").unwrap_or(&app.window_status_current_format)
        } else { local("window-status-format").unwrap_or(&app.window_status_format) };
        let expand = |value: &str| crate::format::expand_format_for_window(value, app, i);
        w.tab_text = expand(fmt);
        w.ws_style = local("window-status-style").map(expand);
        w.wsc_style = local("window-status-current-style").map(expand);
        w.wsa_style = local("window-status-activity-style").map(expand);
        w.wsb_style = local("window-status-bell-style").map(expand);
        w.wsl_style = local("window-status-last-style").map(expand);
        if budget::failed() { break; }
    }
    if budget::failed() {
        for w in &mut windows {
            w.tab_text = String::new();
            w.ws_style = None; w.wsc_style = None; w.wsa_style = None;
            w.wsb_style = None; w.wsl_style = None;
        }
    }
    // Serialize directly into a live leased buffer. Scope outlives both this
    // copy and all temporary WinInfo values; the returned cache owns its bytes.
    crate::frame_json::encode(&windows)
}
