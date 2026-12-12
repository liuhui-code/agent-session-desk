// ASD original MIT. Real original evaluator/helper; synthetic Unix native delay.
#[cfg(not(windows))]
#[test]
fn asd_internal_native_directory_never_waits_on_main() {
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.child_pid = Some(crate::render_native_probe::PUBLIC_PID); p.dead = false;
    f.app.status_left = "#{pane_current_path}".into();
    let hold = crate::render_native_probe::Hold::new(400);
    let at = Instant::now();
    let value = crate::server::helpers::expand_status_formats(&f.app, "default");
    let elapsed = at.elapsed();
    eprintln!("synthetic_native_ms=400 main_render_us={}", elapsed.as_micros());
    assert!(elapsed < Duration::from_millis(40), "internal native variable blocked Main");
    assert!(value.status_left.is_empty(), "unobserved native value was fabricated");
    let until = Instant::now() + Duration::from_secs(1);
    while !hold.entered() {
        assert!(Instant::now() < until, "original native boundary was never reached");
        std::thread::sleep(Duration::from_millis(1));
    }
    asd_wait_native_reply(&f.app);
    let next = crate::server::helpers::expand_status_formats(&f.app, "default");
    assert_eq!(next.status_left, "PUBLIC_NATIVE_DIR");
    assert_eq!(hold.calls(), 1);
}

#[cfg(not(windows))]
fn asd_wait_native_reply(app: &crate::types::AppState) {
    let until = std::time::Instant::now() + std::time::Duration::from_secs(2);
    while crate::render_native::drain(app).0 == 0 {
        assert!(std::time::Instant::now() < until, "native reply did not retire");
        std::thread::sleep(std::time::Duration::from_millis(1));
    }
}
#[cfg(not(windows))]
fn asd_native_render_fixture() -> AsdEncodingFixture {
    let mut f = AsdEncodingFixture::new();
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.child_pid = Some(crate::render_native_probe::PUBLIC_PID); p.dead = false;
    f.app.status_left = "#{pane_current_path}".into(); f
}
#[cfg(not(windows))]
#[test]
fn asd_internal_native_cache_deduplicates_and_rejects_replaced_run() {
    use std::sync::{Arc, atomic::AtomicU64};
    let mut f = asd_native_render_fixture();
    let hold = crate::render_native_probe::Hold::new(400);
    for _ in 0..20 {
        assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    }
    assert_eq!(f.app.render_native_owner.test_stats().2, 1);
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.data_version = Arc::new(AtomicU64::new(0));
    crate::render_native::poll(&f.app);
    asd_wait_native_reply(&f.app);
    assert_eq!(f.app.render_native_owner.test_stats().1, 0, "old Run populated a native cache");
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    asd_wait_native_reply(&f.app);
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "PUBLIC_NATIVE_DIR");
    // Cancellation before the original worker entered the boundary is allowed.
    assert!((1..=2).contains(&hold.calls()));
}
#[cfg(not(windows))]
#[test]
fn asd_internal_native_timeout_keeps_original_worker_and_quota_until_return() {
    use std::time::{Duration, Instant};
    let baseline = crate::transport_memory::tests::quiescent_baseline();
    let mut f = asd_native_render_fixture();
    let hold = crate::render_native_probe::Hold::new(3500);
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    let until = Instant::now() + Duration::from_secs(1);
    while !hold.entered() { assert!(Instant::now() < until); std::thread::sleep(Duration::from_millis(1)); }
    std::thread::sleep(Duration::from_millis(3100));
    crate::render_native::poll(&f.app);
    for _ in 0..20 { assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty()); }
    assert_eq!(hold.calls(), 1, "expired opaque call launched a replacement");
    assert_eq!(f.app.render_native_owner.test_stats().2, 1);
    let peer = crate::format_task::background_slot().unwrap();
    assert!(crate::format_task::background_slot().is_none(), "expired opaque call refunded its slot");
    drop(peer);
    let old = std::mem::replace(&mut f.app.render_native_owner, crate::render_native::Owner::new());
    drop(old);
    let used = crate::transport_memory::global().used.load(std::sync::atomic::Ordering::Acquire);
    assert!(used >= baseline + 2 * 512 * 1024 + 768 * 1024,
        "closing the cache refunded the still-running original job");
    drop(f);
    assert_eq!(crate::transport_memory::tests::quiescent_baseline(), baseline);
}
#[cfg(not(windows))]
#[test]
fn asd_internal_native_command_preserves_authoritative_osc_over_cached_fallback() {
    let mut f = asd_native_render_fixture();
    f.app.status_left = "#{pane_current_command}".into();
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    asd_wait_native_reply(&f.app);
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.term.lock().unwrap().process(b"\x1b]133;C;cmdline_url=PUBLIC_AGENT\x07");
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "PUBLIC_AGENT");
}
#[test]
fn asd_internal_native_disabled_cache_allocates_nothing_outside_pool() {
    use std::sync::atomic::Ordering;
    let used = crate::transport_memory::global().used.load(Ordering::Acquire);
    let pressure = crate::transport_memory::global().take(crate::transport_memory::LIMIT - used).unwrap();
    let (owner, largest) = crate::wire_json::allocation_probe::measure(crate::render_native::Owner::new);
    drop(owner); drop(pressure);
    assert_eq!(largest, 0);
}

#[cfg(not(windows))]
#[test]
fn asd_internal_two_slow_native_panes_reserve_two_real_foreground_jobs() {
    use crate::types::CtrlReq;
    use std::sync::mpsc;
    use std::time::{Duration, Instant};
    let mut f = asd_native_render_fixture();
    let mut w = make_scrollback_app(false).windows.remove(0); w.id = 82;
    let p = crate::tree::active_pane_mut(&mut w.root, &vec![]).unwrap();
    p.id = 83; p.child_pid = Some(crate::render_native_probe::PUBLIC_PID); p.dead = false;
    f.app.windows.push(w);
    let hold = crate::render_native_probe::Hold::new(400);
    {
        let _async = crate::format::AsyncFormatGuard::new();
        for wi in 0..2 { assert!(crate::format::expand_format_for_window("#{pane_current_path}", &f.app, wi).is_empty()); }
    }
    let entered = Instant::now() + Duration::from_millis(100);
    while hold.calls() != 2 { assert!(Instant::now() < entered); std::thread::sleep(Duration::from_millis(1)); }
    assert!(crate::format_task::background_slot().is_none());
    let (main, receive) = mpsc::channel(); f.app.control_tx = Some(main.clone());
    let (client, _notifications) = crate::control_queue::channel(None).unwrap();
    let mut holds = Vec::new(); let mut replies = Vec::new();
    for text in ["PUBLIC_NATIVE_FRONT_ONE", "PUBLIC_NATIVE_FRONT_TWO"] {
        let source = crate::control_command::Scope::enter(&client, 32).unwrap();
        let (send, response) = mpsc::channel();
        crate::control_command::send(&main, CtrlReq::ExpandChecked { response: send, format: text.into(), untimed: false, client: None }).unwrap();
        let (request, guard) = loop {
            match receive.recv().unwrap() {
                CtrlReq::FormatQuery(query) => { query.serve(&mut f.app); }
                CtrlReq::FormatComplete(done) => { done.finish(&mut f.app); }
                request => break crate::control_command::unpack(request).unwrap(),
            }
        };
        holds.push(source.hold()); drop(source);
        crate::format_task::submit(request, &f.app, guard.unwrap()); replies.push((response, text));
    }
    let at = Instant::now();
    let until = at + Duration::from_millis(250);
    for (reply, text) in replies {
        loop {
            match reply.try_recv() {
                Ok(value) => { assert_eq!(value.unwrap(), text); break; }
                Err(mpsc::TryRecvError::Disconnected) => panic!("foreground response lost"),
                Err(mpsc::TryRecvError::Empty) => {}
            }
            assert!(Instant::now() < until, "native background work starved foreground");
            asd_dynamic_step(&mut f.app, &receive);
        }
    }
    eprintln!("synthetic_native_panes=2 delay_ms=400 real_foreground_jobs=2 complete_us={}", at.elapsed().as_micros());
    assert_eq!(crate::render_native::drain(&f.app).0, 0, "native pressure ended before foreground results");
    let until = Instant::now() + Duration::from_secs(2);
    while f.app.render_native_owner.test_stats().2 != 0 {
        crate::render_native::drain(&f.app);
        assert!(Instant::now() < until); std::thread::sleep(Duration::from_millis(1));
    }
    drop(holds);
}

#[test]
fn asd_internal_native_observation_charges_existing_main_work_budget() {
    let f = AsdEncodingFixture::new();
    let p = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap();
    let scope = crate::format_budget::Scope::enter().unwrap();
    assert!(crate::format_budget::steps(crate::format_budget::WORK));
    let value = crate::render_native::read(&f.app, 0, p, crate::format_native::Kind::Path);
    assert!(value.is_empty());
    assert_eq!(scope.finish(value).unwrap_err().reason, "work-limit");
}
