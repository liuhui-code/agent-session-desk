// ASD original MIT. Scoped CONTROL evaluation never waits on a native parser.
use std::sync::{Mutex, MutexGuard, TryLockError};
pub fn acquire<T>(mutex: &Mutex<T>) -> Result<MutexGuard<'_, T>, ()> {
    if !crate::format_budget::active() { return mutex.lock().map_err(|_| ()); }
    match mutex.try_lock() {
        Ok(guard) => Ok(guard),
        Err(TryLockError::WouldBlock) => { crate::format_budget::busy(); Err(()) }
        Err(TryLockError::Poisoned(_)) => { crate::format_budget::refuse(); Err(()) }
    }
}

#[cfg(test)]
mod tests {
    #[test]
    fn busy_scope_has_no_fabricated_value_and_next_scope_can_recover() {
        let mutex = std::sync::Mutex::new(42);
        let held = mutex.lock().unwrap();
        let scope = crate::format_budget::Scope::enter().unwrap();
        assert!(super::acquire(&mutex).is_err());
        assert_eq!(scope.finish("0".into()).unwrap_err().reason, "busy");
        drop(held);
        let scope = crate::format_budget::Scope::enter().unwrap();
        assert_eq!(*super::acquire(&mutex).unwrap(), 42);
        assert_eq!(scope.finish("42".into()).unwrap(), "42");
        assert_eq!(*super::acquire(&mutex).unwrap(), 42);
    }
}
