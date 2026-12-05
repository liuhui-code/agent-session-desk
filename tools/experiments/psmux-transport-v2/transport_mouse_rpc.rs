// ASD original MIT. Live native modes, original writer, protected real release.
use super::{error, Request, StartPhase, Submission};
use crate::native_mouse_release::Scope;
use crate::transport_endpoint_state::Shared;
use crate::transport_input::mouse::Action;
use crate::transport_mouse_encoding::{self as encoding, Encoding, Tracking};
use crate::types::Pane;
use crate::wire_record::Error;
#[cfg(not(windows))]
use std::io::Write;
use std::sync::Arc;

pub(super) fn prepare_release(p: &mut Pane, r: &mut Request) -> Result<StartPhase, Error> {
    let release = r
        .release
        .as_mut()
        .ok_or_else(|| error("mouse-release-owner"))?;
    let scope = release.scope();
    if let Some(result) = release.mode() {
        let mode = result.map_err(|_| error("mode-query-unavailable"))?;
        if !mode.fresh_for(p.child_pid) {
            return Ok(StartPhase::Rejected("mode-stale"));
        }
        return Ok(StartPhase::Ready(None));
    }
    if r.release_queried {
        return Err(error("mouse-mode-state"));
    }
    p.writer
        .query_mouse_release(release, scope)
        .map_err(|_| error("mouse-mode-unavailable"))?;
    r.release_queried = true;
    Ok(StartPhase::ReleaseQuery)
}
pub(super) fn modes(p: &Pane) -> Result<(Tracking, Encoding), Error> {
    let parser = p.live_parser();
    let guard = parser.lock().map_err(|_| error("parser-unavailable"))?;
    let screen = guard.screen();
    use vt100::{MouseProtocolEncoding as E, MouseProtocolMode as M};
    let tracking = match screen.mouse_protocol_mode() {
        M::None => Tracking::None,
        M::Press => Tracking::Press,
        M::PressRelease => Tracking::PressRelease,
        M::ButtonMotion => Tracking::ButtonMotion,
        M::AnyMotion => Tracking::AnyMotion,
    };
    let encoding = match screen.mouse_protocol_encoding() {
        E::Default => Encoding::Default,
        E::Utf8 => Encoding::Utf8,
        E::Sgr => Encoding::Sgr,
    };
    Ok((tracking, encoding))
}
pub(super) fn perform(
    p: &mut Pane,
    r: &mut Request,
    shared: &Arc<Shared>,
    snapshot: Option<Option<u32>>,
) -> Result<Submission, Error> {
    let command = r.input.mouse.ok_or_else(|| error("mouse-command"))?;
    let event = command.event;
    if p.dead || !p.accepts_input() {
        return Ok(Submission::Rejected("input-disabled"));
    }
    if event.x >= p.last_cols || event.y >= p.last_rows {
        return Ok(Submission::Rejected("mouse-bounds"));
    }
    let current = shared.transition(|s| {
        Ok(s.info.epoch == command.epoch
            && s.info.seq == command.seq
            && s.info.meta.cols == p.last_cols
            && s.info.meta.rows == p.last_rows)
    })?;
    if !current {
        return Ok(Submission::Rejected("mode-stale"));
    }
    let (tracking, encoding) = modes(p)?;
    let report = match encoding::encode(event, tracking, encoding) {
        Ok(Some(value)) => value,
        Ok(None) => return Ok(Submission::Rejected("mode-ignored")),
        Err(reason) => return Ok(Submission::Rejected(reason)),
    };
    // Native Windows retains the pinned routing authority. Non-SGR and modified
    // record fallback require separate evidence; refuse before any side effect.
    #[cfg(windows)]
    {
        let flags = if matches!(event.action, Action::WheelUp | Action::WheelDown) {
            0x4
        } else if matches!(event.action, Action::Drag | Action::Hover) {
            1
        } else {
            0
        };
        if encoding != Encoding::Sgr
            || (event.modifiers != 0 && crate::window_ops::record_bypass_applies(flags))
        {
            return Ok(Submission::Rejected("native-unsupported"));
        }
    }
    let scope = Scope::new(r.client.check_binding(), event.gesture, event.button);
    if event.action == Action::Press {
        let Some(scope) = scope else {
            return Err(error("mouse-gesture-state"));
        };
        if p.child_pid.is_none() {
            p.child_pid = p.child.process_id();
        }
        let Some(pid) = p.child_pid else {
            return Ok(Submission::Rejected("native-unsupported"));
        };
        let resource = match p
            .writer
            .reserve_mouse_release(scope, pid, shared.wake.clone())
        {
            Ok(value) => value,
            Err(crate::delivery_ledger::Refusal::Resource) => {
                return Ok(Submission::Rejected("native-capacity"))
            }
            Err(_) => return Err(error("native-unavailable")),
        };
        let installed = shared.transition(|s| Ok(s.gestures.install(scope, resource)))?;
        if installed.is_err() {
            return Ok(Submission::Rejected("native-capacity"));
        }
    } else if event.action == Action::Drag {
        let scope = scope.ok_or_else(|| error("mouse-gesture-state"))?;
        shared.transition(|s| {
            s.gestures
                .motion(scope)
                .map_err(|_| error("mouse-gesture-state"))
        })?;
    }
    let (start, actual_snapshot) = if event.action == Action::Release {
        let resource = r
            .release
            .as_mut()
            .ok_or_else(|| error("mouse-release-owner"))?;
        let (start, mode) = p
            .writer
            .begin_mouse_release(resource, scope.ok_or_else(|| error("mouse-gesture-state"))?)
            .map_err(|_| error("mouse-release-unavailable"))?;
        (start, Some(mode.mode))
    } else {
        match p.writer.begin_mouse_delivery() {
            Ok(start) => (start, snapshot),
            Err(crate::delivery_ledger::Refusal::Resource) => {
                return Ok(Submission::Rejected("native-capacity"))
            }
            Err(crate::delivery_ledger::Refusal::Unavailable) => {
                return Ok(Submission::Rejected("native-unsupported"))
            }
            Err(_) => return Err(error("native-unavailable")),
        }
    };
    start.notify(shared.wake.clone());
    let result = crate::native_mode::with_snapshot(actual_snapshot, || {
        #[cfg(not(windows))]
        {
            p.writer
                .write_all(report.bytes())
                .and_then(|_| p.writer.flush())
        }
        #[cfg(windows)]
        {
            let code = report.bytes();
            let text = std::str::from_utf8(&code[3..])
                .map_err(|_| std::io::Error::from(std::io::ErrorKind::InvalidInput))?;
            let button = text
                .split(';')
                .next()
                .and_then(|s| s.parse::<u8>().ok())
                .ok_or(std::io::ErrorKind::InvalidInput)?;
            let state = match event.action {
                Action::Release | Action::Hover => 0,
                Action::WheelUp => 120u32 << 16,
                Action::WheelDown => (-120i16 as u16 as u32) << 16,
                _ => [1, 4, 2][usize::from(event.button)],
            };
            let flags = if matches!(event.action, Action::WheelUp | Action::WheelDown) {
                4
            } else if matches!(event.action, Action::Drag | Action::Hover) {
                1
            } else {
                0
            };
            crate::window_ops::inject_mouse_combined(
                p,
                event.x as i16,
                event.y as i16,
                button,
                event.action != Action::Release,
                state,
                flags,
                "",
            );
            Ok::<_, std::io::Error>(())
        }
    });
    let ticket = p
        .writer
        .finish_text_delivery(start)
        .map_err(|_| error("native-fence-missing"))?;
    Ok(Submission::Native(ticket, result.is_err()))
}
