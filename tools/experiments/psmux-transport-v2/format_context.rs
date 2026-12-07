// ASD original MIT. The evaluator needs observations, not native ownership.
// Implementations decide WHERE a read or shell operation runs. A remote
// implementation must preserve lazy evaluation and validate each observation.
pub trait Context {
    fn active_idx(&self) -> usize;
    fn real_active_idx(&self) -> usize;
    fn window_count(&self) -> usize;
    fn pane_count(&self, window: usize) -> usize;
    fn find_pane(&self, pane: usize) -> Option<(usize, usize)>;
    fn clients(&self) -> Vec<u64>;
    // None means UNKNOWN KEY, never lost/stale/unavailable evidence. A failed
    // observation must fail the active format scope before returning a value.
    fn variable(&self, name: &str, window: usize, client: bool) -> Option<String>;
    fn option(&self, name: &str) -> Option<String>;
    fn shorthand(&self, code: u8, window: usize) -> String;
    fn shell(&self, command: &str, window: usize) -> String;
    fn search(&self, pattern: &str, regex: bool, insensitive: bool, window: usize) -> String;
}

// Preserve the old &AppState API's read-only deref coercions at call sites
// such as &&mut AppState. No new ownership or mutable observations are added.
macro_rules! borrowed {
    ($($mutable:tt)?) => {
        impl<T: Context + ?Sized> Context for &$($mutable)? T {
            fn active_idx(&self) -> usize { T::active_idx(&**self) }
            fn real_active_idx(&self) -> usize { T::real_active_idx(&**self) }
            fn window_count(&self) -> usize { T::window_count(&**self) }
            fn pane_count(&self, window: usize) -> usize { T::pane_count(&**self, window) }
            fn find_pane(&self, pane: usize) -> Option<(usize, usize)> { T::find_pane(&**self, pane) }
            fn clients(&self) -> Vec<u64> { T::clients(&**self) }
            fn variable(&self, name: &str, window: usize, client: bool) -> Option<String> {
                T::variable(&**self, name, window, client)
            }
            fn option(&self, name: &str) -> Option<String> { T::option(&**self, name) }
            fn shorthand(&self, code: u8, window: usize) -> String { T::shorthand(&**self, code, window) }
            fn shell(&self, command: &str, window: usize) -> String { T::shell(&**self, command, window) }
            fn search(&self, pattern: &str, regex: bool, insensitive: bool, window: usize) -> String {
                T::search(&**self, pattern, regex, insensitive, window)
            }
        }
    }
}
borrowed!();
borrowed!(mut);

#[cfg(test)]
#[path = "format_context_tests.rs"]
mod tests;
