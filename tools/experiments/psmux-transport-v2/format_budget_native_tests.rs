// ASD original MIT. Actual evaluator allocations plus asynchronous CONTROL lifecycle.
include!("format_operator_native_tests.rs");
include!("format_task_native_tests.rs");
fn asd_control_format_refuses_unpaid_intermediate(format: &str) {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(),
        format.into()));
    f.app.control_clients.insert(1, cc);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format::expand_format(format, &f.app)
    });
    assert!(scope.finish(value).is_err(), "unpaid producer unexpectedly succeeded");
    assert!(largest <= 65536,
        "final-value validation came after an unpaid intermediate: {} bytes", largest);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(f.app.control_clients[&1].notification_tx.closed());
    assert!(f.app.control_clients[&1].subscription_values.is_empty());
    assert!(rx.try_recv().is_err(), "an over-budget prefix was published");
}

#[test]
fn asd_control_format_padding_is_refused_before_a_large_intermediate_allocation() {
    asd_control_format_refuses_unpaid_intermediate("#{p1048576:#{l:x}}");
}
#[test]
fn asd_control_format_numeric_precision_is_refused_before_expanding() {
    asd_control_format_refuses_unpaid_intermediate("#{e|+|f|1048576:1,2}");
}
#[test]
fn asd_control_format_result_keeps_capacity_until_original_writer_scope_retires() {
    use std::sync::atomic::Ordering;
    let f = AsdEncodingFixture::new();
    let (client, _notifications) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = std::sync::mpsc::channel();
    let baseline = crate::transport_memory::global().used.load(Ordering::Acquire);
    let scope = crate::control_command::Scope::enter(&client, 32).unwrap();
    let writer_before = crate::transport_memory::global().used.load(Ordering::Acquire);
    crate::control_command::send(&tx, crate::types::CtrlReq::FocusPane(41)).unwrap();
    let (request, guard) = crate::control_command::unpack(rx.recv().unwrap()).unwrap();
    let before = crate::transport_memory::global().used.load(Ordering::Acquire);
    let (reply, response) = std::sync::mpsc::channel();
    crate::control_format_result::send(&reply, || crate::format::expand_format("public 界", &f.app));
    let after = crate::transport_memory::global().used.load(Ordering::Acquire);
    assert!(after > before, "produced reply has no retained capacity owner");
    drop((request, guard, reply));
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire) - writer_before, after - before,
        "Main completion cannot refund a reply still waiting for the original writer");
    assert_eq!(response.recv().unwrap(), "public 界");
    drop(response);
    let held = crate::transport_memory::global().used.load(Ordering::Acquire);
    drop(scope);
    assert!(crate::transport_memory::global().used.load(Ordering::Acquire) < held);
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), baseline);
    assert!(!crate::control_command::main_owned(), "old Main owner survived its guard");
}
#[test]
fn asd_control_format_repeated_metadata_cannot_build_an_unpaid_large_result() {
    let mut f = AsdEncodingFixture::new();
    f.app.session_name = "p".repeat(8192);
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(), "#S".repeat(128)));
    f.app.control_clients.insert(1, cc);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format::expand_format(&"#S".repeat(128), &f.app)
    });
    assert!(scope.finish(value).is_err(), "unpaid repeated metadata succeeded");
    assert!(largest <= 65536, "root output grew before budget admission: {}", largest);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(f.app.control_clients[&1].notification_tx.closed());
    assert!(f.app.control_clients[&1].subscription_values.is_empty());
    assert!(rx.try_recv().is_err());
}
#[test]
fn asd_control_format_small_indirect_recursion_has_a_bounded_depth() {
    let mut f = AsdEncodingFixture::new();
    for n in 0..64 {
        f.app.user_options.insert(format!("@r{}", n), format!("#{{E:@r{}}}", n + 1));
    }
    f.app.user_options.insert("@r64".into(), "end".into());
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(), "#{E:@r0}".into()));
    f.app.control_clients.insert(1, cc);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(f.app.control_clients[&1].notification_tx.closed(),
        "small recursive values bypassed the operation depth limit");
    assert!(f.app.control_clients[&1].subscription_values.is_empty());
    assert!(rx.try_recv().is_err());
}
#[test]
fn asd_control_format_loop_join_is_admitted_before_building_the_result() {
    let mut f = AsdEncodingFixture::new();
    for id in 1..16 {
        let mut window = make_scrollback_app(false).windows.remove(0);
        window.id = 100 + id;
        if let crate::types::Node::Leaf(pane) = &mut window.root { pane.id = 200 + id; }
        f.app.windows.push(window);
    }
    let (tx, rx) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(tx);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(),
        "#{W:#{p6000:#{l:x}}}".into()));
    f.app.control_clients.insert(1, cc);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format::expand_format("#{W:#{p6000:#{l:x}}}", &f.app)
    });
    assert!(scope.finish(value).is_err(), "unpaid window join succeeded");
    assert!(largest <= 65536, "loop joined an unpaid large result: {}", largest);
    asd_dynamic_poll(&mut f.app, std::time::Instant::now());
    assert!(f.app.control_clients[&1].notification_tx.closed());
    assert!(rx.try_recv().is_err());
}

#[test]
fn asd_control_format_writer_does_not_retain_dead_evaluator_scratch() {
    use std::sync::atomic::Ordering;
    let f = AsdEncodingFixture::new();
    let (client, _notifications) = crate::control_queue::channel(None).unwrap();
    let (tx, rx) = std::sync::mpsc::channel();
    let baseline = crate::transport_memory::global().used.load(Ordering::Acquire);
    let scope = crate::control_command::Scope::enter(&client, 32).unwrap();
    crate::control_command::send(&tx, crate::types::CtrlReq::FocusPane(41)).unwrap();
    let (request, guard) = crate::control_command::unpack(rx.recv().unwrap()).unwrap();
    let before = crate::transport_memory::global().used.load(Ordering::Acquire);
    let (reply, response) = std::sync::mpsc::channel();
    crate::control_format_result::send(&reply, ||
        crate::format::expand_format("#{=1:#{p6000:#{l:x}}}", &f.app));
    let held = crate::transport_memory::global().used.load(Ordering::Acquire) - before;
    assert!(held <= 8192 + 128, "writer retained dead scratch: {}", held);
    assert_eq!(response.recv().unwrap(), "x");
    drop((request, guard, reply, response, scope));
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), baseline);
}

#[test]
fn asd_control_format_glob_backtracking_consumes_a_finite_work_budget() {
    let f = AsdEncodingFixture::new();
    let input = format!("#{{m:*{}b,{}}}", "a".repeat(64), "a".repeat(2048));
    let scope = crate::format_budget::Scope::enter().unwrap();
    let value = crate::format::expand_format(&input, &f.app);
    let result = scope.finish(value);
    assert!(result.is_err(), "small false result hid unbounded matcher work");
    assert_eq!(result.unwrap_err().reason, "work-limit");
}

#[test]
fn asd_control_format_normal_values_match_the_original_unscoped_evaluator() {
    let f = AsdEncodingFixture::new();
    for format in ["literal 界🙂", "#{p12:xy}", "#{=3:abcdef}",
        "#{e|+|f|2:1,2}", "#{?#{==:x,x},yes,no}", "#{m:*a*,ba}",
        "#{q:hello world}", "#{W:#I:#W}", "#{l:\u{0001}ERR\u{0001}valid}"] {
        let expected = crate::format::expand_format(format, &f.app);
        let scope = crate::format_budget::Scope::enter().unwrap();
        let actual = crate::format::expand_format(format, &f.app);
        assert_eq!(scope.finish(actual).unwrap(), expected);
        assert!(!crate::format_budget::active());
    }
}

#[test]
fn asd_control_format_bad_subscription_cannot_close_another_client() {
    let mut f = AsdEncodingFixture::new();
    let (bad, rejected) = crate::control_queue::channel(None).unwrap();
    let (good, received) = crate::control_queue::channel(None).unwrap();
    let mut bad = asd_control_dynamic_client(bad);
    let mut good = asd_control_dynamic_client(good);
    assert!(crate::control_dynamic::subscribe(&mut bad, "public".into(), "".into(),
        "#{e|+|f|1048576:1,2}".into()));
    assert!(crate::control_dynamic::subscribe(&mut good, "public".into(), "".into(),
        "ordinary 界🙂".into()));
    f.app.control_clients.insert(1, bad);
    f.app.control_clients.insert(2, good);
    for _ in 0..4 { asd_dynamic_poll(&mut f.app, std::time::Instant::now()); }
    assert!(f.app.control_clients[&1].notification_tx.closed());
    assert!(!f.app.control_clients[&2].notification_tx.closed());
    assert!(rejected.try_recv().is_err());
    assert!(received.try_recv().unwrap().text.contains("ordinary 界🙂"));
    assert!(received.try_recv().is_err(), "unchanged value was emitted twice");
}

include!("metadata_fairness_native_tests.rs");

include!("default_listing_native_tests.rs");

include!("background_cache_native_tests.rs");

include!("render_budget_native_tests.rs");

include!("render_native_tests.rs");

include!("preview_budget_tests.rs");

include!("render_search_tests.rs");

include!("typed_layout_tests.rs");

include!("legacy_layout_tests.rs");

include!("fast_view_tests.rs");

include!("legacy_state_tests.rs");

include!("metadata_native_tests.rs");

include!("popup_storage_tests.rs");

include!("popup_capture_tests.rs");

include!("run_shell_native_tests.rs");
