// ASD original MIT. cfg(test), Unix-only controlled native-boundary probe.
// No env hook, user process, shell or Windows API is used by this probe.
use std::sync::atomic::{AtomicU32, AtomicU64, AtomicBool, AtomicUsize, Ordering};
static PID: AtomicU32 = AtomicU32::new(0);
static DELAY: AtomicU64 = AtomicU64::new(0);
static CALLS: AtomicUsize = AtomicUsize::new(0);
static ENTERED: AtomicBool = AtomicBool::new(false);
pub const PUBLIC_PID: u32 = 0x7fff_dead;
pub struct Hold;
impl Hold {
    pub fn new(ms: u64) -> Self {
        DELAY.store(ms, Ordering::Release); ENTERED.store(false, Ordering::Release); CALLS.store(0, Ordering::Release);
        assert_eq!(PID.swap(PUBLIC_PID, Ordering::AcqRel), 0); Self
    }
    pub fn calls(&self) -> usize { CALLS.load(Ordering::Acquire) }
    pub fn entered(&self) -> bool { ENTERED.load(Ordering::Acquire) }
}
impl Drop for Hold { fn drop(&mut self) { PID.store(0, Ordering::Release); } }
pub fn cwd(pid: u32) -> Option<String> {
    if pid != PID.load(Ordering::Acquire) || pid == 0 { return None; }
    CALLS.fetch_add(1, Ordering::AcqRel);
    ENTERED.store(true, Ordering::Release);
    std::thread::sleep(std::time::Duration::from_millis(DELAY.load(Ordering::Acquire)));
    Some("PUBLIC_NATIVE_DIR".into())
}
