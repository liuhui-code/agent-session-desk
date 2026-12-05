// ASD original MIT. Included in the pinned native window_ops test scope to
// reuse its real parser/copy fixture; no socket, real PTY or host clipboard.
#[test]
fn asd_copy_authority_rejects_peer_cursor_aba() {
    let mut app = make_scrollback_app(true);
    crate::copy_mode::enter_copy_mode(&mut app);
    super::handle_pane_mouse(&mut app, 41, 0, 2, 2, true);
    super::handle_pane_mouse(&mut app, 41, 32, 8, 3, true);
    let stamp = app.asd_copy_authority.stamp().unwrap();
    let pos = app.copy_pos;
    crate::copy_mode::move_copy_cursor(&mut app, 1, 0);
    crate::copy_mode::move_copy_cursor(&mut app, -1, 0);
    assert_eq!(app.copy_pos, pos);
    assert!(!app.asd_copy_authority.matches(stamp));
}
#[test]
fn asd_copy_authority_stable_for_frozen_view_live_output_and_idle_poll() {
    let mut app = make_scrollback_app(true);
    crate::copy_mode::enter_copy_mode(&mut app);
    super::handle_pane_mouse(&mut app, 41, 0, 2, 2, true);
    super::handle_pane_mouse(&mut app, 41, 32, 8, 3, true);
    let stamp = app.asd_copy_authority.stamp().unwrap();
    let pane = crate::tree::active_pane_mut(&mut app.windows[0].root, &Vec::new()).unwrap();
    pane.live_parser().lock().unwrap().process(b"ordinary live output\r\n");
    for _ in 0..100 {
        crate::copy_mode::sync_copy_snapshot(&mut app);
        assert!(!crate::copy_mode::tick_auto_refresh(&mut app));
        crate::layout::dump_layout_json(&mut app).unwrap();
        assert!(app.asd_copy_authority.matches(stamp));
    }
}
#[test]
fn asd_copy_authority_legacy_mouse_prompt_and_reentry_revoke() {
    let mut app = make_scrollback_app(true);
    crate::copy_mode::enter_copy_mode(&mut app);
    let stamp = app.asd_copy_authority.stamp().unwrap();
    super::handle_pane_mouse(&mut app, 41, 0, 2, 2, true);
    assert!(!app.asd_copy_authority.matches(stamp));
    let stamp = app.asd_copy_authority.stamp().unwrap();
    crate::server::run_send_keys_x(&mut app, "search-forward", 1).unwrap();
    assert!(!app.asd_copy_authority.matches(stamp));
    let stamp = app.asd_copy_authority.stamp().unwrap();
    crate::copy_mode::exit_copy_mode(&mut app);
    crate::copy_mode::enter_copy_mode(&mut app);
    assert!(!app.asd_copy_authority.matches(stamp));
}
