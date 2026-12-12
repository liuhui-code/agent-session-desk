// ASD original MIT. Original formatter/target resolution, public synthetic data.
#[test]
fn asd_default_listing_requests_keep_the_original_legacy_owner() {
    for all in [false, true] {
        let owner = crate::legacy_format::Owner::new();
        let (send, _) = std::sync::mpsc::channel();
        let request = if all { crate::types::CtrlReq::ListAllPanes(send) }
            else { crate::types::CtrlReq::ListPanes(send) };
        assert!(owner.admit(&request));
        assert!(crate::control_command::source_owned(), "default listing escaped its source budget");
        assert!(crate::format_task::supports(&request));
        drop(owner);
        assert!(!crate::control_command::source_owned());
    }
}
#[test]
fn asd_listing_history_is_per_target_and_keeps_original_active_pane() {
    let mut f = AsdEncodingFixture::new();
    f.app.windows[0] = make_window_with_two_panes(41, 82);
    let background = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![1]).unwrap();
    background.term.lock().unwrap().process(b"PUBLIC\r\n".repeat(100).as_slice());
    let count = background.term.lock().unwrap().screen().scrollback_filled();
    let bytes = background.term.lock().unwrap().screen().history_bytes();
    assert!(count > 0 && bytes > 0);
    let text = crate::format::format_list_panes(&f.app, "#{pane_id}:#{history_size}:#{history_bytes}", 0);
    assert_eq!(text.lines().collect::<Vec<_>>(), vec!["%41:0:0".to_string(), format!("%82:{}:{}",count,bytes)]);
    assert_eq!(f.app.windows[0].active_path, vec![0]);
}
#[test]
fn asd_default_listing_preserves_layout_float_geometry_unicode_and_terminators() {
    let mut f = AsdEncodingFixture::new();
    f.app.windows[0] = make_window_with_two_panes(41, 82);
    f.app.session_name = "界🐈".into();
    f.app.pane_base_index = 4;
    f.app.window_base_index = 3;
    f.app.window_indices.clear();
    f.app.windows[0].floating.push(crate::types::FloatingPane {
        pane: proxy_pane(83, 4, 6), id: 83, x: 2, y: 3, w: 8, h: 6,
        border: "single".into(), title: String::new(), position: None,
    });
    f.app.windows[0].floating_focus = Some(0);
    let limit = f.app.history_limit;
    let expected = format!("4: [5x10] [history 0/{0}, 0 bytes] %41\n5: [5x10] [history 0/{0}, 0 bytes] %82\n6: [6x4 3,4,0] [history 0/{0}, 0 bytes] %83 (active)\n", limit);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let actual = crate::default_listing::render(&f.app, false);
    assert_eq!(scope.finish(actual).unwrap(), expected);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let actual = crate::default_listing::render(&f.app, true);
    assert_eq!(scope.finish(actual).unwrap(), "界🐈:3: %41 [5x10]\n界🐈:3: %82 [5x10]\n界🐈:3: %83 [6x4]\n");
    assert_eq!(f.app.windows[0].active_path, vec![0]);
    assert_eq!(f.app.windows[0].floating_focus, Some(0));
}
#[test]
fn asd_default_listing_refuses_over_budget_result_without_publishing_prefix() {
    let mut f = AsdEncodingFixture::new();
    f.app.windows[0] = make_window_with_two_panes(41, 82);
    f.app.session_name = "x".repeat(4096);
    let scope = crate::format_budget::Scope::enter().unwrap();
    let value = crate::default_listing::render(&f.app, true);
    assert_eq!(scope.finish(value).unwrap_err().reason, "result-limit");
}
#[test]
fn asd_default_listing_error_is_exact_and_cannot_confuse_a_session_name() {
    assert!(crate::default_listing::check("ERROR: terminal format pane busy\n\n").is_err());
    assert!(crate::default_listing::check("ERROR: terminal format pane busy:0: %1 [80x24]\n").is_ok());
    assert!(crate::default_listing::check("ERROR: literal\n界🐈\n").is_ok());
}
