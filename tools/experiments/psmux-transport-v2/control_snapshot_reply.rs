// ASD original MIT. Pay before copying a legacy CONTROL snapshot result.
use crate::{capture_text::MAX_LAYOUT, reply_payload::Reply, transport_memory::global};
use std::sync::mpsc::Sender;
fn refused(response: &Sender<String>) {
    // The original parse owner already includes the fixed error descriptor.
    let _ = response.send("\u{0001}ERR\u{0001}terminal resource limit".into());
}
pub fn send(response: &Sender<String>, value: &Reply) {
    if value.len() > MAX_LAYOUT { refused(response); return; }
    let Some(cost) = value.len().checked_add(std::mem::size_of::<String>() + 256) else { refused(response); return; };
    let Some(memory) = global().take(cost) else { refused(response); return; };
    if let Err(memory) = crate::control_command::retain_source_result(memory) {
        drop(memory); refused(response); return;
    }
    // Exact logical capacity; allocator/queue bookkeeping was prepaid above.
    // The original source owns the result until its write/batch retirement.
    let mut text = String::new();
    if text.try_reserve_exact(value.len()).is_err() { refused(response); return; }
    text.push_str(value);
    let _ = response.send(text);
}

// Original CONTROL wait boundary, extracted so its error cases are executable.
pub fn receive(response: &Sender<String>, receiver: &crate::reply_payload::Receiver, timeout: std::time::Duration) {
    let message = match receiver.recv_timeout(timeout) {
        Ok(value) if !value.failed() => { send(response, &value); return; }
        Ok(value) => value.failure_message().unwrap_or("ERROR: terminal resource limit"),
        Err(std::sync::mpsc::RecvTimeoutError::Timeout) => "ERROR: terminal reply wait expired",
        Err(std::sync::mpsc::RecvTimeoutError::Disconnected) => "ERROR: terminal reply producer ended",
    };
    let _ = response.send(format!("\u{0001}ERR\u{0001}{}", message.strip_prefix("ERROR: ").unwrap_or(message)));
}
