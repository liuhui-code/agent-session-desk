// Native writer ownership, independent of delivery-tracking scopes.
use crate::pane::{spawn_pane_write_queue_with, PaneInputSink, PasteInjectResult};
use crate::transport_identity::Epoch;
use std::io::Write;
use std::sync::Arc;

#[test]
fn native_lifetime_survives_rebinding_and_delivery_detach_but_not_writer_replacement() {
    let spawn = || {
        spawn_pane_write_queue_with(
            Box::new(std::io::sink()),
            Arc::new(|_, _, _| PasteInjectResult {
                consumed: 0,
                complete: false,
            }),
        )
    };
    let mut first = spawn();
    assert_eq!(first.transport_epoch(), None);
    let epoch = Epoch::fresh().unwrap();
    assert_eq!(first.establish_transport_epoch(epoch).unwrap(), epoch);
    let candidate = Epoch::fresh().unwrap();
    assert_eq!(first.establish_transport_epoch(candidate).unwrap(), epoch);
    let start = first.begin_delivery().unwrap();
    first.write_all(b"owned fixture").unwrap();
    let ticket = first.finish_delivery(start).unwrap();
    first.end_delivery_tracking().unwrap();
    assert_eq!(first.transport_epoch(), Some(epoch));
    drop(ticket);
    drop(first);
    let mut replacement = spawn();
    assert_eq!(replacement.transport_epoch(), None);
    assert_eq!(
        replacement.establish_transport_epoch(candidate).unwrap(),
        candidate
    );
    assert_ne!(replacement.transport_epoch(), Some(epoch));
}

#[test]
fn default_sink_cannot_claim_a_native_lifetime() {
    let mut sink = std::io::sink();
    assert!(sink
        .establish_transport_epoch(Epoch::fresh().unwrap())
        .is_err());
    assert_eq!(sink.transport_epoch(), None);
}
