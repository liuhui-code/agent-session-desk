// ASD original MIT. Exact automatic/legacy fast-layout producer.
fn asd_fast_view_locked(in_copy: bool, background: bool) {
    use std::{sync::{Arc, Barrier}, time::{Duration, Instant}};
    let mut f = AsdEncodingFixture::new();
    if in_copy { f.app.mode = crate::types::Mode::CopyMode; }
    let term = if background {
        let mut window = make_scrollback_app(false).windows.remove(0); window.id = 99;
        let term = crate::tree::active_pane(&window.root, &vec![]).unwrap().term.clone();
        f.app.windows.push(window); term
    } else { crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone() };
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = term.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(400));
    });
    ready.wait(); let at = Instant::now();
    let value = crate::layout::dump_layout_json_fast(&mut f.app);
    let elapsed = at.elapsed(); worker.join().unwrap();
    eprintln!("public_fast_view_parser_hold_ms=400 copy={} background={} main_capture_us={} refused={}", in_copy, background, elapsed.as_micros(), value.is_err());
    assert!(elapsed < Duration::from_millis(30), "fast layout waited on Main");
    assert!(value.is_err(), "busy parser published blank/successful layout");
    assert!(crate::layout::dump_layout_json_fast(&mut f.app).is_ok());
}
#[test]
fn asd_fast_view_busy_target_is_nonblocking() { asd_fast_view_locked(false, false); }
#[test]
fn asd_fast_view_busy_background_is_nonblocking() { asd_fast_view_locked(false, true); }
#[test]
fn asd_fast_view_busy_copy_is_nonblocking() { asd_fast_view_locked(true, false); }

#[test]
fn asd_fast_view_matches_unscoped_original_normal_copy_and_compact_bytes() {
    let mut f = AsdEncodingFixture::new();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().term.lock().unwrap()
        .process("\x1b[2J\x1b[H\x1b]8;;file:///public/fast.md\x07\x1b[38;2;4;5;6;4:3m界🙂é\x1b]8;;\x07\x1b[0m".as_bytes());
    for copy in [false, true] { for legacy in [false, true] {
        f.app.mode = if copy { crate::types::Mode::CopyMode } else { crate::types::Mode::Passthrough };
        let expected = crate::layout::asd_fast_view_reference(&mut f.app, legacy).unwrap();
        let actual = crate::layout::dump_layout_json_fast_for_view(&mut f.app, legacy).unwrap();
        assert!(actual.as_bytes() == expected.as_bytes(), "original fast JSON bytes changed");
    } }
}

#[test]
fn asd_fast_view_bad_shape_refuses_before_scanning_large_native_sizes() {
    let mut f = AsdEncodingFixture::new();
    let empty = crate::types::Node::Split { kind: crate::types::LayoutKind::Horizontal, sizes: vec![], children: vec![] };
    let root = std::mem::replace(&mut f.app.windows[0].root, empty);
    f.app.windows[0].root = crate::types::Node::Split {
        kind: crate::types::LayoutKind::Horizontal, sizes: vec![1; 1048576], children: vec![root],
    };
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| crate::layout::dump_layout_json_fast(&mut f.app));
    assert!(value.is_err()); assert!(largest < 65536, "shape allocated before admission");
}

#[test]
fn asd_fast_view_failure_cannot_publish_a_different_painted_endpoint() {
    let mut f = AsdEncodingFixture::new();
    f.app.mode = crate::types::Mode::CopyMode;
    f.app.copy_anchor = Some((1, 2)); f.app.copy_pos = Some((2, 3));
    f.app.copy_pos_published = Some((6, 9));
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "p".repeat(9 * 1024 * 1024);
    assert!(crate::layout::dump_layout_json_fast(&mut f.app).is_err());
    assert_eq!(f.app.copy_pos_published, Some((6, 9)));
}

#[test]
fn asd_fast_view_refresh_busy_live_parser_preserves_original_copy_and_version() {
    use std::{sync::{Arc, Barrier, atomic::Ordering}, time::{Duration, Instant}};
    let mut f = AsdEncodingFixture::new();
    crate::copy_mode::enter_copy_mode(&mut f.app);
    f.app.copy_refresh_live = true; f.app.copy_refresh_version = 0;
    let p = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap();
    p.data_version.fetch_add(1, Ordering::Relaxed);
    let live = p.live_term.as_ref().unwrap().clone(); let old = p.term.clone();
    let stamp = f.app.asd_copy_authority.stamp().unwrap();
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = live.lock().unwrap(); entered.wait(); std::thread::sleep(Duration::from_millis(400));
    });
    ready.wait(); let at = Instant::now();
    crate::legacy_state::clear_tests();
    crate::fast_view::refresh(&mut f.app);
    assert!(!crate::legacy_state::push_ready(), "busy automatic refresh could publish the old copy and clear dirty");
    let result = crate::fast_view::observe(&mut f.app, |app| crate::copy_mode::tick_auto_refresh(app));
    let elapsed = at.elapsed(); worker.join().unwrap();
    assert!(result.is_err()); assert!(elapsed < Duration::from_millis(30));
    assert_eq!(f.app.copy_refresh_version, 0);
    assert!(f.app.asd_copy_authority.matches(stamp));
    assert!(Arc::ptr_eq(&old, &crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term));
    assert!(crate::fast_view::observe(&mut f.app, |app| crate::copy_mode::tick_auto_refresh(app)).is_ok());
    assert!(f.app.copy_refresh_version > 0);
    crate::legacy_state::clear_tests();
}
