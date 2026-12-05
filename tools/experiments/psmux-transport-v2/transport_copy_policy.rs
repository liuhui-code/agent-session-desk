// ASD original MIT. Admission by native copy effects, never key remapping.
use crate::transport_copy_schema::Action;
use crate::types::{AppState, Mode};
use crossterm::event::{KeyCode, KeyModifiers};

pub struct Plan {
    binding: bool,
}
impl Plan {
    // The native table clones one Command action at a time. This fixed bound
    // includes the largest accepted text and enum; it is not an RSS claim.
    pub fn binding_bytes(&self) -> usize {
        if self.binding {
            8192 + std::mem::size_of::<crate::types::Action>()
        } else {
            0
        }
    }
}
pub fn command(text: &str) -> Option<(&str, usize)> {
    if text.len() > 8192 {
        return None;
    }
    let mut parts = text.split_whitespace();
    if !matches!(parts.next()?, "send" | "send-keys") {
        return None;
    }
    let (mut x, mut count) = (false, 1);
    while let Some(part) = parts.next() {
        match part {
            "-X" if !x => x = true,
            "-N" if count == 1 => count = parts.next()?.parse().ok()?,
            name if x
                && parts.next().is_none()
                && crate::transport_copy_effect::allowed_binding(name, count) =>
            {
                return Some((name, count))
            }
            _ => return None,
        }
    }
    None
}
fn yank(name: &str) -> bool {
    matches!(
        name,
        "copy-selection"
            | "copy-selection-and-cancel"
            | "copy-selection-no-clear"
            | "copy-end-of-line"
            | "copy-end-of-line-and-cancel"
    )
}
fn binding<'a>(
    app: &'a AppState,
    key: (KeyCode, KeyModifiers),
    plan: &mut Plan,
) -> Result<Option<&'a str>, ()> {
    let Some(action) = crate::input::copy_mode_binding_ref(app, key) else {
        return Ok(None);
    };
    let crate::types::Action::Command(text) = action else {
        return Err(());
    };
    let (name, _) = command(text).ok_or(())?;
    if !app.copy_command.is_empty() && yank(name) {
        return Err(());
    }
    // These native commands invoke hook strings synchronously inside the
    // binding. An otherwise finite name must not conceal arbitrary commands
    // or extra clones outside the original bounded scope.
    let hooked = |event: &str| app.hooks.get(event).is_some_and(|v| !v.is_empty());
    if (matches!(
        name,
        "copy-selection" | "copy-selection-and-cancel" | "copy-selection-no-clear"
    ) && hooked("pane-set-clipboard"))
        || (matches!(name, "cancel" | "copy-selection-and-cancel") && hooked("pane-mode-changed"))
    {
        return Err(());
    }
    plan.binding = true;
    Ok(Some(name))
}
fn text(app: &AppState, value: &str, plan: &mut Plan) -> bool {
    // Bindings precede pending find/text-object characters in the real engine.
    // Prompt text is literal. A packet that exits copy drops its remainder.
    let mut find = app.copy_find_char_pending.is_some();
    let mut object = app.copy_text_object_pending.is_some();
    for c in value.chars() {
        let key = (KeyCode::Char(c), KeyModifiers::NONE);
        match binding(app, key, plan) {
            Err(()) => return false,
            Ok(Some("cancel")) => return true,
            Ok(Some(_)) => continue,
            Ok(None) => {}
        }
        if object {
            object = false;
            continue;
        }
        if find {
            find = false;
            continue;
        }
        if crate::config::copy_mode_default_unbound(app, key) {
            continue;
        }
        if !app.copy_command.is_empty() && matches!(c, 'y' | 'D' | 'A') {
            return false;
        }
        match c {
            '/' | '?' => return true,
            ':' if app.mode_keys != "emacs" => return true,
            'q' | ']' => return true,
            'f' | 'F' | 't' | 'T' => find = true,
            'i' | 'a' => object = true,
            _ => {}
        }
    }
    true
}
fn key(app: &AppState, value: &str, plan: &mut Plan) -> bool {
    // v2's finite key vocabulary is ASCII <=64B. Keep normalization on the
    // stack; do not allocate another body during preflight.
    if value.len() > 64 || !value.is_ascii() {
        return false;
    }
    let (name, lower) = crate::input_operation::copy_key_token(value);
    let Some(name) = name else {
        return text(app, value, plan);
    };
    let mut bytes = [0; 64];
    let name = if lower {
        for (out, b) in bytes.iter_mut().zip(name.bytes()) {
            *out = b.to_ascii_lowercase();
        }
        std::str::from_utf8(&bytes[..name.len()]).unwrap()
    } else {
        name
    };
    if let Some(key) = crate::config::parse_key_string(name) {
        match binding(app, key, plan) {
            Err(()) => return false,
            Ok(Some(_)) => return true,
            Ok(None) => {}
        }
        if crate::config::copy_mode_default_unbound(app, key) {
            return true;
        }
    }
    app.copy_command.is_empty() || !matches!(name, "enter" | "m-w")
}
pub fn preflight(app: &AppState, action: Action, value: &str) -> Option<Plan> {
    let mut plan = Plan { binding: false };
    let allowed = if matches!(app.mode, Mode::CopySearch { .. } | Mode::CopyGoto { .. }) {
        matches!(action, Action::Text | Action::Key)
    } else {
        match action {
            Action::Text => text(app, value, &mut plan),
            Action::Key => key(app, value, &mut plan),
            // A pointer promises a future yank. Unsupported external effects
            // are refused before the press, not after a doomed gesture.
            Action::Pointer(..) | Action::DragBegin(..) => app.copy_command.is_empty(),
            _ => false,
        }
    };
    allowed.then_some(plan)
}
