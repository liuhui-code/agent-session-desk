// ASD original MIT. Actual internal provider/evaluator search boundaries.
#[test]
fn asd_internal_search_refuses_long_pattern_before_regex_allocation() {
    use crate::format_context::Context;
    let f = AsdEncodingFixture::new();
    let pattern = "p".repeat(32768);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| f.app.search(&pattern, true, false, 0));
    let result = scope.finish(value);
    eprintln!("public_search_pattern_bytes=32768 largest_allocation={} refused={}", largest, result.is_err());
    assert!(result.is_err(), "internal search bypassed the shared producer budget");
    assert!(largest <= 65536, "regex allocated before admission: {}", largest);
}

#[cfg(not(windows))]
#[test]
fn asd_internal_search_slow_producer_never_blocks_main_render() {
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    f.app.status_left = "#{C:PUBLIC_SLOW_SEARCH}".into();
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.term.lock().unwrap().process(b"\x1b[HPUBLIC_SLOW_SEARCH");
    let hold = crate::render_search_probe::Hold::new(400);
    let at = Instant::now();
    let first = crate::server::helpers::expand_status_formats(&f.app, "default");
    let elapsed = at.elapsed();
    eprintln!("synthetic_search_delay_ms=400 main_render_us={}", elapsed.as_micros());
    assert!(elapsed < Duration::from_millis(40), "internal search blocked Main");
    assert!(first.status_left.is_empty(), "unobserved row was fabricated");
    let until = Instant::now() + Duration::from_secs(1);
    while hold.calls() == 0 { assert!(Instant::now() < until); std::thread::sleep(Duration::from_millis(1)); }
    asd_wait_native_reply(&f.app);
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "0");
    assert_eq!(hold.calls(), 1);
}

#[cfg(not(windows))]
#[test]
fn asd_internal_search_scroll_without_new_output_never_reuses_old_row() {
    use crate::format_context::Context;
    use std::sync::{Arc, Mutex};
    let mut f = AsdEncodingFixture::new();
    f.app.status_left = "#{C:PUBLIC_VIEW}".into();
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.term = Arc::new(Mutex::new(vt100::Parser::new(8, 40, 32)));
    p.last_rows = 8; p.last_cols = 40;
    {
        let mut parser = p.term.lock().unwrap();
        for _ in 0..20 { parser.process(b"PUBLIC_OLD\r\n"); }
        parser.process(b"\x1b[2J\x1b[HPUBLIC_VIEW");
    }
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    asd_wait_native_reply(&f.app);
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "0");
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.term.lock().unwrap().screen_mut().set_scrollback(1);
    assert_eq!(f.app.search("PUBLIC_VIEW", false, false, 0), "1", "public fixture must change the visible row");
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty(),
        "new viewport reused a row from the old visible screen");
    asd_wait_native_reply(&f.app);
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "1");
}

#[test]
fn asd_internal_search_adjacent_wide_unicode_is_not_split_by_continuation_cells() {
    use std::sync::{Arc, Mutex};
    let parser = Arc::new(Mutex::new(vt100::Parser::new(2, 40, 4)));
    parser.lock().unwrap().process("first\r\n界🙂é".as_bytes());
    let value = crate::format_task_search::observe(&parser, 2, 40, "界🙂é", false, false, || Ok(())).unwrap();
    assert_eq!(value, "1", "wide continuation cells inserted spaces into searchable text");
}

#[test]
fn asd_internal_search_exhausted_work_cannot_copy_a_key_or_compile_regex() {
    use crate::format_context::Context;
    let f = AsdEncodingFixture::new();
    for asynchronous in [false, true] {
        let scope = crate::format_budget::Scope::enter().unwrap();
        assert!(crate::format_budget::steps(crate::format_budget::WORK));
        let guard = asynchronous.then(crate::format::AsyncFormatGuard::new);
        let (value, largest) = crate::wire_json::allocation_probe::measure(|| f.app.search("PUBLIC", false, false, 0));
        drop(guard);
        assert_eq!(scope.finish(value).unwrap_err().reason, "work-limit");
        eprintln!("search_exhausted_work asynchronous={} largest_allocation={}", asynchronous, largest);
        assert_eq!(largest, 0, "exhausted work still allocated before admission");
    }
}

#[test]
fn asd_internal_search_common_producer_preserves_literals_regex_case_and_limits() {
    use std::sync::{Arc, Mutex};
    let parser = Arc::new(Mutex::new(vt100::Parser::new(2, 40, 4)));
    parser.lock().unwrap().process("zero.literal.*\r\n界🙂é".as_bytes());
    for (pattern, regex, insensitive, expected) in [
        ("zero.literal.*", false, false, "0"), ("ZERO.LITERAL.*", false, false, ""),
        ("ZERO.LITERAL.*", false, true, "0"), ("^zero[.]literal[.][*]", true, false, "0"),
        ("[", true, false, ""), ("", false, false, ""), ("界🙂é", true, false, "1"),
        ("public_absent", false, false, ""),
    ] {
        assert_eq!(crate::format_task_search::observe(&parser, 2, 40, pattern, regex, insensitive, || Ok(())).unwrap(), expected);
    }
    for pattern in [r"\p{L}".repeat(128), r"[\p{L}\p{N}\p{S}]".repeat(32)] {
        let (value, largest) = crate::wire_json::allocation_probe::measure(||
            crate::format_task_search::observe(&parser, 2, 40, &pattern, true, true, || Ok(())));
        eprintln!("bounded_search_regex pattern_bytes={} largest_allocation={} refused={}", pattern.len(), largest, value.is_err());
        assert!(largest <= 1024 * 1024, "single allocation exceeded the original opaque regex workspace");
    }
    assert_eq!(crate::format_task_search::observe(&parser, 501, 200, "public", false, false, || Ok(())).unwrap_err().reason, "resource-limit");
}

#[test]
fn asd_internal_search_busy_or_cancelled_is_not_a_successful_no_match() {
    use std::sync::{Arc, Mutex};
    let parser = Arc::new(Mutex::new(vt100::Parser::new(2, 40, 4)));
    parser.lock().unwrap().process(b"public");
    let held = parser.lock().unwrap();
    let at = std::time::Instant::now();
    assert_eq!(crate::format_task_search::observe(&parser, 2, 40, "public", false, false, || Ok(())).unwrap_err().reason, "busy");
    assert!(at.elapsed() < std::time::Duration::from_millis(40));
    drop(held);
    assert_eq!(crate::format_task_search::observe(&parser, 2, 40, "public", false, false, || Err(crate::format_task::error("closed"))).unwrap_err().reason, "closed");
    assert_eq!(crate::format_task_search::observe(&parser, 2, 40, "public", false, false, || Ok(())).unwrap(), "0");
}

#[cfg(not(windows))]
fn asd_search_fixture() -> AsdEncodingFixture {
    let mut f = AsdEncodingFixture::new();
    f.app.status_left = "#{C:PUBLIC_SLOW_SEARCH}".into();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().term.lock().unwrap().process(b"\x1b[HPUBLIC_SLOW_SEARCH");
    f
}
#[cfg(not(windows))]
fn asd_wait_search_calls(hold: &crate::render_search_probe::Hold, count: usize) {
    let until = std::time::Instant::now() + std::time::Duration::from_millis(200);
    while hold.calls() != count {
        assert!(std::time::Instant::now() < until, "search worker did not reach the public boundary");
        std::thread::sleep(std::time::Duration::from_millis(1));
    }
}
#[cfg(not(windows))]
#[test]
fn asd_internal_search_pending_reads_deduplicate_and_publish_once() {
    let f = asd_search_fixture();
    let hold = crate::render_search_probe::Hold::new(400);
    for _ in 0..20 { assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty()); }
    asd_wait_search_calls(&hold, 1);
    assert_eq!(f.app.render_native_owner.test_stats().2, 1);
    asd_wait_native_reply(&f.app);
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "0");
    assert_eq!(hold.calls(), 1);
    assert_eq!(crate::render_native::drain(&f.app), (0, false));
}
#[cfg(not(windows))]
#[test]
fn asd_internal_search_late_results_cannot_survive_screen_run_or_session_changes() {
    use std::sync::{Arc, atomic::{AtomicU64, Ordering}};
    for change in 0..7 {
        let mut f = asd_search_fixture();
        let hold = crate::render_search_probe::Hold::new(400);
        assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
        asd_wait_search_calls(&hold, 1);
        let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
        match change {
            0 => { p.data_version.fetch_add(1, Ordering::Release); },
            1 => { p.term = Arc::new(std::sync::Mutex::new(vt100::Parser::new(p.last_rows, p.last_cols, 4))); },
            2 => { p.last_cols += 1; },
            3 => { p.data_version = Arc::new(AtomicU64::new(0)); },
            4 => { f.app.windows.clear(); },
            5 => { f.app.session_id += 1; },
            _ => { p.dead = !p.dead; },
        }
        let at = std::time::Instant::now();
        crate::render_native::poll(&f.app);
        assert!(at.elapsed() < std::time::Duration::from_millis(40));
        assert_eq!(f.app.render_native_owner.test_stats().2, 1, "revocation refunded a running original job");
        asd_wait_native_reply(&f.app);
        assert_eq!(f.app.render_native_owner.test_stats().1, 0, "stale screen/Run populated the cache");
    }
}
#[cfg(not(windows))]
#[test]
fn asd_internal_search_timeout_and_owner_close_keep_original_quota_until_return() {
    use std::time::Duration;
    let baseline = crate::transport_memory::tests::quiescent_baseline();
    let mut f = asd_search_fixture();
    let hold = crate::render_search_probe::Hold::new(3500);
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    asd_wait_search_calls(&hold, 1);
    std::thread::sleep(Duration::from_millis(3100));
    crate::render_native::poll(&f.app);
    for _ in 0..20 { assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty()); }
    assert_eq!(hold.calls(), 1);
    assert_eq!(f.app.render_native_owner.test_stats().2, 1);
    let peer = crate::format_task::background_slot().unwrap();
    assert!(crate::format_task::background_slot().is_none()); drop(peer);
    drop(std::mem::replace(&mut f.app.render_native_owner, crate::render_native::Owner::new()));
    let used = crate::transport_memory::global().used.load(std::sync::atomic::Ordering::Acquire);
    assert!(used >= baseline + 2 * 512 * 1024 + 768 * 1024);
    drop(f);
    assert_eq!(crate::transport_memory::tests::quiescent_baseline(), baseline);
}

#[cfg(not(windows))]
#[test]
fn asd_internal_two_slow_search_panes_reserve_two_real_foreground_jobs() {
    use crate::types::CtrlReq;
    use std::sync::mpsc;
    use std::time::{Duration, Instant};
    let mut f = asd_search_fixture();
    let mut w = make_scrollback_app(false).windows.remove(0); w.id = 82;
    let p = crate::tree::active_pane_mut(&mut w.root, &vec![]).unwrap();
    p.id = 83; p.child_pid = Some(998877); p.dead = false;
    f.app.windows.push(w);
    let hold = crate::render_search_probe::Hold::new(400);
    {
        let _async = crate::format::AsyncFormatGuard::new();
        for wi in 0..2 { assert!(crate::format::expand_format_for_window("#{C:PUBLIC_SLOW_SEARCH}", &f.app, wi).is_empty()); }
    }
    let entered = Instant::now() + Duration::from_millis(100);
    while hold.calls() != 2 { assert!(Instant::now() < entered); std::thread::sleep(Duration::from_millis(1)); }
    assert!(crate::format_task::background_slot().is_none());
    let (main, receive) = mpsc::channel(); f.app.control_tx = Some(main.clone());
    let (client, _notifications) = crate::control_queue::channel(None).unwrap();
    let mut holds = Vec::new(); let mut replies = Vec::new();
    for text in ["PUBLIC_SEARCH_FRONT_ONE", "PUBLIC_SEARCH_FRONT_TWO"] {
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
            assert!(Instant::now() < until, "search background work starved foreground");
            asd_dynamic_step(&mut f.app, &receive);
        }
    }
    eprintln!("synthetic_search_panes=2 delay_ms=400 real_foreground_jobs=2 complete_us={}", at.elapsed().as_micros());
    assert_eq!(crate::render_native::drain(&f.app).0, 0, "search pressure ended before foreground results");
    let until = Instant::now() + Duration::from_secs(2);
    while f.app.render_native_owner.test_stats().2 != 0 {
        crate::render_native::drain(&f.app);
        assert!(Instant::now() < until); std::thread::sleep(Duration::from_millis(1));
    }
    drop(holds);
}


#[cfg(not(windows))]
#[test]
fn asd_internal_search_invalidation_publishes_dirty_even_without_a_new_result() {
    use std::sync::atomic::Ordering;
    let mut f = asd_search_fixture();
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left.is_empty());
    asd_wait_native_reply(&f.app);
    assert_eq!(crate::server::helpers::expand_status_formats(&f.app, "default").status_left, "0");
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.term.lock().unwrap().process(b"\x1b[2J\x1b[HPUBLIC_ABSENT");
    p.data_version.fetch_add(1, Ordering::Release);
    crate::render_native::poll(&f.app);
    assert_eq!(f.app.render_native_owner.test_stats().1, 0);
    assert_eq!(crate::render_native::drain(&f.app), (0, true),
        "cache invalidation could not retire the old published Tab label");
    assert_eq!(crate::render_native::drain(&f.app), (0, false), "dirty repeated without a change");
}
