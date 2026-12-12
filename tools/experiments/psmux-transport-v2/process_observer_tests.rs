// ASD original MIT. Actual Windows-only original-child handle regression.
struct OwnedObserverChild(std::process::Child);
impl Drop for OwnedObserverChild {
    fn drop(&mut self) { let _ = self.0.kill(); let _ = self.0.wait(); }
}
#[test]
fn asd_observer_does_not_lock_poisoned_child_and_retains_only_process_handle() {
    let (win, child) = spawn_live_winchild();
    let mut owned = OwnedObserverChild(child);
    let pid = owned.0.id();
    let observer = win.observe_process().unwrap();
    assert!(observer.is_alive(pid).unwrap());
    assert!(!observer.is_alive(pid.wrapping_add(1)).unwrap());
    poison_proc(&win);
    assert!(observer.is_alive(pid).unwrap(), "observer must never lock child.proc");
    drop(win);
    assert!(observer.is_alive(pid).unwrap(), "standalone fixture has no pane job");
    owned.0.kill().unwrap(); owned.0.wait().unwrap();
    assert!(!observer.is_alive(pid).unwrap());
}
#[test]
fn asd_observer_without_synchronize_right_is_unknown_not_ended() {
    use std::os::windows::io::FromRawHandle;
    let (_win, child) = spawn_live_winchild();
    let owned = OwnedObserverChild(child);
    let pid = owned.0.id();
    let raw = unsafe { OpenProcess(winapi::um::winnt::PROCESS_QUERY_LIMITED_INFORMATION, 0, pid) };
    assert!(!raw.is_null());
    let handle = unsafe { OwnedHandle::from_raw_handle(raw as _) };
    let observer = WinProcessObserver { proc: Arc::new(handle) };
    assert!(crate::ProcessObserver::is_alive(&observer, pid).is_err());
}
