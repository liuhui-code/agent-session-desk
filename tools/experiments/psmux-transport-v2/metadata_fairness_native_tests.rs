// ASD original MIT. Actual Main helper and original parser one-shot state.
#[test]
fn asd_busy_background_clipboard_yields_without_consuming_or_losing_the_payload() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    f.app.set_clipboard = "on".into();
    f.app.paste_buffers.clear();
    f.app.clipboard_osc52 = None;
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    parser.lock().unwrap().process(b"\x1b]52;c;UFVCTElDX0JHX0NMSVA=\x07");
    let mut foreground = make_scrollback_app(false).windows.remove(0);
    foreground.id = 81;
    if let crate::types::Node::Leaf(p) = &mut foreground.root { p.id = 82; }
    f.app.windows.push(foreground);
    f.app.active_idx = 1;
    let ready = Arc::new(Barrier::new(2));
    let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = parser.lock().unwrap();
        entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    ready.wait();
    let at = Instant::now();
    crate::server::helpers::drain_osc52(&mut f.app);
    let elapsed = at.elapsed();
    worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(30), "background metadata blocked Main: {:?}", elapsed);
    assert!(f.app.paste_buffers.is_empty(), "busy observation consumed the one-shot");
    assert!(f.app.clipboard_osc52.is_none());
    crate::server::helpers::drain_osc52(&mut f.app);
    assert_eq!(f.app.clipboard_osc52.take().as_deref(), Some("PUBLIC_BG_CLIP"));
    assert_eq!(f.app.paste_buffers, vec!["PUBLIC_BG_CLIP"]);
    crate::server::helpers::drain_osc52(&mut f.app);
    assert!(f.app.clipboard_osc52.is_none());
    assert_eq!(f.app.paste_buffers.len(), 1, "deferred payload was delivered twice");
    assert_eq!(f.app.active_idx, 1);
}

#[test]
fn asd_busy_title_observation_preserves_old_value_services_other_window_and_recovers() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    f.app.allow_set_title = true;
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.title_locked = false; p.title = "PUBLIC_OLD_BG".into();
    p.term.lock().unwrap().process(b"\x1b]0;PUBLIC_NEW_BG\x07");
    let parser = p.term.clone();
    let mut foreground = make_scrollback_app(false).windows.remove(0);
    foreground.id = 81;
    if let crate::types::Node::Leaf(p) = &mut foreground.root {
        p.id = 82; p.title_locked = false; p.title = "PUBLIC_OLD_FG".into();
        p.term.lock().unwrap().process(b"\x1b]0;PUBLIC_NEW_FG\x07");
    }
    f.app.windows.push(foreground); f.app.active_idx = 1;
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = parser.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    ready.wait(); let at = Instant::now();
    assert!(crate::server::helpers::propagate_osc_titles(&mut f.app));
    let elapsed = at.elapsed(); worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(30), "title observation blocked Main: {:?}", elapsed);
    assert_eq!(crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().title, "PUBLIC_OLD_BG");
    assert_eq!(crate::tree::active_pane(&f.app.windows[1].root, &vec![]).unwrap().title, "PUBLIC_NEW_FG");
    assert!(crate::server::helpers::propagate_osc_titles(&mut f.app));
    assert_eq!(crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().title, "PUBLIC_NEW_BG");
    assert!(!crate::server::helpers::propagate_osc_titles(&mut f.app));
}

#[test]
fn asd_busy_progress_observation_is_absent_then_recovers_without_fabricated_reset() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let f = AsdEncodingFixture::new();
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    parser.lock().unwrap().process(b"\x1b]9;4;2;37\x07");
    assert_eq!(crate::server::helpers::active_pane_progress(&f.app), Some((2, 37)));
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = parser.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    ready.wait(); let at = Instant::now();
    let observation = crate::server::helpers::active_pane_progress(&f.app);
    let elapsed = at.elapsed(); worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(30), "progress blocked Main: {:?}", elapsed);
    assert_eq!(observation, None, "busy is not a real reset/progress value");
    assert_eq!(crate::server::helpers::active_pane_progress(&f.app), Some((2, 37)));
}

#[test]
fn asd_busy_mouse_attribution_keeps_owner_then_reads_mode_and_alt_together() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    pane.child_pid = None;
    pane.mouse_proto_owner = Some((vt100::MouseProtocolMode::Press, true));
    pane.term.lock().unwrap().process(b"\x1b[?1049h\x1b[?1003h");
    let parser = pane.term.clone();
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = parser.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    ready.wait(); let at = Instant::now();
    crate::window_ops::update_mouse_proto_owner(pane);
    let elapsed = at.elapsed(); worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(30), "mouse attribution blocked Main: {:?}", elapsed);
    assert_eq!(pane.mouse_proto_owner, Some((vt100::MouseProtocolMode::Press, true)));
    crate::window_ops::update_mouse_proto_owner(pane);
    assert_eq!(pane.mouse_proto_owner, Some((vt100::MouseProtocolMode::AnyMotion, true)));
}

#[test]
fn asd_busy_background_clipboard_does_not_starve_ready_foreground_payload() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    f.app.set_clipboard = "on".into(); f.app.paste_buffers.clear(); f.app.clipboard_osc52 = None;
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    parser.lock().unwrap().process(b"\x1b]52;c;Qkc=\x07");
    let mut foreground = make_scrollback_app(false).windows.remove(0);
    foreground.id = 81;
    if let crate::types::Node::Leaf(p) = &mut foreground.root {
        p.id = 82; p.term.lock().unwrap().process(b"\x1b]52;c;Rkc=\x07");
    }
    f.app.windows.push(foreground); f.app.active_idx = 1;
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = parser.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(500));
    });
    ready.wait(); let at = Instant::now();
    crate::server::helpers::drain_osc52(&mut f.app);
    let elapsed = at.elapsed(); worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(30));
    assert_eq!(f.app.clipboard_osc52.take().as_deref(), Some("FG"));
    crate::server::helpers::drain_osc52(&mut f.app);
    assert_eq!(f.app.clipboard_osc52.take().as_deref(), Some("BG"));
    crate::server::helpers::drain_osc52(&mut f.app);
    assert!(f.app.clipboard_osc52.is_none());
    assert_eq!(f.app.paste_buffers, vec!["BG", "FG"]);
}

#[test]
fn asd_alternate_screen_format_observes_named_pane_without_changing_focus() {
    let mut f = AsdEncodingFixture::new();
    f.app.windows[0] = make_window_with_two_panes(41, 82);
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![1]).unwrap()
        .term.lock().unwrap().process(b"\x1b[?1049h\x1b[?1003h");
    assert_eq!(crate::format::expand_format_for_pane_by_id("#{alternate_on}", &f.app, 82), "1");
    assert_eq!(crate::format::expand_format_for_pane_by_id("#{alternate_on}", &f.app, 41), "0");
    let listed = crate::format::format_list_panes(&f.app, "#{pane_id}:#{alternate_on}", 0);
    assert_eq!(listed.lines().collect::<Vec<_>>(), vec!["%41:0", "%82:1"]);
    assert_eq!(f.app.windows[0].active_path, vec![0]);
}
