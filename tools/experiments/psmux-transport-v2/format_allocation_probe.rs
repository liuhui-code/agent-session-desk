// ASD original MIT. Test-only observation, never a production allocator.
use std::cell::Cell;
thread_local! {
    static ACTIVE: Cell<bool> = const { Cell::new(false) };
    static MAX: Cell<usize> = const { Cell::new(0) };
}
pub(crate) fn observe(bytes: usize) {
    if ACTIVE.try_with(Cell::get).unwrap_or(false) {
        let _ = MAX.try_with(|value| value.set(value.get().max(bytes)));
    }
}
struct Reset;
impl Drop for Reset { fn drop(&mut self) { ACTIVE.with(|value| value.set(false)); } }
pub(crate) fn measure<T>(work: impl FnOnce() -> T) -> (T, usize) {
    MAX.with(|value| value.set(0));
    ACTIVE.with(|value| value.set(true));
    let reset = Reset;
    let value = work();
    drop(reset);
    (value, MAX.with(Cell::get))
}
