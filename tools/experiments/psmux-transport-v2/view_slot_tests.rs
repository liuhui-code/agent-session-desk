use super::*;
use crate::transport_memory::{copy, resource_error};

#[test]
fn latest_snapshots_coalesce_but_the_first_terminal_reason_is_final() {
    let mut slot = Slot::new();
    assert!(slot.offer(copy("{\"screen\":1}").unwrap()));
    assert!(!slot.offer(copy("{\"screen\":2}").unwrap()));
    let mut wire = Vec::new();
    assert!(slot.take().unwrap().write(&mut wire).unwrap());
    assert_eq!(wire, b"{\"screen\":2}\n");
    assert!(!slot.failed());
    assert!(slot.offer(copy("ASD-VIEW-ERROR invalid-frame").unwrap()));
    assert!(!slot.offer(resource_error()));
    assert!(slot.failed());
    wire.clear();
    assert!(!slot.take_terminal().unwrap().write(&mut wire).unwrap());
    assert_eq!(wire, b"ASD-VIEW-ERROR invalid-frame\n");
    assert!(!slot.offer(copy("{\"screen\":3}").unwrap()));
    assert!(slot.take().is_none());
}

#[test]
fn visible_error_text_cannot_seal_a_json_snapshot_slot() {
    let mut slot = Slot::new();
    slot.offer(copy("{\"text\":\"ASD-VIEW-ERROR resource-limit\"}").unwrap());
    assert!(!slot.failed());
    assert!(slot.take_terminal().is_none());
    assert!(slot.take().is_some());
}

struct BrokenWriter(Vec<u8>);
impl Write for BrokenWriter {
    fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
        if !self.0.is_empty() {
            return Err(io::ErrorKind::BrokenPipe.into());
        }
        self.0.extend_from_slice(&bytes[..3]);
        Ok(3)
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}

#[test]
fn terminal_partial_write_does_not_append_an_end_or_reopen_the_slot() {
    let mut slot = Slot::new();
    slot.offer(resource_error());
    let mut writer = BrokenWriter(Vec::new());
    assert!(slot.take_terminal().unwrap().write(&mut writer).is_err());
    assert_eq!(writer.0, b"ASD");
    assert!(slot.failed());
    assert!(slot.take().is_none());
}

#[test]
fn priority_terminal_delivery_never_holds_the_slot_lock_across_io() {
    struct CheckLock<'a> {
        slot: &'a std::sync::Mutex<Slot>,
        bytes: Vec<u8>,
    }
    impl Write for CheckLock<'_> {
        fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
            assert!(
                self.slot.try_lock().is_ok(),
                "writer held slot lock across I/O"
            );
            self.bytes.extend_from_slice(bytes);
            Ok(bytes.len())
        }
        fn flush(&mut self) -> io::Result<()> {
            assert!(self.slot.try_lock().is_ok());
            Ok(())
        }
    }
    let slot = std::sync::Mutex::new(Slot::new());
    let mut writer = CheckLock {
        slot: &slot,
        bytes: Vec::new(),
    };
    slot.lock().unwrap().offer(copy("{\"screen\":1}").unwrap());
    assert!(!finish_if_failed(&slot, &mut writer).unwrap());
    assert!(
        writer.bytes.is_empty(),
        "ordinary snapshot stolen by terminal priority check"
    );
    slot.lock().unwrap().offer(resource_error());
    assert!(finish_if_failed(&slot, &mut writer).unwrap());
    assert_eq!(writer.bytes, b"ASD-VIEW-ERROR resource-limit\n");
    assert!(finish_if_failed(&slot, &mut writer).unwrap());
    assert_eq!(
        writer.bytes, b"ASD-VIEW-ERROR resource-limit\n",
        "duplicate terminal line"
    );
}

#[test]
fn refusal_reserve_includes_lf_and_rejects_multiline_or_oversized_before_copy() {
    use std::sync::atomic::Ordering;
    let prefix = "ASD-VIEW-ERROR ";
    let value = format!("{prefix}{}", "x".repeat(MAX_REFUSAL - prefix.len()));
    let record = refusal(&value);
    assert_eq!(record.len() + 1, 8192);
    drop(record);
    let before = crate::transport_memory::global()
        .used
        .load(Ordering::Acquire);
    for text in [
        format!("{value}x"),
        format!("{prefix}bad\nsecond record"),
        "not a producer error".into(),
    ] {
        let record = refusal(&text);
        assert!(std::sync::Arc::ptr_eq(&record, &resource_error()));
        assert_eq!(
            crate::transport_memory::global()
                .used
                .load(Ordering::Acquire),
            before
        );
    }
    let mut slot = Slot::new();
    slot.offer(copy(&format!("{value}x")).unwrap());
    assert!(slot.failed());
    assert_eq!(
        slot.take().unwrap().as_str(),
        "ASD-VIEW-ERROR resource-limit"
    );
}
