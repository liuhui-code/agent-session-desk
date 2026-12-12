// ASD original MIT. Native static text retains the original allocation owners.
use crate::{capture_text::{CaptureText, MAX_LAYOUT}, transport_memory::{global, Lease, SharedText, Text}, types::{AppState, Mode}};
use std::{fmt::Write as _, sync::atomic::{AtomicUsize, Ordering}, time::Instant};
pub type Holds = [Option<Lease>; 2];
static LIVE: AtomicUsize = AtomicUsize::new(0);
static OWNERS: AtomicUsize = AtomicUsize::new(0);
pub struct Storage { _body: Holds, _title: Lease, bytes: usize }
impl Storage {
    fn new(body: Holds, title: usize) -> Result<Self, Holds> {
        let Some(cost) = title.checked_add(std::mem::size_of::<Self>() + 128) else { return Err(body); };
        let Some(extra) = global().take(cost) else { return Err(body); };
        let Some(bytes) = body.iter().flatten().try_fold(extra.bytes(), |n, p| n.checked_add(p.bytes())) else { return Err(body); };
        LIVE.fetch_add(bytes, Ordering::AcqRel); OWNERS.fetch_add(1, Ordering::AcqRel);
        Ok(Self { _body: body, _title: extra, bytes })
    }
    fn fresh(capacity: usize, title: usize) -> Option<Self> {
        if capacity > MAX_LAYOUT || title > MAX_LAYOUT { return None; }
        let cost = capacity.checked_add(title)?.checked_add(std::mem::size_of::<Self>() + 128)?;
        let extra = global().take(cost)?;
        LIVE.fetch_add(cost, Ordering::AcqRel); OWNERS.fetch_add(1, Ordering::AcqRel);
        Some(Self { _body: [None, None], _title: extra, bytes: cost })
    }
}
impl Drop for Storage {
    fn drop(&mut self) { LIVE.fetch_sub(self.bytes, Ordering::AcqRel); OWNERS.fetch_sub(1, Ordering::AcqRel); }
}
fn refusal(app: &mut AppState) -> bool {
    app.status_message = Some(("ERROR: terminal popup resource limit".into(), Instant::now(), None)); false
}
fn geometry(text: &str, limit: u16) -> (u16, u16) {
    let mut width = 40usize; let mut height = 0usize;
    for line in text.lines() {
        if height == 0 { width = line.len(); } else { width = width.max(line.len()); }
        height = height.saturating_add(1);
        if width >= 116 && height >= usize::from(limit.saturating_sub(2)) { break; }
    }
    (width.max(20).saturating_add(4).min(120) as u16,
        height.saturating_add(2).max(5).min(usize::from(limit)) as u16)
}
fn install(app: &mut AppState, title: String, text: String, storage: Storage, size: (u16, u16), close: bool) {
    app.mode = Mode::PopupMode { command: title, output: text, text_memory: Some(storage),
        process: None, width: size.0, height: size.1, close_on_exit: close, popup_pane: None, scroll_offset: 0 };
}
pub fn plain(app: &mut AppState, title: String, text: String, limit: u16) -> bool {
    if !addressable(&text) { return refusal(app); }
    let Some(storage) = Storage::fresh(text.capacity(), title.capacity()) else { return refusal(app); };
    let size = geometry(&text, limit); install(app, title, text, storage, size, false); true
}
pub fn shared(app: &mut AppState, title: String, value: SharedText, limit: u16) -> bool {
    if value.len() > MAX_LAYOUT || title.capacity() > MAX_LAYOUT || !addressable(&value) { return refusal(app); }
    let Ok((text, body)) = Text::into_semantic(value) else { return false; };
    if text.capacity() > MAX_LAYOUT { drop(text); drop(body); return refusal(app); }
    let storage = match Storage::new(body, title.capacity()) {
        Ok(storage) => storage,
        Err(body) => { drop(text); drop(body); return refusal(app); }
    };
    let size = geometry(&text, limit); install(app, title, text, storage, size, false); true
}
// The native scroll cursor is u16. Reject before replacing the current Mode,
// rather than installing text which every subsequent whole-screen read refuses.
fn addressable(text: &str) -> bool {
    text.len() <= MAX_LAYOUT && text.lines().take(usize::from(u16::MAX) + 1).count() <= usize::from(u16::MAX)
}
pub fn failed_spawn(app: &mut AppState, title: String, width: u16, height: u16) -> bool {
    const MESSAGE: &str = "Failed to start popup shell. Press 'q' or Escape to close\n";
    let Some(storage) = Storage::fresh(MESSAGE.len(), title.capacity()) else { return refusal(app); };
    install(app, title, MESSAGE.into(), storage, (width, height), true); true
}
pub fn prompt_history(app: &mut AppState) -> bool {
    fn build(app: &AppState) -> std::io::Result<SharedText> {
        if app.command_history.len() > 100 { return Err(std::io::ErrorKind::OutOfMemory.into()); }
        let mut output = CaptureText::new();
        if app.command_history.is_empty() { output.push_str("(no prompt history)\n"); }
        else { for (i, cmd) in app.command_history.iter().enumerate() {
            if i != 0 { output.push('\n'); }
            let _ = write!(output, "{}: {}", i, cmd);
            if output.failed() { break; }
        } }
        output.into_shared()
    }
    match build(app) { Ok(value) => shared(app, "show-prompt-history".into(), value, 40), Err(_) => refusal(app) }
}
pub fn drain(app: &mut AppState) -> (usize, bool) {
    let (mut count, mut changed) = crate::run_shell_jobs::drain(app, 2);
    for _ in count..2 {
        let next = app.run_shell_rx.as_ref().and_then(|rx| rx.try_recv().ok());
        let Some((title, text)) = next else { break; }; count += 1;
        if !text.is_empty() { plain(app, title, text, u16::MAX); changed = true; }
    }
    (count, changed)
}
// Legacy non-PTY exit text is appended once by the original input dispatcher.
// The replacement buffer is wholly prepaid while old text/owners are live.
pub fn append_exit(output: &mut String, memory: &mut Option<Storage>, title: usize, status: std::process::ExitStatus) -> bool {
    struct Suffix { bytes: [u8; 128], len: usize }
    impl std::fmt::Write for Suffix {
        fn write_str(&mut self, value: &str) -> std::fmt::Result {
            let end = self.len.checked_add(value.len()).filter(|n| *n <= self.bytes.len()).ok_or(std::fmt::Error)?;
            self.bytes[self.len..end].copy_from_slice(value.as_bytes()); self.len = end; Ok(())
        }
    }
    let Some(_scratch) = global().take(512) else { return false; };
    let mut suffix = Suffix { bytes: [0;128], len: 0 };
    if write!(suffix, "\n[Process exited with status: {}]", status).is_err() { return false; }
    let Some(size) = output.len().checked_add(suffix.len).filter(|n| *n <= MAX_LAYOUT) else { return false; };
    let Some(next_memory) = Storage::fresh(size, title) else { return false; };
    let mut next = String::new();
    if next.try_reserve_exact(size).is_err() || next.capacity() != size { return false; }
    next.push_str(output);
    let Ok(suffix) = std::str::from_utf8(&suffix.bytes[..suffix.len]) else { return false; };
    next.push_str(suffix);
    let previous = std::mem::replace(output, next);
    let previous_memory = std::mem::replace(memory, Some(next_memory));
    drop(previous); drop(previous_memory); true
}
pub fn stats() -> String {
    format!("native-popup-bytes={} native-popup-owners={}", LIVE.load(Ordering::Acquire), OWNERS.load(Ordering::Acquire))
}
