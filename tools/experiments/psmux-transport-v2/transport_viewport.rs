// ASD original MIT. Original geometry policy, applied only after native FIFO.
use crate::native_resize_plan::Plan;
use crate::transport_endpoint_rpc::Client;
use crate::transport_input::Viewport;
use crate::types::AppState;
use crate::wire_record::Error;
use std::time::Instant;
#[derive(Clone, Copy)]
pub struct Applied { pub cols: u16, pub rows: u16, pub native_calls: u32 }
fn error(reason: &'static str) -> Error { Error::new("viewport", reason, 0, 0) }
fn geometry(app: &mut AppState, id: u64, cols: u16, rows: u16) {
    app.client_sizes.insert(id, (cols, rows));
    app.latest_client_id = Some(id); app.latest_size_client_id = Some(id);
    app.client_area = ratatui::layout::Rect::new(0, 0, cols, rows);
    if let Some(info) = app.client_registry.get_mut(&id) {
        info.width = cols; info.height = rows; info.last_activity = Instant::now();
    }
    crate::resize_window::refresh_dynamic_window_sizes(app);
    crate::tree::resize_all_panes(app);
}
fn start(client: &Client, app: &mut AppState, until: Instant, work: impl FnOnce(&mut AppState))
    -> Result<Applied, Error> {
    crate::native_resize_plan::poll(app);
    let mut plan = client.resize.lock().unwrap();
    if plan.is_none() {
        *plan = Some(Plan::begin(app, client.self_weak.clone(), until, work)?);
    }
    let calls = plan.as_ref().unwrap().ready()?.ok_or_else(|| error("native-pending"))?;
    plan.take();
    let p = app.windows.get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.last_cols == 0 || p.last_cols > 500 || p.last_rows == 0 || p.last_rows > 200 {
        return Err(error("effective-size"));
    }
    Ok(Applied { cols: p.last_cols, rows: p.last_rows, native_calls: calls })
}
pub fn bind(client: &Client, id: u64, app: &mut AppState, cols: u16, rows: u16, until: Instant)
    -> Result<Applied, Error> {
    start(client, app, until, |app| {
        app.register_client_with_pid(id, false, None);
        geometry(app, id, cols, rows);
    })
}
pub fn apply(client: &Client, id: u64, app: &mut AppState, v: Viewport, until: Instant)
    -> Result<Applied, Error> {
    client.check_input(app)?;
    if !app.client_registry.contains_key(&id) { return Err(error("client-missing")); }
    let value = start(client, app, until, |app| geometry(app, id, v.cols, v.rows))?;
    client.check_input(app)?;
    Ok(value)
}
