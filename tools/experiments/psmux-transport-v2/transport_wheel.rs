// ASD original MIT. One live-mode decision, original mouse fence or copy state.
use super::{error, mouse, Request, StateApplied, Submission};
use crate::transport_copy::Applied as State;
use crate::transport_endpoint_state::Shared;
use crate::transport_input::mouse::Action;
use crate::transport_mouse_encoding::Tracking;
use crate::types::{AppState, Mode};
use crate::wire_record::Error;
use std::sync::Arc;

#[derive(Clone, Copy)]
pub struct Applied {
    pub state: State,
    pub native: bool,
    pub queued: u64,
}
pub(super) fn perform(
    app: &mut AppState, r: &mut Request, shared: &Arc<Shared>,
    snapshot: Option<Option<u32>>,
) -> Result<Submission, Error> {
    let command = r.input.mouse.ok_or_else(|| error("wheel-command"))?;
    let up = match command.event.action {
        Action::WheelUp => true, Action::WheelDown => false,
        _ => return Err(error("wheel-command")),
    };
    let (before,alternate)=crate::transport_copy::state_with_alternate(app)?;
    let current = shared.transition(|s| Ok(
        s.info.epoch==command.epoch && s.info.seq==command.seq &&
        (s.info.meta.cols,s.info.meta.rows,s.info.meta.copy,s.info.meta.offset,s.info.meta.alternate)==(before.cols,before.rows,before.copy,before.offset,alternate) &&
        s.info.copy_stamp.is_some_and(|stamp|app.asd_copy_authority.matches(stamp))
    ))?;
    if !current {return Ok(Submission::Rejected("mode-stale"));}
    if !app.mouse_enabled {return Ok(Submission::Rejected("mode-ignored"));}
    let win=&mut app.windows[app.active_idx];
    let p=crate::tree::active_pane_mut(&mut win.root,&win.active_path).ok_or_else(||error("target-missing"))?;
    if command.event.x>=p.last_cols || command.event.y>=p.last_rows {return Ok(Submission::Rejected("mouse-bounds"));}
    if !matches!(app.mode,Mode::Passthrough) && !app.mode.in_copy() {return Ok(Submission::Rejected("mode-refused"));}
    if !app.mode.in_copy() && before.offset==0 {
        let (tracking,_)=mouse::modes(p)?;
        // Only host/native evidence: no foreground-name or screen-text guess.
        let record_mode=cfg!(windows) && snapshot.flatten().is_some_and(|m|m&0x10!=0 && m&0x200==0);
        if tracking!=Tracking::None || alternate || record_mode {
            return match mouse::perform(p,r,shared,snapshot)? {
                Submission::Native(ticket,failed) => Ok(Submission::Wheel(ticket,failed,crate::transport_copy::state(app)?)),
                value => Ok(value),
            };
        }
    }
    // Modified history intent has no portable mapping in this backend. Do not
    // strip modifiers or manufacture keys, especially Enter for legacy pagers.
    if command.event.modifiers!=0 {return Ok(Submission::Rejected("mode-ignored"));}
    let pane=p.id;
    crate::transport_copy::state(app)?;
    if app.mode.in_copy() {
        // This branch of the original helper changes only copy state.
        crate::window_ops::handle_pane_scroll(app,pane,up,Some((command.event.x as i16,command.event.y as i16)));
    } else if up && app.scroll_enter_copy_mode {
        crate::copy_mode::enter_copy_mode(app);
        crate::copy_mode::scroll_copy_up(app,3);
    } else if !app.scroll_enter_copy_mode {
        crate::copy_mode::scroll_pane_scrollback(app,3,up);
    }
    r.client.check_input(app)?;
    Ok(Submission::Applied(StateApplied::Wheel(Applied{
        state:crate::transport_copy::state(app)?,native:false,queued:0,
    })))
}
