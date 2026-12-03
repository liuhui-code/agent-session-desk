use super::*;

#[test]
fn a_snapshot_cannot_allocate_outside_an_exhausted_shared_transport_pool() {
    let mut parser = vt100::Parser::new(3, 12, 0);
    parser.process(b"\x1b[31mowned\x1b[0m screen");
    let pool = crate::transport_memory::global();
    let held = pool.take(crate::transport_memory::LIMIT).unwrap();
    assert!(
        Snapshot::capture(parser.screen(), 3, 12, true, true).is_err(),
        "typed rows/content bypassed the full shared pool"
    );
    drop(held);
    assert!(Snapshot::capture(parser.screen(), 3, 12, true, true).is_ok());
}

#[test]
fn cached_rows_need_no_typed_storage_and_snapshot_owners_release_the_pool() {
    use std::sync::atomic::Ordering;
    let parser = vt100::Parser::new(3, 12, 0);
    let pool = crate::transport_memory::global();
    let held = pool.take(crate::transport_memory::LIMIT).unwrap();
    let empty = Snapshot::capture(parser.screen(), 3, 12, false, false).unwrap();
    assert!(empty.rows_v2.is_empty() && empty.content.is_empty());
    drop((empty, held));
    let before = pool.used.load(Ordering::Acquire);
    let captured = Snapshot::capture(parser.screen(), 3, 12, true, true).unwrap();
    assert!(pool.used.load(Ordering::Acquire) > before);
    drop(captured);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn snapshot_retains_native_width_styles_palette_and_explicit_links() {
    let mut parser = vt100::Parser::new(3, 20, 0);
    parser.process(b"\x1b]4;1;rgb:12/34/56\x07\x1b[31m\x1b[4:3m\x1b[58;2;9;8;7m\x1b]8;;file:///tmp/owned.md\x07");
    parser.process("界e\u{301}🙂".as_bytes());
    parser.process(b"\x1b]8;;\x07\x1b[0m end");
    let captured = Snapshot::capture(parser.screen(), 3, 20, true, true).unwrap();
    let run = &captured.rows_v2[0].runs[0];
    assert_eq!(run.text, "界e\u{301}🙂");
    assert_eq!(run.width, 5);
    assert_eq!(run.link.as_deref(), Some("file:///tmp/owned.md"));
    assert_eq!(run.fg, Color::Rgb(0x12, 0x34, 0x56));
    assert_eq!(run.ul, 3);
    assert_eq!(run.ulc, Color::Rgb(9, 8, 7));
    assert_eq!(captured.content[0][0].width, 2);
    assert_eq!(captured.content[0][1].width, 1);
    assert!(captured.content[0][0].underline);
}

#[test]
fn repeated_link_targets_refuse_before_cloning_a_large_run_graph() {
    let mut parser = vt100::Parser::new(24, 120, 0);
    let link = format!("https://example.invalid/{}", "x".repeat(4000));
    parser.process(format!("\x1b]8;;{link}\x07").as_bytes());
    for r in 0..24 {
        parser.process(format!("\x1b[{};1H", r + 1).as_bytes());
        for c in 0..120 {
            parser.process(if c % 2 == 0 {
                b"\x1b[31mx"
            } else {
                b"\x1b[32mx"
            });
        }
    }
    assert!(Snapshot::capture(parser.screen(), 24, 120, true, false).is_err());
    parser.process(b"\x1b]8;;\x07\x1b[0m\x1b[2J\x1b[Howned");
    assert!(Snapshot::capture(parser.screen(), 24, 120, true, false).is_ok());
}
