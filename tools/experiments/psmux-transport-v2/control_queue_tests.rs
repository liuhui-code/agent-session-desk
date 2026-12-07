use super::*;
#[test]
fn notification_original_wire_bytes_and_escaping_are_preserved() {
    use ControlNotification::*;
    let cases = vec![
        Output {
            pane_id: 1,
            data: "hello\n界\\\t\0".into(),
        },
        ExtendedOutput {
            pane_id: 2,
            age_ms: 7,
            data: "🙂\r".into(),
        },
        LayoutChange {
            window_id: 3,
            layout: "80x24,0,0,1".into(),
        },
        WindowAdd { window_id: 1 },
        WindowClose { window_id: 2 },
        WindowRenamed {
            window_id: 1,
            name: "public name".into(),
        },
        WindowPaneChanged {
            window_id: 1,
            pane_id: 2,
        },
        SessionChanged {
            session_id: 0,
            name: "public".into(),
        },
        SessionRenamed {
            name: "public".into(),
        },
        SessionsChanged,
        SessionWindowChanged {
            session_id: 0,
            window_id: 1,
        },
        PaneModeChanged { pane_id: 1 },
        ClientDetached {
            client: "test".into(),
        },
        Continue { pane_id: 1 },
        Pause { pane_id: 1 },
        SubscriptionChanged {
            name: "s".into(),
            session_id: 0,
            window_id: 1,
            window_index: 2,
            pane_id: 3,
            value: "v".into(),
        },
        Exit { reason: None },
        Exit {
            reason: Some("public".into()),
        },
        PasteBufferChanged { name: "b".into() },
        PasteBufferDeleted { name: "b".into() },
        ClientSessionChanged {
            client: "c".into(),
            session_id: 0,
            name: "n".into(),
        },
        Message { text: "m".into() },
    ];
    let (tx, rx) = channel(None).unwrap();
    for case in cases {
        tx.try_send(&case).unwrap();
        let actual = rx.recv().unwrap();
        assert_eq!(
            &*actual.text,
            format!("{}\n", crate::control::format_notification(&case))
        );
    }
}
#[test]
fn notification_items_bytes_and_original_writer_lifetime_are_charged() {
    let pool = global();
    let before = pool.used.load(Ordering::Acquire);
    let (tx, rx) = channel(None).unwrap();
    assert!(
        pool.used.load(Ordering::Acquire) >= before + crate::transport_worker_memory::WRITER_STACK
    );
    let msg = ControlNotification::Output {
        pane_id: 0,
        data: "x".repeat(64 * 1024),
    };
    tx.try_send(&msg).unwrap();
    let item = rx.recv().unwrap();
    let retained = pool.used.load(Ordering::Acquire);
    assert!(retained >= before + crate::transport_worker_memory::WRITER_STACK + item.text.len());
    // Removing it from the queue is not completion of original physical I/O.
    drop(tx);
    assert_eq!(pool.used.load(Ordering::Acquire), retained);
    drop(rx);
    assert!(pool.used.load(Ordering::Acquire) > before);
    drop(item);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}
#[test]
fn overflow_closes_only_its_client_and_never_delivers_a_silent_gap() {
    let (tx, rx) = channel(None).unwrap();
    let (peer, other) = channel(None).unwrap();
    for _ in 0..ITEMS {
        tx.try_send(&ControlNotification::SessionsChanged).unwrap();
    }
    assert!(tx.try_send(&ControlNotification::SessionsChanged).is_err());
    assert!(tx.closed());
    assert!(rx.recv().is_err());
    peer.try_send(&ControlNotification::SessionsChanged)
        .unwrap();
    assert!(other.recv().is_ok());
}
#[test]
fn byte_budget_and_shared_pressure_refuse_before_payload_allocation() {
    let pool = global();
    let before = pool.used.load(Ordering::Acquire);
    let (tx, rx) = channel(None).unwrap();
    let msg = ControlNotification::Output {
        pane_id: 0,
        data: "x".repeat(200_000),
    };
    let mut held = Vec::new();
    for _ in 0..5 {
        tx.try_send(&msg).unwrap();
        held.push(rx.recv().unwrap());
    }
    assert!(tx.try_send(&msg).is_err());
    assert!(tx.closed());
    drop(held);
    drop(tx);
    drop(rx);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
    let (tx, rx) = channel(None).unwrap();
    let pressure = pool
        .take(crate::transport_memory::LIMIT - pool.used.load(Ordering::Acquire))
        .unwrap();
    assert!(tx.try_send(&ControlNotification::SessionsChanged).is_err());
    assert_eq!(
        pool.used.load(Ordering::Acquire),
        crate::transport_memory::LIMIT
    );
    drop(pressure);
    drop(tx);
    drop(rx);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}
#[test]
fn record_limit_is_whole_record_and_never_a_valid_partial_output() {
    let (tx, rx) = channel(None).unwrap();
    assert!(tx
        .try_send(&ControlNotification::Output {
            pane_id: 0,
            data: "\0".repeat(RECORD / 4)
        })
        .is_err());
    assert!(rx.recv().is_err());
}

#[test]
fn exact_record_limit_is_accepted_and_one_extra_byte_is_refused() {
    let (tx, rx) = channel(None).unwrap();
    let overhead = format!(
        "{}\n",
        crate::control::format_notification(&ControlNotification::Output {
            pane_id: 0,
            data: String::new()
        })
    )
    .len();
    let data = "x".repeat(RECORD - overhead);
    tx.try_output(0, None, &data).unwrap();
    let item = rx.recv().unwrap();
    assert_eq!(item.text.len(), RECORD);
    drop(item);
    assert!(tx.try_output(0, None, &(data + "x")).is_err());
    assert!(rx.recv().is_err());
}
