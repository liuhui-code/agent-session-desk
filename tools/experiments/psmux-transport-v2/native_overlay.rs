// ASD original MIT. Main observes overlays without waiting on a PTY parser.
use crate::{capture_text::CaptureText, types::{AppState, Mode}};
use std::io;
const MAX_WORK: usize = 4 * 1024 * 1024;
const MAX_ITEMS: usize = 4096;
fn preflight(app: &AppState) -> io::Result<()> {
    let mut left = MAX_WORK;
    let mut cells = 0usize;
    let mut charge = |n: usize| -> io::Result<()> {
        left = left.checked_sub(n).ok_or(io::ErrorKind::OutOfMemory)?; Ok(())
    };
    match &app.mode {
        Mode::PopupMode { command, output, width, height, popup_pane, .. } => {
            charge(command.len())?;
            if popup_pane.is_some() {
                let cols = usize::from(width.saturating_sub(2));
                let rows = usize::from(height.saturating_sub(2));
                cells += cols * rows;
                if cols > 500 || rows > 200 || cells > 100_000 {
                    return Err(io::ErrorKind::OutOfMemory.into());
                }
            } else {
                charge(output.len())?;
                // Scroll offsets are u16. Refuse an unaddressable whole popup;
                // never truncate the text or wrap its line count into success.
                if output.lines().take(usize::from(u16::MAX) + 1).count() > usize::from(u16::MAX) {
                    return Err(io::ErrorKind::OutOfMemory.into());
                }
            }
        }
        Mode::MenuMode { menu } => {
            if menu.items.len() > MAX_ITEMS { return Err(io::ErrorKind::OutOfMemory.into()); }
            charge(menu.title.len())?;
            for item in &menu.items { charge(item.name.len())?; charge(item.command.len())?; charge(4)?; }
        }
        Mode::ConfirmMode { prompt, .. } => charge(prompt.len())?,
        Mode::CustomizeMode { options, edit_buffer, filter, .. } => {
            if options.len() > MAX_ITEMS { return Err(io::ErrorKind::OutOfMemory.into()); }
            charge(edit_buffer.len())?; charge(filter.len())?;
            for (name, value, scope) in options { charge(name.len())?; charge(value.len())?; charge(scope.len())?; }
        }
        _ => {}
    }
    if let Some(win) = app.windows.get(app.active_idx) {
        if win.floating.len() > 512 { return Err(io::ErrorKind::OutOfMemory.into()); }
        for fp in &win.floating {
            charge(fp.title.len())?; charge(fp.border.len())?;
            let cols = usize::from(fp.w.saturating_sub(2));
            let rows = usize::from(fp.h.saturating_sub(2));
            cells += cols * rows;
            if cols > 500 || rows > 200 || cells > 100_000 {
                return Err(io::ErrorKind::OutOfMemory.into());
            }
        }
    }
    if let Some((msg, since, duration)) = &app.status_message {
        let duration = duration.unwrap_or(app.display_time_ms);
        if duration == 0 || since.elapsed().as_millis() < u128::from(duration) { charge(msg.len())?; }
    }
    Ok(())
}
pub fn capture(app: &AppState, build: impl FnOnce() -> CaptureText) -> io::Result<CaptureText> {
    preflight(app)?;
    // Finite formatting stack/scratch. Output and row snapshots retain their
    // own leases after this producer returns; the global pool is unchanged.
    let _scratch = crate::transport_memory::global().take(64 * 1024)
        .ok_or(io::ErrorKind::OutOfMemory)?;
    crate::preview_capture::observe(|| {
        let value = build();
        if value.failed() { Err(io::ErrorKind::OutOfMemory.into()) } else { Ok(value) }
    })
}
