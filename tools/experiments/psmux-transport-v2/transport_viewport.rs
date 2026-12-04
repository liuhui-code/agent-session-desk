// ASD original MIT. Reuse native client-size policy; no socket or second resize.
use crate::transport_endpoint_rpc::Client;
use crate::transport_input::Viewport;
use crate::types::AppState;
use crate::wire_record::Error;
use std::time::Instant;

#[derive(Clone, Copy)]
pub struct Applied {
    pub cols: u16,
    pub rows: u16,
    pub native_calls: u32,
}
fn error(reason: &'static str) -> Error {
    Error::new("viewport", reason, 0, 0)
}
pub fn apply(client: &Client, id: u64, app: &mut AppState, v: Viewport) -> Result<Applied, Error> {
    client.check_input(app)?;
    if !app.client_registry.contains_key(&id) {
        return Err(error("client-missing"));
    }
    let (_, native) = crate::resize_observation::run(|| {
        app.client_sizes.insert(id, (v.cols, v.rows));
        app.latest_client_id = Some(id);
        app.latest_size_client_id = Some(id);
        app.client_area = ratatui::layout::Rect::new(0, 0, v.cols, v.rows);
        if let Some(info) = app.client_registry.get_mut(&id) {
            info.width = v.cols;
            info.height = v.rows;
            info.last_activity = Instant::now();
        }
        crate::resize_window::refresh_dynamic_window_sizes(app);
        crate::tree::resize_all_panes(app);
    })
    .map_err(|_| error("observer-unavailable"))?;
    // Native errors may have partial effects. Never retry, roll back or report
    // parser-only dimensions as a successful OS size change.
    if native.failures != 0 {
        return Err(error("native-uncertain"));
    }
    client.check_input(app)?;
    let p = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.last_cols == 0 || p.last_cols > 500 || p.last_rows == 0 || p.last_rows > 200 {
        return Err(error("effective-size"));
    }
    Ok(Applied {
        cols: p.last_cols,
        rows: p.last_rows,
        native_calls: native.calls,
    })
}
