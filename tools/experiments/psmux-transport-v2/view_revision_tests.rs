use vt100_psmux::Parser;

#[test]
fn copy_snapshot_revision_is_independent_of_live_output() {
    let mut live = Parser::new(3, 8, 30);
    live.process(b"first\r\nsecond");
    let mut frozen = live.snapshot();
    let before = frozen.view_revision();
    live.process(b"\r\nthird");
    assert_eq!(frozen.view_revision(), before);
    assert_ne!(live.view_revision(), before);
    frozen.screen_mut().set_scrollback(1);
    assert_ne!(frozen.view_revision(), before);
    let scrolled = frozen.view_revision();
    frozen.screen_mut().set_size(4, 10);
    assert_ne!(frozen.view_revision(), scrolled);
}

#[test]
fn parser_and_mutable_screen_access_invalidate_cached_views() {
    let mut parser = Parser::new(3, 8, 30);
    let initial = parser.view_revision();
    parser.process(b"");
    assert_eq!(parser.view_revision(), initial);
    parser.process(b"\x1b[31mA\x1b[0m");
    assert!(parser.view_revision() > initial);
    let first = parser.view_revision();
    parser.screen_mut().set_scrollback(0);
    assert!(parser.view_revision() > first);
    let _ = parser.screen();
    assert_eq!(parser.view_revision(), first + 1);
}

#[test]
fn draining_nonvisual_notifications_does_not_invalidate_the_grid() {
    let mut parser = Parser::new(3, 8, 30);
    parser.process(b"A\x07\x1b]52;c;QUJD\x07");
    let revision = parser.view_revision();
    assert!(parser.take_audible_bell());
    assert!(parser.take_clipboard().is_some());
    assert!(!parser.take_squelch_cleared());
    assert_eq!(parser.view_revision(), revision);
    assert!(!parser.take_audible_bell());
    assert!(parser.take_clipboard().is_none());
}
