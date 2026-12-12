// ASD original MIT. Exact legacy producer, no Windows or injected runtime.
#[test]
fn asd_legacy_layout_busy_parser_cannot_block_main_or_publish_blank_success() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    let term = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = term.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(400));
    });
    ready.wait();
    let at = Instant::now();
    let value = crate::layout::dump_layout_json(&mut f.app);
    let elapsed = at.elapsed(); worker.join().unwrap();
    eprintln!("public_legacy_layout_parser_hold_ms=400 main_capture_us={} refused={}", elapsed.as_micros(), value.is_err());
    assert!(elapsed < Duration::from_millis(30), "legacy dump-layout waits on the Main parser mutex");
    assert!(value.is_err(), "busy parser published a successful layout");
    assert!(crate::layout::dump_layout_json(&mut f.app).is_ok(), "same pane did not recover");
}


#[test]
fn asd_legacy_layout_busy_background_is_atomic_for_freeze_and_published_endpoint() {
    use std::{sync::{Arc, Barrier}, time::{Duration, Instant}};
    let mut f = AsdEncodingFixture::new();
    let primary = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    let mut window = make_scrollback_app(false).windows.remove(0); window.id = 97;
    let term = crate::tree::active_pane(&window.root, &vec![]).unwrap().term.clone();
    f.app.windows.push(window);
    f.app.mode = crate::types::Mode::CopyMode;
    f.app.copy_anchor = Some((1, 2)); f.app.copy_pos = Some((2, 3));
    f.app.copy_pos_published = Some((6, 9));
    let stamp = f.app.asd_copy_authority.stamp().unwrap();
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = term.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(400));
    });
    ready.wait(); let at = Instant::now();
    let result = crate::layout::dump_layout_json(&mut f.app);
    let elapsed = at.elapsed(); worker.join().unwrap();
    assert!(elapsed < Duration::from_millis(30));
    assert_eq!(result.unwrap_err().kind(), std::io::ErrorKind::WouldBlock);
    assert!(!primary.lock().unwrap().screen().frozen());
    assert_eq!(f.app.copy_pos_published, Some((6, 9)));
    assert!(f.app.asd_copy_authority.matches(stamp));
    drop(crate::layout::dump_layout_json(&mut f.app).unwrap());
    assert!(primary.lock().unwrap().screen().frozen());
    assert_eq!(f.app.copy_pos_published, Some((2, 3)));
    f.app.mode = crate::types::Mode::Passthrough;
    drop(crate::layout::dump_layout_json(&mut f.app).unwrap());
    assert!(!primary.lock().unwrap().screen().frozen());
    assert_eq!(f.app.copy_pos_published, None);
}

#[test]
fn asd_legacy_layout_shared_parser_alias_is_locked_once_and_keeps_action_order() {
    let mut f = AsdEncodingFixture::new();
    let primary = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    let mut window = make_scrollback_app(false).windows.remove(0); window.id = 98;
    crate::tree::active_pane_mut(&mut window.root, &vec![]).unwrap().term = primary.clone();
    f.app.windows.push(window);
    f.app.mode = crate::types::Mode::CopyMode;
    drop(crate::layout::dump_layout_json(&mut f.app).unwrap());
    // Same as original sequential walk: the later inactive alias unfreezes.
    assert!(!primary.lock().unwrap().screen().frozen());
}

#[test]
fn asd_legacy_layout_exact_normal_and_copy_json_preserves_unicode_uri_and_geometry() {
    let mut f = AsdEncodingFixture::new();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().term.lock().unwrap()
        .process("\x1b[2J\x1b[H\x1b]8;;file:///public/legacy.md\x07\x1b[38;2;4;5;6;4:3m界🙂é\x1b]8;;\x07\x1b[0m".as_bytes());
    for mode in [crate::types::Mode::Passthrough, crate::types::Mode::CopyMode] {
        f.app.mode = mode;
        let copy = f.app.mode.in_copy();
        crate::layout::sync_copy_freeze(&mut f.app, copy);
        let expected = crate::layout::asd_legacy_layout_reference(&mut f.app).unwrap();
        let actual = crate::layout::dump_layout_json(&mut f.app).unwrap();
        assert!(actual.as_str() == expected, "legacy complete JSON bytes differ");
        let json: serde_json::Value = serde_json::from_str(&actual).unwrap();
        assert!(json["rows_v2"][0]["runs"].as_array().unwrap().iter().any(|run| run["link"] == "file:///public/legacy.md"));
    }
}

#[test]
fn asd_legacy_layout_title_is_rejected_before_clone_and_as_complete_resource_reply() {
    let mut f = AsdEncodingFixture::new();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "p".repeat(9 * 1024 * 1024);
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| crate::layout::dump_layout_json(&mut f.app));
    assert!(largest <= 65536);
    assert_eq!(crate::legacy_layout::Reply::result(result).to_string(), "ERROR: terminal layout resource limit");
}

#[test]
fn asd_legacy_layout_result_retains_quote_through_main_to_writer_then_retires() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let value = crate::layout::dump_layout_json(&mut f.app).unwrap();
    assert_eq!(pool.used.load(Ordering::Acquire), before + value.charged_bytes());
    let held = pool.used.load(Ordering::Acquire);
    let (tx, rx) = std::sync::mpsc::channel();
    tx.send(crate::legacy_layout::Reply::Value(value)).unwrap(); drop(tx);
    assert_eq!(pool.used.load(Ordering::Acquire), held);
    let reply = rx.recv().unwrap();
    assert!(reply.to_string().starts_with('{'));
    drop(reply); assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_legacy_layout_native_popup_moves_unique_payload_and_never_clones_shared_output() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    let value = crate::layout::dump_layout_json(&mut f.app).unwrap();
    let pointer = value.as_str().as_ptr(); let bytes = value.len();
    let other = value.clone();
    let pool = crate::transport_memory::global(); let held = pool.used.load(Ordering::Acquire);
    assert!(!crate::legacy_layout::native(&mut f.app, value));
    assert!(matches!(f.app.mode, crate::types::Mode::Passthrough));
    assert_eq!(pool.used.load(Ordering::Acquire), held);
    assert!(crate::legacy_layout::native(&mut f.app, other));
    match &f.app.mode {
        crate::types::Mode::PopupMode { output, .. } => {
            assert_eq!(output.len(), bytes); assert_eq!(output.as_ptr(), pointer);
        }
        _ => panic!("native semantic handoff lost original data"),
    }
}

#[test]
fn asd_legacy_layout_popup_dimensions_are_compatible_and_cannot_overflow() {
    let mut f = AsdEncodingFixture::new();
    for text in ["", "x", "first\nsecond", "界🙂é", &"p".repeat(65535), &"\n".repeat(65535)] {
        crate::legacy_layout::popup(&mut f.app, "public".into(), text.into());
        match &f.app.mode {
            crate::types::Mode::PopupMode { width, height, output, .. } => {
                assert_eq!(output, text);
                assert!((24..=120).contains(width)); assert!(*height >= 5);
                if text.len() < 60000 {
                    let lines: Vec<_> = text.lines().collect();
                    assert_eq!(*width, ((lines.iter().map(|s| s.len()).max().unwrap_or(40).max(20) + 4).min(120)) as u16);
                    assert_eq!(*height, (lines.len() as u16 + 2).max(5));
                }
            }
            _ => unreachable!(),
        }
    }
    assert!(!crate::native_popup::plain(&mut f.app,"rejected".into(),"\n".repeat(65536),u16::MAX));
    match &f.app.mode { crate::types::Mode::PopupMode { command,.. } => assert_eq!(command,"public"), _=>panic!() }
}

#[test]
fn asd_legacy_layout_partial_pool_refusal_does_not_change_copy_or_publish_endpoint() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    f.app.mode = crate::types::Mode::CopyMode;
    f.app.copy_pos_published = Some((6, 9));
    let term = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 6000).unwrap();
    let result = crate::layout::dump_layout_json(&mut f.app);
    assert_eq!(crate::legacy_layout::Reply::result(result).to_string(), "ERROR: terminal layout resource limit");
    assert!(!term.lock().unwrap().screen().frozen());
    assert_eq!(f.app.copy_pos_published, Some((6, 9)));
    drop(pressure); assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_legacy_layout_error_classes_never_become_empty_json_or_close_other_owner() {
    use std::io::{Error, ErrorKind};
    for (kind, text) in [(ErrorKind::WouldBlock, "ERROR: terminal layout parser busy"),
        (ErrorKind::OutOfMemory, "ERROR: terminal layout resource limit"),
        (ErrorKind::InvalidData, "ERROR: terminal layout unavailable")] {
        assert_eq!(crate::legacy_layout::Reply::result(Err(Error::from(kind))).to_string(), text);
    }
    let mut f = AsdEncodingFixture::new();
    assert!(crate::layout::dump_layout_json(&mut f.app).unwrap().starts_with('{'));
}

#[test]
fn asd_legacy_layout_encode_failure_cannot_publish_unpainted_copy_endpoint() {
    let mut f = AsdEncodingFixture::new();
    f.app.mode = crate::types::Mode::CopyMode;
    f.app.copy_anchor = Some((1, 2)); f.app.copy_pos = Some((2, 3));
    f.app.copy_pos_published = Some((6, 9));
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "p".repeat(9 * 1024 * 1024);
    let value = crate::layout::dump_layout_json(&mut f.app);
    assert!(value.is_err());
    assert_eq!(f.app.copy_pos_published, Some((6, 9)), "failed complete frame published a different painted selection");
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title.clear();
    drop(crate::layout::dump_layout_json(&mut f.app).unwrap());
    assert_eq!(f.app.copy_pos_published, Some((2, 3)));
}
