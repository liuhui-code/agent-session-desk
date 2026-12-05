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
    pub yank: Option<u64>,
}
fn error(reason: &'static str) -> Error {
    Error::new("copy-state", reason, 0, 0)
}
pub(crate) fn state(app:&AppState)->Result<Applied,Error>{state_with_alternate(app).map(|v|v.0)}
pub(crate) fn state_with_alternate(app: &AppState) -> Result<(Applied,bool), Error> {
    let p = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .ok_or_else(|| error("target-missing"))?;
    if p.last_cols == 0 || p.last_cols > 500 || p.last_rows == 0 || p.last_rows > 200 {
        return Err(error("bounds"));
    }
    let parser=p.term.lock().map_err(|_|error("parser-unavailable"))?;
    let offset=parser.screen().scrollback() as u64;
    let alternate=parser.screen().alternate_screen();
    drop(parser);
    if app.mode.in_copy() && offset != app.copy_scroll_offset as u64 {
        return Err(error("state-uncertain"));
    }
    Ok((Applied {
        cols: p.last_cols,
        rows: p.last_rows,
        copy: app.mode.in_copy(),
        offset,
        yank: None,
    },alternate))
}
pub fn apply(
    client: &Client,
    app: &mut AppState,
    command: Copy,
    text: &str,
    shared: &std::sync::Arc<crate::transport_endpoint_state::Shared>,
    request: u64,
    release: Option<Box<crate::transport_copy_gesture::Reservation>>,
) -> Result<Result<Applied, &'static str>, Error> {
    client.check_input(app)?;
    // Ordered cancellation consumes only this binding's original prepaid
    // owner. No mouse helper, clipboard, PTY, authority bump or peer mutation.
    // Main installs press before its receipt; client may cancel only after that
    // receipt/credit, so a late press cannot revive the retired reservation.
    if matches!(command.action, Action::Pointer(3, 0, 0)) {
        if release.is_none() { return Ok(Err("mode-refused")); }
        drop(release);
        let mut value = state(app)?;
        value.yank = Some(0);
        return Ok(Ok(value));
    }
    let current = shared.transition(|s| {
        Ok(s.info.copy_stamp.is_some_and(|stamp| app.asd_copy_authority.matches(stamp)))
    })?;
    if app.sync_input || app.windows[app.active_idx].floating_focus.is_some() {
        return Ok(Err("mode-refused"));
    }
    if command.action.interaction() {
        if !current {
            return Ok(Err("mode-stale"));
        }
        state(app)?;
        return match crate::transport_copy_interaction::apply(
            client,
            app,
            shared,
            request,
            command.action,
            text,
            command.gesture,
            release,
        )? {
            Ok(event) => {
                let mut value = state(app)?;
                value.yank = Some(event);
                Ok(Ok(value))
            }
            Err(reason) => Ok(Err(reason)),
        };
    }
    let allowed = match command.action {
        Action::Enter => matches!(app.mode, Mode::Passthrough) || app.mode.in_copy(),
        Action::Exit => app.mode.in_copy(),
        _ => matches!(app.mode, Mode::CopyMode),
    };
    if !allowed {
        return Ok(Err("mode-refused"));
    }
    if !current {
        return Ok(Err("mode-stale"));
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
        _ => return Err(error("command")),
    }
    client.check_input(app)?;
    Ok(Ok(state(app)?))
}
