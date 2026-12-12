// Actual upstream AppState/proxy layout. No network or shell is substituted.
fn asd_control_dynamic_client(tx: crate::control_queue::Sender) -> crate::types::ControlClient {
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
    }
}
#[test]
fn asd_control_dynamic_subscriptions_replace_at_limit_but_new_name_is_refused() {
    use crate::control_dynamic::*;
    let (tx, _rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    for i in 0..SUBSCRIPTIONS {
        assert!(subscribe(
            &mut cc,
            i.to_string(),
            "%0".into(),
            "#{session_name}".into()
        ));
    }
    assert!(subscribe(
        &mut cc,
        "0".into(),
        "%1".into(),
        "changed".into()
    ));
    assert!(!subscribe(
        &mut cc,
        "overflow".into(),
        "".into(),
        "x".into()
    ));
    assert_eq!(cc.subscriptions.len(), SUBSCRIPTIONS);
    assert_eq!(cc.subscriptions["0"].1, "changed");
    assert!(cc.notification_tx.closed());
}
#[test]
fn asd_control_dynamic_rejects_retained_capacity_not_only_visible_string_length() {
    let (tx, _rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    let mut huge = String::with_capacity(crate::control_dynamic::FORMAT + 1);
    huge.push('x');
    assert!(!crate::control_dynamic::subscribe(
        &mut cc,
        "public".into(),
        "".into(),
        huge
    ));
    assert!(cc.subscriptions.is_empty());
    assert!(cc.notification_tx.closed());
}
#[test]
fn asd_control_dynamic_pane_and_window_state_is_bounded_and_existing_entries_work() {
    use crate::control_dynamic::*;
    let (tx, _rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    let now = std::time::Instant::now();
    for n in 0..PANES {
        assert!(window(&mut cc, n, (80, 24)));
        assert!(pause_entry(&mut cc, n, now).is_some());
    }
    assert!(window(&mut cc, 0, (100, 40)));
    assert!(!window(&mut cc, PANES, (80, 24)));
    assert!(pause_entry(&mut cc, PANES, now).is_none());
    assert_eq!(cc.window_sizes.len(), PANES);
    assert_eq!(cc.pane_last_output.len(), PANES);
}
#[test]
fn asd_control_dynamic_original_notification_value_is_moved_once_and_unchanged_is_silent() {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(
        &mut cc,
        "public".into(),
        "%0".into(),
        "literal 界🙂".into()
    ));
    f.app.control_clients.insert(1, cc);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    let notification = rx.try_recv().unwrap();
    assert!(notification.text.contains("literal 界🙂"));
    drop(notification);
    assert_eq!(
        f.app.control_clients[&1].subscription_values["public"],
        "literal 界🙂"
    );
    f.app
        .control_clients
        .get_mut(&1)
        .unwrap()
        .subscription_last_check
        .clear();
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(rx.try_recv().is_err());
}
#[test]
fn asd_control_dynamic_large_value_refuses_only_original_client_without_cache_commit() {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(
        &mut cc,
        "public".into(),
        "".into(),
        "#{session_name}".into()
    ));
    f.app.session_name = "x".repeat(crate::control_dynamic::VALUE + 1);
    f.app.control_clients.insert(1, cc);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(f.app.control_clients[&1].notification_tx.closed());
    assert!(f.app.control_clients[&1].subscription_values.is_empty());
    assert!(rx.try_recv().is_err());
}
#[test]
fn asd_control_dynamic_due_early_names_cannot_starve_tail_subscriptions() {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    for n in 0..64 {
        assert!(crate::control_dynamic::subscribe(
            &mut cc,
            n.to_string(),
            "".into(),
            "public".into()
        ));
    }
    f.app.control_clients.insert(1, cc);
    let start = std::time::Instant::now();
    // Actual unobserved Main cadence is 50ms. Earlier entries become due
    // again before 64 subscriptions have all had their first turn.
    for n in 0..64 {
        asd_dynamic_poll(
            &mut f.app,
            start + std::time::Duration::from_millis(n * 50),
        );
        while rx.try_recv().is_ok() {}
    }
    assert_eq!(f.app.control_clients[&1].subscription_values.len(), 64);
}

// Pump only the genuine Main messages used in production, without replacing
// the evaluator, job budget, source owner or its native/shell worker.
fn asd_dynamic_poll(app: &mut crate::types::AppState, now: std::time::Instant) {
    let (tx, rx) = std::sync::mpsc::channel();
    app.control_tx = Some(tx);
    crate::control_dynamic::poll_at(app, now);
    let until = std::time::Instant::now() + std::time::Duration::from_secs(4);
    while app.control_clients.values().any(crate::control_subscription::pending) {
        asd_dynamic_step(app, &rx);
        assert!(std::time::Instant::now() < until, "real format job failed to retire");
    }
}
fn asd_dynamic_step(app: &mut crate::types::AppState, rx: &std::sync::mpsc::Receiver<crate::types::CtrlReq>) {
    if let Ok(req) = rx.recv_timeout(std::time::Duration::from_millis(1)) {
        match req {
            crate::types::CtrlReq::FormatQuery(query) => { query.serve(app); }
            crate::types::CtrlReq::FormatComplete(done) => { done.finish(app); }
            _ => panic!("unexpected original Main request"),
        }
    }
    crate::format_task::poll(app);
    let ids: Vec<_> = app.control_clients.keys().copied().collect();
    for id in ids { crate::control_subscription::finish(app, id); }
}

#[test]
fn asd_control_subscription_replacement_and_same_name_aba_cannot_publish_old_result() {
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(), "OLD_LITERAL".into()));
    f.app.control_clients.insert(1, cc);
    let (main, requests) = std::sync::mpsc::channel();
    f.app.control_tx = Some(main);
    crate::control_dynamic::poll(&mut f.app);
    assert!(crate::control_subscription::pending(&f.app.control_clients[&1]));
    let cc = f.app.control_clients.get_mut(&1).unwrap();
    crate::control_subscription::unsubscribe(cc, "public");
    assert!(crate::control_dynamic::subscribe(cc, "public".into(), "".into(), "NEW_LITERAL".into()));
    // Retire the actual late job without ever replacing its callback or sender.
    let until = Instant::now() + Duration::from_millis(50);
    while Instant::now() < until { asd_dynamic_step(&mut f.app, &requests); }
    assert!(rx.try_recv().is_err());
    assert!(f.app.control_clients[&1].subscription_values.is_empty());
    asd_dynamic_poll(&mut f.app, Instant::now());
    let message = rx.try_recv().unwrap();
    assert!(message.text.contains("NEW_LITERAL"));
    assert!(!message.text.contains("OLD_LITERAL"));
    assert!(rx.try_recv().is_err());
    assert!(!f.app.control_clients[&1].notification_tx.closed());
}

#[test]
fn asd_control_subscription_original_run_and_closed_source_are_revalidated() {
    use std::time::{Duration, Instant};
    for close in [false, true] {
        let mut f = AsdEncodingFixture::new();
        let (tx, rx) = crate::control_queue::channel(None).unwrap();
        let mut cc = asd_control_dynamic_client(tx);
        assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(), "PUBLIC".into()));
        f.app.control_clients.insert(1, cc);
        let (main, requests) = std::sync::mpsc::channel();
        f.app.control_tx = Some(main);
        crate::control_dynamic::poll(&mut f.app);
        if close { f.app.control_clients[&1].notification_tx.finish(); }
        else {
            crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().data_version =
                std::sync::Arc::new(std::sync::atomic::AtomicU64::new(0));
        }
        let until = Instant::now() + Duration::from_millis(50);
        while Instant::now() < until { asd_dynamic_step(&mut f.app, &requests); }
        assert!(rx.try_recv().is_err(), "old Run or closed source published");
        assert!(f.app.control_clients[&1].subscription_values.is_empty());
        if !close { assert!(!f.app.control_clients[&1].notification_tx.closed()); }
    }
}

#[test]
fn asd_control_subscription_same_value_in_new_run_is_new_observation() {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(), "PUBLIC".into()));
    f.app.control_clients.insert(1, cc);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    drop(rx.try_recv().unwrap());
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().data_version =
        std::sync::Arc::new(std::sync::atomic::AtomicU64::new(0));
    f.app.control_clients.get_mut(&1).unwrap().subscription_last_check.clear();
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(rx.try_recv().is_ok(), "old same-string cache concealed new Run");
    assert!(rx.try_recv().is_err());
}
