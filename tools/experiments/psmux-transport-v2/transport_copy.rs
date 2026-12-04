// ASD original MIT. Original copy engine only; no keys, CLI or clipboard calls.
use crate::transport_copy_schema::{Action, Copy};
use crate::transport_endpoint_rpc::Client;
use crate::types::{AppState, Mode};
use crate::wire_record::Error;

#[derive(Clone, Copy)]
pub struct Applied {
    pub cols: u16,
    pub rows: u16,
    pub copy: bool,
    pub offset: u64,
}
fn error(reason: &'static str) -> Error {
    Error::new("copy-state", reason, 0, 0)
}
fn state(app: &AppState) -> Result<Applied, Error> {
    let p = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.last_cols == 0 || p.last_cols > 500 || p.last_rows == 0 || p.last_rows > 200 {
        return Err(error("bounds"));
    }
    let offset = p
        .term
        .lock()
        .map_err(|_| error("parser-unavailable"))?
        .screen()
        .scrollback() as u64;
    if app.mode.in_copy() && offset != app.copy_scroll_offset as u64 {
        return Err(error("state-uncertain"));
    }
    Ok(Applied {
        cols: p.last_cols,
        rows: p.last_rows,
        copy: app.mode.in_copy(),
        offset,
    })
}
pub fn apply(
    client: &Client,
    app: &mut AppState,
    command: Copy,
    text: &str,
) -> Result<Result<Applied, &'static str>, Error> {
    client.check_input(app)?;
    if app.sync_input || app.windows[app.active_idx].floating_focus.is_some() {
        return Ok(Err("mode-refused"));
    }
    let allowed = match command.action {
        Action::Enter => matches!(app.mode, Mode::Passthrough) || app.mode.in_copy(),
        Action::Exit => app.mode.in_copy(),
        _ => matches!(app.mode, Mode::CopyMode),
    };
    if !allowed {
        return Ok(Err("mode-refused"));
    }
    state(app)?; // known parser failure must not be hidden by native no-op helpers
    use crate::copy_mode as native;
    match command.action {
        Action::Enter => native::enter_copy_mode(app),
        Action::Exit => native::exit_copy_mode(app),
        Action::Move(x, y) => native::move_copy_cursor(app, x, y),
        Action::Anchor => native::begin_selection(app),
        Action::Clear => native::clear_selection(app),
        Action::Rectangle => native::toggle_rectangle(app),
        Action::SelectLine => native::select_line(app),
        Action::Scroll(n, true) => native::scroll_copy_up(app, n),
        Action::Scroll(n, false) => native::scroll_copy_down(app, n),
        Action::Page(up) => native::page_scroll(app, up, false),
        Action::Search(forward) => {
            app.copy_search_query = text.to_owned();
            app.copy_search_forward = forward;
            native::search_copy_mode(app, text, forward);
        }
        Action::SearchNext => native::search_next(app),
        Action::SearchPrevious => native::search_prev(app),
    }
    client.check_input(app)?;
    Ok(Ok(state(app)?))
}
