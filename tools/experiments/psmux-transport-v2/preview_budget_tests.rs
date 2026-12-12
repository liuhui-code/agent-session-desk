// ASD original MIT. Original WindowDump producer, synthetic empty layout.
fn asd_empty_preview_layout() -> crate::layout::LayoutJson {
    crate::layout::LayoutJson::Split { kind: "Horizontal".into(), sizes: vec![], children: vec![] }
}
#[test]
fn asd_preview_rejects_padding_before_an_unpaid_large_allocation() {
    let mut f = AsdEncodingFixture::new();
    f.app.pane_border_style = "#{p1048576:x}".into();
    let wid = f.app.windows[0].id;
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout()).unwrap()
    });
    eprintln!("public_preview_padding=1048576 largest_allocation={}", largest);
    assert!(largest <= 65536, "preview style bypassed producer admission");
    let json: serde_json::Value = serde_json::from_str(&value).unwrap();
    assert_eq!(json["pane_border_style"], "");
    assert_eq!(json["layout"]["type"], "split");
}

#[test]
fn asd_preview_busy_parser_cannot_block_main_or_publish_a_blank_success() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    let term = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    let wid = f.app.windows[0].id;
    let ready = Arc::new(Barrier::new(2)); let entered = ready.clone();
    let worker = std::thread::spawn(move || {
        let _held = term.lock().unwrap(); entered.wait();
        std::thread::sleep(Duration::from_millis(400));
    });
    ready.wait();
    let at = Instant::now();
    let value = crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid));
    let elapsed = at.elapsed(); worker.join().unwrap();
    eprintln!("public_preview_parser_hold_ms=400 main_capture_us={}", elapsed.as_micros());
    assert!(elapsed < Duration::from_millis(30), "preview blocked Main on a parser mutex");
    assert!(value.is_err(), "a missing parser observation became a valid blank layout");
    let recovered = crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid));
    assert!(recovered.is_ok(), "same original pane could not recover after parser release");
}

#[test]
fn asd_preview_literal_priority_and_target_styles_match_original_schema() {
    let mut f = AsdEncodingFixture::new();
    let wid = f.app.windows[0].id;
    f.app.windows[0].name = "fg=blue".into();
    f.app.pane_border_style = "#{window_name}".into();
    f.app.pane_active_border_style = "fg=red".into();
    f.app.env_scopes.global_hidden.insert("pane-border-lines".into(), "double".into());
    f.app.environment.insert("pane-border-lines".into(), "heavy".into());
    f.app.user_options.insert("pane-border-indicators".into(), "arrows".into());
    for user in [None, Some("single"), Some("")] {
        if let Some(value) = user { f.app.user_options.insert("pane-border-lines".into(), value.into()); }
        else { f.app.user_options.remove("pane-border-lines"); }
        let expected = crate::server::options::get_option_value(&f.app, "pane-border-lines");
        let encoded = crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout()).unwrap();
        let json: serde_json::Value = serde_json::from_str(&encoded).unwrap();
        assert_eq!(json["border_lines"], expected);
        assert_eq!(json["border_indicators"], "arrows");
        assert_eq!(json["pane_border_style"], "fg=blue");
        assert_eq!(json["pane_active_border_style"], "fg=red");
        assert_eq!(json["floating_pane_focused"], false);
    }
    f.app.user_options.remove("pane-border-lines"); f.app.environment.remove("pane-border-lines");
    let encoded = crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout()).unwrap();
    let json: serde_json::Value = serde_json::from_str(&encoded).unwrap();
    assert_eq!(json["border_lines"], "double");
}
#[test]
fn asd_preview_rejects_oversized_literals_before_copy_and_keeps_no_partial_reply() {
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    f.app.user_options.insert("pane-border-lines".into(), "x".repeat(1048576));
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout())
    });
    assert!(value.is_err()); assert!(largest <= 65536);
    assert_eq!(crate::preview_budget::Reply::result(value).to_string(), "ASD-VIEW-ERROR resource-limit");
}
#[test]
fn asd_preview_reply_owns_encoded_capacity_until_last_writer_reference_retires() {
    use std::sync::atomic::Ordering;
    let f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let baseline = crate::transport_memory::global().used.load(Ordering::Acquire);
    let value = crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout()).unwrap();
    let held = crate::transport_memory::global().used.load(Ordering::Acquire);
    assert_eq!(held - baseline, value.charged_bytes());
    let peer = value.clone(); drop(value);
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), held);
    let reply = crate::preview_budget::Reply::Value(peer);
    assert!(reply.to_string().starts_with('{'));
    drop(reply);
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), baseline);
}
#[test]
fn asd_preview_output_budget_and_full_pool_reject_complete_records() {
    use std::sync::atomic::Ordering;
    let large = crate::layout::LayoutJson::Split { kind: "x".repeat(9 * 1024 * 1024), sizes: vec![], children: vec![] };
    assert_eq!(crate::preview_budget::Reply::result(crate::preview_budget::layout(&large)).to_string(), "ASD-VIEW-ERROR resource-limit");
    let f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let used = crate::transport_memory::global().used.load(Ordering::Acquire);
    let pressure = crate::transport_memory::global().take(crate::transport_memory::LIMIT - used).unwrap();
    assert!(crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout()).is_err());
    assert!(crate::preview_budget::layout(&asd_empty_preview_layout()).is_err());
    drop(pressure);
    assert!(crate::preview_budget::state(&f.app, wid, asd_empty_preview_layout()).is_ok());
}
#[test]
fn asd_preview_nested_capture_cannot_clear_an_earlier_busy_observation() {
    let term = std::sync::Mutex::new(42);
    let held = term.lock().unwrap();
    let result = crate::preview_capture::run(|| {
        assert!(crate::preview_capture::parser(&term).is_err());
        assert!(crate::preview_capture::run(|| Ok(())).is_err());
        Ok(())
    });
    assert_eq!(result.unwrap_err().kind(), std::io::ErrorKind::WouldBlock);
    drop(held);
    assert!(crate::preview_capture::run(|| Ok(())).is_ok());
    assert!(!crate::preview_capture::failed());
}
