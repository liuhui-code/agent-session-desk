// ASD original MIT. Evaluator panics must not print user format/command data.
use std::cell::Cell;
use std::sync::{Once, atomic::{AtomicUsize, Ordering}};
thread_local! { static ACTIVE: Cell<bool> = const { Cell::new(false) }; }
static INSTALLED: Once = Once::new();
static REFUSED: AtomicUsize = AtomicUsize::new(0);
pub fn install() {
    INSTALLED.call_once(|| {
        let original = std::panic::take_hook();
        std::panic::set_hook(Box::new(move |info| {
            if ACTIVE.try_with(Cell::get).unwrap_or(false) { REFUSED.fetch_add(1, Ordering::Relaxed); }
            else { original(info); }
        }));
    });
}
pub fn guarded<T>(work: impl FnOnce() -> T) -> T {
    struct Restore(bool);
    impl Drop for Restore { fn drop(&mut self) { ACTIVE.set(self.0); } }
    let _restore = Restore(ACTIVE.replace(true));
    work()
}
