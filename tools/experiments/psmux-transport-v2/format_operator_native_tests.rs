// ASD original MIT. Exercise the real format evaluator, not only final size.
#[test]
fn asd_control_format_substitution_cannot_hide_unpaid_capture_expansion() {
    let f = AsdEncodingFixture::new();
    // The visible result is one byte; the old replacement creates 512KiB first.
    let format = format!("#{{=1:#{{s|(a+)|{}|:{}}}}}", "$1".repeat(128), "a".repeat(4096));
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format::expand_format(&format, &f.app)
    });
    let result = scope.finish(value);
    assert!(result.is_err(), "tiny final result hid capture expansion; largest={}", largest);
    assert!(largest <= 65536, "replacement allocated {} bytes before admission", largest);
}

#[test]
fn asd_control_format_minimum_trim_has_no_arithmetic_panic_or_rune_vector() {
    let f = AsdEncodingFixture::new();
    for format in ["#{=-2147483648:abc}", "#{=/-2147483648/...:abc}"] {
        let scope = crate::format_budget::Scope::enter().unwrap();
        let value = crate::format::expand_format(format, &f.app);
        assert_eq!(scope.finish(value).unwrap(), "abc");
    }
    let format = format!("#{{=1:{}}}", "a".repeat(20000));
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format::expand_format(&format, &f.app)
    });
    assert_eq!(scope.finish(value).unwrap(), "a");
    assert!(largest <= 65536, "trim allocated an uncharged rune vector: {}", largest);
}

#[test]
fn asd_control_format_busy_parser_yields_without_publishing_or_closing_subscription() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane(&f.app.windows[0].root, &f.app.windows[0].active_path).unwrap();
    let parser = pane.term.clone();
    let ready = Arc::new(Barrier::new(2));
    let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = parser.lock().unwrap();
        entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    let (sender, received) = crate::control_queue::channel(None).unwrap();
    let mut cc = asd_control_dynamic_client(sender);
    assert!(crate::control_dynamic::subscribe(&mut cc, "public".into(), "".into(), "#{history_size}".into()));
    f.app.control_clients.insert(1, cc);
    ready.wait();
    let now = Instant::now();
    crate::control_dynamic::poll_at(&mut f.app, now);
    let elapsed = now.elapsed();
    worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(100), "busy pane blocked Main for {:?}", elapsed);
    assert!(!f.app.control_clients[&1].notification_tx.closed());
    assert!(f.app.control_clients[&1].subscription_values.is_empty());
    assert!(received.try_recv().is_err(), "busy getter published a fabricated zero");
    crate::control_dynamic::poll_at(&mut f.app, now + Duration::from_secs(2));
    assert!(received.try_recv().is_ok(), "original subscription did not recover after lock release");
    assert!(!f.app.control_clients[&1].notification_tx.closed());
}

#[test]
fn asd_control_format_busy_one_shot_has_one_error_and_new_generation_recovers() {
    let f = AsdEncodingFixture::new();
    let (client, _notifications) = crate::control_queue::channel(None).unwrap();
    let writer = crate::control_command::Scope::enter(&client, 32).unwrap();
    let (tx, requests) = std::sync::mpsc::channel();
    let (reply, responses) = std::sync::mpsc::channel();
    crate::control_command::send(&tx, crate::types::CtrlReq::FocusPane(41)).unwrap();
    let (request, guard) = crate::control_command::unpack(requests.recv().unwrap()).unwrap();
    let pane = crate::tree::active_pane(&f.app.windows[0].root, &f.app.windows[0].active_path).unwrap();
    let held = pane.term.lock().unwrap();
    crate::control_format_result::send(&reply, || crate::format::expand_format("#{history_size}", &f.app));
    assert_eq!(responses.recv().unwrap(), "\u{0001}ERR\u{0001}terminal format pane busy");
    assert!(responses.try_recv().is_err());
    assert!(crate::control_command::current_format_failed());
    assert!(!client.closed());
    drop((held, request, guard));
    assert!(writer.next_command());
    assert!(!crate::control_command::current_format_failed());
    crate::control_command::send(&tx, crate::types::CtrlReq::FocusPane(41)).unwrap();
    let (_request, _guard) = crate::control_command::unpack(requests.recv().unwrap()).unwrap();
    crate::control_format_result::send(&reply, || crate::format::expand_format("PUBLIC_RECOVERED", &f.app));
    assert_eq!(responses.recv().unwrap(), "PUBLIC_RECOVERED");
    assert!(responses.try_recv().is_err());
    assert!(!client.closed());
}

#[test]
fn asd_control_current_path_busy_parser_returns_error_without_main_wait() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let f = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap();
    let parser = pane.term.clone();
    let ready = Arc::new(Barrier::new(2));
    let entered = ready.clone();
    let holder = std::thread::spawn(move || {
        let _held = parser.lock().unwrap();
        entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    ready.wait();
    let scope = crate::format_budget::Scope::enter().unwrap();
    let start = Instant::now();
    let result = scope.finish(crate::format::expand_format("#{pane_current_path}", &f.app));
    let elapsed = start.elapsed();
    holder.join().unwrap();
    eprintln!("public busy-path Main elapsed_us={}", elapsed.as_micros());
    assert!(elapsed < Duration::from_millis(100), "current path blocked Main for {:?}", elapsed);
    assert_eq!(result.unwrap_err().reason, "busy", "no fabricated fallback path");
    let scope = crate::format_budget::Scope::enter().unwrap();
    assert!(scope.finish(crate::format::expand_format("#{pane_current_path}", &f.app)).is_ok());
}

#[test]
fn asd_control_path_observation_admits_before_copy_even_when_trimmed() {
    let mut f = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    pane.child_pid = None;
    let public_path = "p".repeat(128 * 1024);
    pane.term.lock().unwrap().screen_mut().set_path_literal(public_path.as_bytes());
    for variable in ["pane_path", "pane_current_path"] {
        let format = format!("#{{=1:#{{{}}}}}", variable);
        let scope = crate::format_budget::Scope::enter().unwrap();
        let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
            crate::format::expand_format(&format, &f.app)
        });
        let result = scope.finish(value);
        eprintln!("public observation={} refused={} largest_allocation={}", variable, result.is_err(), largest);
        assert!(result.is_err(), "{} hid an unpaid path behind one character", variable);
        assert!(largest <= 65536, "{} cloned {} bytes before admission", variable, largest);
    }
    // Internal/unscoped evaluation keeps the upstream meaning and path bytes.
    assert_eq!(crate::format::expand_format("#{pane_path}", &f.app), public_path);
}
