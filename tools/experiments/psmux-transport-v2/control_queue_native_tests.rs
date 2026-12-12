// ASD original MIT. Actual AppState emit path; no alternative notification API.
#[test]
fn asd_control_emit_keeps_its_queued_output_in_the_shared_pool() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    f.app.control_clients.insert(
        1,
        crate::types::ControlClient {
            client_id: 1,
            cmd_counter: 0,
            echo_enabled: false,
            notification_tx: tx,
            paused_panes: Default::default(),
            subscriptions: Default::default(),
            subscription_values: Default::default(),
            subscription_last_check: Default::default(),
        subscription_state: Default::default(),
            pause_after_secs: None,
            output_paused_panes: Default::default(),
            pane_last_output: Default::default(),
            size: None,
            window_sizes: Default::default(),
        },
    );
    crate::control::emit_notification(
        &f.app,
        crate::types::ControlNotification::Output {
            pane_id: 0,
            data: "public".repeat(1024),
        },
    );
    assert!(
        pool.used.load(Ordering::Acquire) >= before + 6144,
        "CONTROL cloned queued bytes without a transport lease"
    );
    assert!(rx.try_recv().is_ok());
}

#[test]
fn asd_control_ring_batch_prepays_original_lossy_projection_and_defers_locked_ring() {
    use std::sync::atomic::Ordering;
    let f = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new()).unwrap();
    let raw = b"public\xff\xf0\x9f\x99\x82\xf0\x9f";
    let mut ring = pane.output_ring.lock().unwrap();
    ring.clear();
    ring.extend(raw);
    let before = crate::transport_memory::global()
        .used
        .load(Ordering::Acquire);
    let start = std::time::Instant::now();
    let locked = crate::control_collect::collect(&f.app);
    assert!(locked.values.is_empty());
    assert!(start.elapsed() < std::time::Duration::from_millis(50));
    drop(locked);
    drop(ring);
    let batch = crate::control_collect::collect(&f.app);
    assert_eq!(batch.values.len(), 1);
    assert_eq!(batch.values[0].1, String::from_utf8_lossy(raw));
    assert!(
        crate::transport_memory::global()
            .used
            .load(Ordering::Acquire)
            >= before + raw.len() * 4
    );
    assert!(pane.output_ring.lock().unwrap().is_empty());
    drop(batch);
    assert_eq!(
        crate::transport_memory::global()
            .used
            .load(Ordering::Acquire),
        before
    );
}
#[test]
fn asd_control_ring_refusal_does_not_drain_an_unpaid_batch() {
    use std::sync::atomic::Ordering;
    let f = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane(&f.app.windows[0].root, &Vec::new()).unwrap();
    {
        let mut ring = pane.output_ring.lock().unwrap();
        ring.clear();
        ring.extend(b"public");
    }
    let pool = crate::transport_memory::global();
    let pressure = pool
        .take(crate::transport_memory::LIMIT - pool.used.load(Ordering::Acquire))
        .unwrap();
    assert!(crate::control_collect::collect(&f.app).values.is_empty());
    assert_eq!(pane.output_ring.lock().unwrap().len(), 6);
    assert_eq!(
        pool.used.load(Ordering::Acquire),
        crate::transport_memory::LIMIT
    );
    drop(pressure);
    assert_eq!(
        crate::control_collect::collect(&f.app).values[0].1,
        "public"
    );
}
