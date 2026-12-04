// ASD original MIT. Observe original native calls, never repeat or log errors.
use std::cell::Cell;
#[derive(Clone, Copy, Default, Debug, PartialEq, Eq)]
pub struct Summary {
    pub calls: u32,
    pub failures: u32,
}
thread_local! { static ACTIVE: Cell<Option<Summary>> = const { Cell::new(None) }; }
struct Reset;
impl Drop for Reset {
    fn drop(&mut self) {
        ACTIVE.set(None);
    }
}
pub fn run<T>(work: impl FnOnce() -> T) -> Result<(T, Summary), ()> {
    if ACTIVE.get().is_some() {
        return Err(());
    }
    ACTIVE.set(Some(Summary::default()));
    let _reset = Reset;
    let result = work();
    Ok((result, ACTIVE.get().unwrap_or_default()))
}
pub fn record<T, E>(result: Result<T, E>) -> Result<T, E> {
    if let Some(mut summary) = ACTIVE.get() {
        summary.calls = summary.calls.saturating_add(1);
        summary.failures = summary.failures.saturating_add(u32::from(result.is_err()));
        ACTIVE.set(Some(summary));
    }
    result
}
#[cfg(test)]
#[path = "resize_observation_tests.rs"]
mod tests;
