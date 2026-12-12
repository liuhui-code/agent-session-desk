// ASD original MIT. Job-owned native workspace, no process-wide refresh task.
use crate::wire_record::Error;
use std::cell::Cell;
use std::time::Instant;
pub const ROWS: usize = 512;
pub const NAME: usize = 1024;
pub const UNITS: usize = 260;
// Rows/names/creation memo/tree scratch <=1MiB; UTF16/registry/path <=512KiB.
pub const BYTES: usize = 1536 * 1024;
thread_local! { static DEADLINE: Cell<Option<Instant>> = const { Cell::new(None) }; }
pub struct Scope;
fn error(reason: &'static str) -> Error { crate::format_task::error(reason) }
pub fn active() -> bool { DEADLINE.get().is_some() }
pub fn check() -> bool {
    if DEADLINE.get().is_some_and(|at| Instant::now() >= at) {
        crate::format_budget::fail(error("job-timeout")); return false;
    }
    !crate::format_budget::failed() && crate::format_budget::steps(1)
}
impl Scope {
    pub fn enter(deadline: Instant) -> Result<Self, Error> {
        if active() { return Err(error("busy")); }
        if !crate::format_budget::native_workspace() { return Err(error("resource-limit")); }
        DEADLINE.set(Some(deadline));
        let value = Self;
        if !check() { return Err(error("job-timeout")); }
        Ok(value)
    }
}
impl Drop for Scope {
    fn drop(&mut self) {
        #[cfg(windows)] crate::platform::process_info::clear_format_snapshot();
        DEADLINE.set(None);
    }
}
// Admit the native field width before either bounded projection. Keep the
// upstream whole-string casing rules (including contextual final sigma), and
// compact retained capacity. Per-row decode/case/shrink scratch is <=16KiB
// inside the prepaid 1MiB table envelope; it is never a second whole table.
pub fn name(units: &[u16]) -> Option<String> {
    if !active() || !check() { return None; }
    if units.len() > UNITS { crate::format_budget::refuse(); return None; }
    let text = String::from_utf16_lossy(units).to_lowercase();
    if text.len() > NAME { crate::format_budget::refuse(); return None; }
    Some(text.into_boxed_str().into_string())
}
pub fn utf16_length(bytes: u16) -> Option<usize> {
    (bytes != 0 && bytes % 2 == 0).then_some(usize::from(bytes / 2))
}

pub struct Rows { rows: Vec<(u32, u32, String)> }
impl Rows {
    pub fn new() -> Option<Self> {
        (active() && check()).then(|| Self { rows: Vec::with_capacity(ROWS) })
    }
    pub fn push(&mut self, pid: u32, parent: u32, units: &[u16]) -> Option<()> {
        if !check() { return None; }
        if self.rows.len() == ROWS { crate::format_budget::refuse(); return None; }
        let name = name(units)?;
        self.rows.push((pid, parent, name)); Some(())
    }
    pub fn into_inner(self) -> Vec<(u32, u32, String)> { self.rows }
}
#[cfg(test)]
#[path = "format_process_tests.rs"] mod tests;
