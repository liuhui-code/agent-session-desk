// ASD original MIT. Actual typed WindowDump producer admission.
#[test]
fn asd_typed_preview_rejects_oversized_title_before_cloning() {
    let mut f = AsdEncodingFixture::new();
    let wid = f.app.windows[0].id;
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "p".repeat(9 * 1024 * 1024);
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid))
    });
    eprintln!("public_typed_title_bytes=9437184 largest_allocation={} refused={}", largest, value.is_err());
    assert!(value.is_err(), "typed layout cloned a title before producer admission");
    assert!(largest <= 65536, "unpaid typed title allocation: {}", largest);
}

#[test]
fn asd_typed_preview_link_copy_cannot_bypass_the_shared_pool() {
    use std::sync::{Arc, Mutex, atomic::Ordering};
    let mut f = AsdEncodingFixture::new();
    let wid = f.app.windows[0].id;
    let uri = "file:///public/".to_string() + &"p".repeat(32768);
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.term = Arc::new(Mutex::new(vt100::Parser::new(8, 40, 4)));
    {
        let mut parser = p.term.lock().unwrap();
        parser.screen_mut().set_hyperlink(&[], uri.as_bytes());
        parser.process(b"x");
        let link = parser.screen().cell(0, 0).unwrap().hyperlink_id();
        assert_eq!(parser.screen().hyperlink_uri(link).unwrap().len(), uri.len());
    }
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 16384).unwrap();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid))
    });
    eprintln!("public_typed_uri_bytes={} available_pool_bytes=16384 largest_allocation={} refused={}", uri.len(), largest, value.is_err());
    drop(pressure);
    assert!(value.is_err(), "OSC 8 target cloned outside the graph quote");
    assert!(largest < 16384, "link allocated before quota admission");
}

#[test]
fn asd_typed_preview_accepts_full_size_combining_unicode_with_bounded_work() {
    use std::sync::{Arc, Mutex};
    let mut f = AsdEncodingFixture::new();
    let wid = f.app.windows[0].id;
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.last_rows = 200; p.last_cols = 500;
    p.term = Arc::new(Mutex::new(vt100::Parser::new(200, 500, 4)));
    let text = "é".repeat(500);
    {
        let mut parser = p.term.lock().unwrap();
        for row in 1..=200 { parser.process(format!("\x1b[{};1H{}", row, text).as_bytes()); }
        assert_eq!(parser.screen().cell(199, 499).unwrap().contents(), "é");
    }
    let at = std::time::Instant::now();
    let value = crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid));
    eprintln!("public_typed_cells=100000 utf8_text_bytes=300000 accepted={} capture_us={}", value.is_ok(), at.elapsed().as_micros());
    assert!(value.is_ok(), "normal full-size Unicode was rejected by the new work policy");
}

#[test]
fn asd_typed_preview_matches_original_unicode_styles_links_and_copy_fields() {
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.title = "PUBLIC_TYPED_TITLE".into();
    p.term.lock().unwrap().process("\x1b[2J\x1b[H\x1b]8;;file:///public/a.md\x07\x1b[38;2;1;2;3;4:3;58;2;4;5;6m界🙂é\x1b]8;;\x07\x1b[0m".as_bytes());
    for mode in [crate::types::Mode::Passthrough, crate::types::Mode::CopyMode] {
        f.app.mode = mode;
        let expected = serde_json::to_value(crate::layout::dump_window_layout(&mut f.app, wid).unwrap()).unwrap();
        let captured = crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid)).unwrap();
        let encoded = captured.encode(|value| crate::preview_budget::layout(&value)).unwrap();
        let actual: serde_json::Value = serde_json::from_str(&encoded).unwrap();
        assert_eq!(actual, expected);
        let runs = actual["rows_v2"][0]["runs"].as_array().unwrap();
        assert!(runs.iter().any(|r| r["link"] == "file:///public/a.md" && r["text"].as_str().unwrap().contains("界🙂é")));
    }
}

#[test]
fn asd_typed_preview_keeps_191x69_legacy_copy_content_byte_identical() {
    use std::sync::{Arc, Mutex};
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    f.app.mode = crate::types::Mode::CopyMode;
    let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    p.last_rows = 69; p.last_cols = 191;
    p.term = Arc::new(Mutex::new(vt100::Parser::new(69, 191, 4)));
    let line = "x".repeat(191);
    { let mut parser = p.term.lock().unwrap();
      for row in 1..=69 { parser.process(format!("\x1b[{};1H{}", row, line).as_bytes()); } }
    let expected = serde_json::to_vec(&crate::layout::dump_window_layout(&mut f.app, wid).unwrap()).unwrap();
    let value = crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid)).unwrap();
    let actual = value.encode(|layout| crate::preview_budget::layout(&layout)).unwrap();
    assert_eq!(actual.as_bytes(), expected);
    let parsed: serde_json::Value = serde_json::from_str(&actual).unwrap();
    assert_eq!(parsed["content"].as_array().unwrap().len(), 69);
    assert_eq!(parsed["content"][68].as_array().unwrap().len(), 191);
    eprintln!("public_typed_copy_cols=191 rows=69 bytes={} original_bytes={} exact=true", actual.len(), expected.len());
}

#[test]
fn asd_typed_preview_quote_survives_until_fields_retire_and_only_output_remains() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let owned = crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid)).unwrap();
    assert!(matches!(owned.value(), crate::layout::LayoutJson::Leaf { .. }));
    let held = pool.used.load(Ordering::Acquire); assert!(held > before);
    let encoded = owned.encode(|value| {
        assert_eq!(pool.used.load(Ordering::Acquire), held);
        let encoded = crate::preview_budget::layout(&value).unwrap();
        let output = encoded.charged_bytes(); drop(value);
        assert_eq!(pool.used.load(Ordering::Acquire), held + output, "typed fields retired before their quote");
        Ok(encoded)
    }).unwrap();
    assert_eq!(pool.used.load(Ordering::Acquire), before + encoded.charged_bytes());
    drop(encoded); assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_typed_preview_nested_owner_cannot_refund_an_escaped_child_graph() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let mut child = None;
    let outer = crate::preview_capture::run(|| {
        child = Some(crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid))?);
        Ok(())
    }).unwrap();
    let held = pool.used.load(Ordering::Acquire); assert!(held > before);
    drop(outer); assert_eq!(pool.used.load(Ordering::Acquire), held);
    drop(child); assert_eq!(pool.used.load(Ordering::Acquire), before);
    let oversized = "p".repeat(65537);
    let failed = crate::preview_capture::run(|| {
        assert!(crate::preview_capture::run(|| { let _ = crate::typed_layout::text(&oversized); Ok(()) }).is_err());
        Ok(())
    });
    assert!(failed.is_err(), "nested refusal was cleared by its caller");
    assert!(!crate::typed_layout::active());
}

#[test]
fn asd_typed_preview_pool_refusal_precedes_capture_and_recovers() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before).unwrap();
    let mut called = false;
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| crate::preview_capture::run(|| { called = true; Ok(()) }));
    assert!(value.is_err()); assert!(!called); assert_eq!(largest, 0);
    drop(pressure);
    drop(crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid)).unwrap());
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_typed_preview_panics_restore_both_scopes_and_all_graph_quota() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
        crate::preview_capture::run(|| -> std::io::Result<()> {
            let _value = crate::layout::dump_window_layout(&mut f.app, wid).unwrap();
            panic!("public typed-layout unwind fixture");
        })
    }));
    assert!(result.is_err()); assert!(!crate::typed_layout::active()); assert!(!crate::preview_capture::failed());
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn asd_typed_preview_cell_depth_and_node_limits_reject_whole_graphs() {
    use crate::types::{Node, LayoutKind};
    for test in 0..3 {
        let mut f = AsdEncodingFixture::new(); let wid = f.app.windows[0].id;
        if test == 0 {
            let p = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
            p.last_rows = 201; p.last_cols = 500;
            p.term = std::sync::Arc::new(std::sync::Mutex::new(vt100::Parser::new(201, 500, 4)));
        } else {
            let empty = || Node::Split { kind: LayoutKind::Horizontal, sizes: vec![], children: vec![] };
            let mut root = std::mem::replace(&mut f.app.windows[0].root, empty());
            if test == 1 {
                for _ in 0..40 { root = Node::Split { kind: LayoutKind::Horizontal, sizes: vec![100], children: vec![root] }; }
            } else {
                let mut children = vec![root]; for _ in 0..512 { children.push(empty()); }
                root = Node::Split { kind: LayoutKind::Horizontal, sizes: vec![1; children.len()], children };
            }
            f.app.windows[0].root = root;
        }
        assert!(crate::preview_capture::run(|| crate::layout::dump_window_layout(&mut f.app, wid)).is_err());
        assert!(!crate::typed_layout::active());
    }
}

#[test]
fn asd_typed_preview_fixed_colour_formatter_fits_its_prepaid_envelope() {
    for i in 0..=255 { assert!(crate::util::color_to_name(vt100::Color::Idx(i)).into_owned().capacity() <= 32); }
    for r in [0, 9, 10, 99, 100, 255] { for g in [0, 9, 10, 99, 100, 255] { for b in [0, 9, 10, 99, 100, 255] {
        assert!(crate::util::color_to_name(vt100::Color::Rgb(r, g, b)).into_owned().capacity() <= 32);
    } } }
}
