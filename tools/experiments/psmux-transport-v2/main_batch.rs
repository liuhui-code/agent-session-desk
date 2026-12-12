// ASD original MIT. Bounded FIFO admission before Main's existing stable sort.
use crate::transport_memory::{global, Lease};
use crate::types::CtrlReq;
use std::sync::mpsc;
pub const LIMIT: usize = 64;
pub fn reserve() -> Option<Lease> {
    // Includes old/new Vec overlap during geometric growth, the stable-sort
    // scratch, and descriptors. Payloads keep their own original owners.
    let memory = global().take(2 * LIMIT * std::mem::size_of::<CtrlReq>() + 256
        + crate::transport_main_deferred::storage_bytes() + crate::native_resize_job::storage_bytes()
        + crate::legacy_state::storage_bytes() + 256)?;
    crate::transport_memory::prepare_failure_records();
    Some(memory)
}
pub fn priority(request: &CtrlReq) -> u8 {
    match crate::control_command::peek(request) {
        CtrlReq::DumpState(..) | CtrlReq::LegacyStateResume(..) | CtrlReq::TransportCapture(..)
        | CtrlReq::TransportEndpoint(..) | CtrlReq::TransportEventSubscribe(..) | CtrlReq::TransportInput(..)
        | CtrlReq::DumpLayout(..) | CtrlReq::WindowDump(..) | CtrlReq::ListTree(..) => 1,
        _ => 0,
    }
}
pub fn collect(first: CtrlReq, rx: &mpsc::Receiver<CtrlReq>) -> Vec<CtrlReq> {
    let mut pending = vec![first];
    for _ in 1..LIMIT {
        match rx.try_recv() {
            Ok(request) => pending.push(request),
            Err(_) => break,
        }
    }
    pending
}
#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn continuous_queue_cannot_extend_one_main_turn_and_fifo_tail_survives() {
        let _paid = reserve().unwrap();
        let (tx, rx) = mpsc::channel();
        for n in 1..=LIMIT * 2 {
            tx.send(CtrlReq::FocusPane(n)).unwrap();
        }
        let batch = collect(CtrlReq::FocusPane(0), &rx);
        assert_eq!(batch.len(), LIMIT);
        for (n, request) in batch.into_iter().enumerate() {
            assert!(matches!(request, CtrlReq::FocusPane(id) if id == n));
        }
        for n in LIMIT..=LIMIT * 2 {
            assert!(matches!(rx.try_recv().unwrap(), CtrlReq::FocusPane(id) if id == n));
        }
        assert!(rx.try_recv().is_err());
    }
    #[test]
    fn disconnected_or_quiet_source_does_not_drop_first_request() {
        let _paid = reserve().unwrap();
        let (tx, rx) = mpsc::channel();
        drop(tx);
        let batch = collect(CtrlReq::FocusPane(3), &rx);
        assert_eq!(batch.len(), 1);
        assert!(matches!(batch[0], CtrlReq::FocusPane(3)));
    }
    #[test]
    fn cold_budget_refusal_precedes_registry_listener_and_session_creation() {
        struct Root(std::path::PathBuf, Option<std::ffi::OsString>);
        impl Drop for Root {
            fn drop(&mut self) {
                match &self.1 {
                    Some(v) => std::env::set_var("PSMUX_DATA_DIR", v),
                    None => std::env::remove_var("PSMUX_DATA_DIR"),
                }
                let _ = std::fs::remove_dir_all(&self.0);
            }
        }
        let stamp = std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let path =
            std::env::temp_dir().join(format!("asd-main-cold-{}-{stamp}", std::process::id()));
        std::fs::create_dir(&path).unwrap();
        let root = Root(path, std::env::var_os("PSMUX_DATA_DIR"));
        std::env::set_var("PSMUX_DATA_DIR", &root.0);
        let used = global().used.load(std::sync::atomic::Ordering::Acquire);
        let _pressure = global()
            .take(crate::transport_memory::LIMIT - used)
            .unwrap();
        let result = crate::server::run_server(
            "public-budget".into(),
            Some("owned".into()),
            None,
            None,
            None,
            None,
            None,
            None,
            Vec::new(),
        );
        assert_eq!(result.unwrap_err().kind(), std::io::ErrorKind::OutOfMemory);
        assert_eq!(
            std::fs::read_dir(&root.0).unwrap().count(),
            0,
            "failed cold admission must not publish identity/port/key or create an original shell"
        );
    }
}
