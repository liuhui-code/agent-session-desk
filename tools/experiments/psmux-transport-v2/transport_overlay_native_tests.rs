// ASD original MIT. Same actual AppState fixture as native encoder contracts.
#[test]
fn asd_overlay_refuses_before_allocating_outside_the_shared_pool() {
    use std::sync::atomic::Ordering;
    let fixture = AsdEncodingFixture::new();
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before).unwrap();
    let overlay = crate::popup::serialize_popup_overlay(&fixture.app);
    assert!(
        overlay.is_empty(),
        "popup allocated a complete uncharged overlay at the pool limit"
    );
    drop(overlay);
    assert_eq!(
        pool.used.load(Ordering::Acquire),
        crate::transport_memory::LIMIT
    );
    drop(pressure);
    assert!(!crate::popup::serialize_popup_overlay(&fixture.app).is_empty());
}

#[test]
fn asd_overlay_retains_its_charge_and_roundtrips_unicode_confirmation() {
    use std::sync::atomic::Ordering;
    let mut fixture = AsdEncodingFixture::new();
    let prompt = "public \"confirm\"\n界e\u{301}🙂";
    fixture.app.mode = crate::types::Mode::ConfirmMode {
        prompt: prompt.into(),
        command: String::new(),
        input: String::new(),
    };
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let overlay = crate::popup::serialize_popup_overlay(&fixture.app);
    assert!(!overlay.failed());
    assert!(pool.used.load(Ordering::Acquire) >= before + overlay.len());
    let value: serde_json::Value =
        serde_json::from_str(&format!("{{{}}}", overlay.trim_start_matches(','))).unwrap();
    assert_eq!(value["confirm_prompt"].as_str(), Some(prompt));
    drop(overlay);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_overlay_real_limit_rejects_the_whole_result_not_a_valid_prefix() {
    use std::sync::atomic::Ordering;
    let mut fixture = AsdEncodingFixture::new();
    fixture.app.mode = crate::types::Mode::ConfirmMode {
        prompt: "\0".repeat(crate::capture_text::MAX_LAYOUT / 6 + 1),
        command: String::new(),
        input: String::new(),
    };
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let overlay = crate::popup::serialize_popup_overlay(&fixture.app);
    assert!(overlay.failed());
    assert!(overlay.into_shared().is_err());
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_overlay_rows_keep_native_width_colors_and_underline_without_a_second_run_graph() {
    let fixture = AsdEncodingFixture::new();
    let pane = crate::tree::active_pane(&fixture.app.windows[0].root, &Vec::new()).unwrap();
    let mut parser = pane.term.lock().unwrap();
    parser.process(b"\x1b[2J\x1b[H\x1b[38;2;9;8;7m\x1b[4:3m");
    parser.process("界e\u{301}🙂".as_bytes());
    let mut out = crate::capture_text::CaptureText::new();
    out.push('[');
    crate::transport_overlay_rows::write(&mut out, parser.screen(), 3, 20);
    out.push(']');
    let encoded = out.finish().unwrap();
    let rows: serde_json::Value = serde_json::from_str(&encoded).unwrap();
    let run = &rows[0]["runs"][0];
    assert_eq!(run["text"], "界e\u{301}🙂");
    assert_eq!(run["width"], 5);
    assert_eq!(run["fg"], "rgb:9,8,7");
    assert_eq!(run["ul"], 3);
}
