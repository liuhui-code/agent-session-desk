// ASD original MIT. Original native handlers in one authenticated copy scope.
use crate::transport_copy_schema::Action;
use crate::transport_endpoint_rpc::Client;
use crate::transport_endpoint_state::Shared;
use crate::types::{AppState, Mode};
use crate::wire_record::Error;
use std::sync::Arc;
fn bad(reason: &'static str) -> Error {
    Error::new("copy", reason, 0, 0)
}

#[path = "transport_copy_policy.rs"]
mod policy;
pub fn binding(app: &mut AppState, action: &crate::types::Action) -> Option<bool> {
    if !crate::transport_copy_effect::active() {
        return None;
    }
    let result = (|| {
        let crate::types::Action::Command(text) = action else {
            return Err(bad("binding-refused"));
        };
        let (name, count) = policy::command(text).ok_or_else(|| bad("binding-refused"))?;
        crate::transport_copy_effect::count(count).map_err(|_| bad("interaction-work-limit"))?;
        crate::server::run_send_keys_x(app, name, count).map_err(|_| bad("binding-failed"))
    })();
    if let Err(e) = result {
        crate::transport_copy_effect::reject(e)
    }
    Some(true)
}
pub fn apply(
    client: &Client,
    app: &mut AppState,
    shared: &Arc<Shared>,
    request: u64,
    action: Action,
    text: &str,
    gesture: u64,
    release: Option<Box<crate::transport_copy_gesture::Reservation>>,
) -> Result<Result<u64, &'static str>, Error> {
    let scope = client.check_input(app)?;
    if client.features.0 & 512 == 0 {
        return Ok(Err("mode-refused"));
    }
    let host = app.set_clipboard != "off";
    if host && !shared.transition(|s| Ok(s.events_enabled))? {
        return Ok(Err("mode-refused"));
    }
    let in_prompt = matches!(app.mode, Mode::CopySearch { .. } | Mode::CopyGoto { .. });
    let allowed = match action {
        Action::Text | Action::Key => matches!(app.mode, Mode::CopyMode) || in_prompt,
        Action::Pointer(..) => matches!(app.mode, Mode::CopyMode) && app.mouse_enabled,
        Action::DragBegin(..) => matches!(app.mode, Mode::Passthrough) && app.mouse_enabled,
        _ => false,
    };
    if !allowed {
        return Ok(Err("mode-refused"));
    }
    if action.pointer() && client.features.0 & 1024 == 0 {
        return Ok(Err("mode-refused"));
    }
    let stamp = match app.asd_copy_authority.stamp() {
        Some(stamp) => stamp,
        None => return Ok(Err("mode-stale")),
    };
    let win = &mut app.windows[app.active_idx];
    let pane = crate::tree::active_pane_mut(&mut win.root, &win.active_path)
        .ok_or_else(|| bad("target-missing"))?;
    let pane_id = pane.id;
    match action {
        Action::DragBegin(ax, ay, _, _)
            if ax as u16 >= pane.last_cols
                || ay as u16 >= pane.last_rows
                || crate::window_ops::pane_wants_click(pane) =>
        {
            return Ok(Err("mode-refused"))
        }
        Action::Pointer(0, x, y) if x as u16 >= pane.last_cols || y as u16 >= pane.last_rows => {
            return Ok(Err("mode-refused"))
        }
        _ => {}
    }
    let source = pane.writer.transport_event_source(scope, host)?;
    let starting = matches!(action, Action::Pointer(0, ..) | Action::DragBegin(..));
    let releasing = matches!(action, Action::Pointer(2, ..));
    let context = if !releasing {
        match crate::transport_copy_effect::reserve_context() {
            Ok(value) => Some(value),
            Err(_) => return Ok(Err("native-capacity")),
        }
    } else {
        None
    };
    // Context (or the original release reservation) prepays small binding/key
    // parsing temporaries. Reject the complete packet before native effects.
    let Some(plan) = policy::preflight(app, action, text) else {
        return Ok(Err("mode-refused"));
    };
    let owner = if starting {
        shared.transition(|s| {
            s.copy_gesture.cancel();
            Ok(())
        })?;
        match crate::transport_copy_gesture::Reservation::reserve(
            &source, shared, scope, gesture, stamp, host,
        ) {
            Ok(value) => Some(value),
            Err(_) => {
                shared.transition(|_| Ok(()))?;
                return Ok(Err("native-capacity"));
            }
        }
    } else {
        None
    };
    if matches!(action, Action::Pointer(1, ..))
        && !shared.transition(|s| Ok(s.copy_gesture.current(scope, gesture, stamp)))?
    {
        return Ok(Err("mode-stale"));
    }
    if releasing
        && !release
            .as_ref()
            .is_some_and(|v| v.matches(scope, gesture, stamp))
    {
        return Ok(Err("mode-stale"));
    }
    let _binding_memory = if plan.binding_bytes() == 0 {
        None
    } else {
        match crate::transport_memory::global().take(plan.binding_bytes()) {
            Some(memory) => Some(memory),
            None => return Ok(Err("native-capacity")),
        }
    };
    let work = || {
        crate::transport_copy_effect::host_policy(host);
        match action {
            Action::Text => crate::input::send_text_to_active(app, text),
            Action::Key => crate::input_operation::Input::Keys(vec![text.to_owned()], false)
                .perform(app)
                .map(|_| ()),
            Action::Pointer(kind, x, y) => {
                // Current mode was checked above: the helper cannot fall through to PTY.
                crate::window_ops::handle_pane_mouse(
                    app,
                    pane_id,
                    if kind == 1 { 32 } else { 0 },
                    x,
                    y,
                    kind != 2,
                );
                Ok(())
            }
            Action::DragBegin(ax, ay, x, y) => {
                crate::window_ops::copy_drag_begin(app, pane_id, ax, ay, x, y, false);
                Ok(())
            }
            _ => Err(std::io::ErrorKind::InvalidInput.into()),
        }
    };
    let event = if let Some(release) = release {
        crate::transport_copy_effect::run_reserved(
            source,
            shared,
            request,
            release.into_prepaid(),
            work,
        )
    } else if let Some(memory) = context {
        crate::transport_copy_effect::run_prepaid_context(source, shared, request, memory, work)
    } else {
        crate::transport_copy_effect::run(source, shared, request, work)
    }?;
    client.check_input(app)?;
    if action.pointer() && !releasing {
        let stamp = app
            .asd_copy_authority
            .stamp()
            .ok_or_else(|| bad("authority-exhausted"))?;
        shared.transition(|s| {
            if let Some(owner) = owner {
                s.copy_gesture.install(owner, stamp);
                Ok(())
            } else {
                s.copy_gesture.update(scope, gesture, stamp)
            }
        })?;
    }
    Ok(Ok(event))
}
