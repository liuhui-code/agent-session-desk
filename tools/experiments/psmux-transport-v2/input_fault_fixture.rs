// ASD original MIT. TEST ONLY: not in prepare MODULES or a normal runtime.
// Causes one real mpsc send error without replacing/closing the native writer.
use std::sync::{
    atomic::{AtomicU8, Ordering},
    mpsc,
};
static NEXT: AtomicU8 = AtomicU8::new(0);
pub fn arm(bytes: &[u8]) -> bool {
    let mode = match bytes {
        b"ASD_FAULT_SEND" => 1,
        b"ASD_FAULT_HANDLER" => 2,
        _ => return false,
    };
    NEXT.store(mode, Ordering::Release);
    true
}
pub fn send<T>(sender: &mpsc::Sender<T>, value: T) -> Result<(), mpsc::SendError<T>> {
    if NEXT
        .compare_exchange(1, 0, Ordering::AcqRel, Ordering::Acquire)
        .is_ok()
    {
        let (closed, receiver) = mpsc::channel();
        drop(receiver);
        closed.send(value)
    } else {
        sender.send(value)
    }
}
pub fn handler() -> std::io::Result<()> {
    if NEXT
        .compare_exchange(2, 0, Ordering::AcqRel, Ordering::Acquire)
        .is_ok()
    {
        Err(std::io::Error::new(
            std::io::ErrorKind::BrokenPipe,
            "private synthetic fault detail",
        ))
    } else {
        Ok(())
    }
}
