// ASD original MIT. Actual metadata producers, synthetic fields only.
#[test]
fn asd_metadata_tree_refuses_large_title_before_cloning_or_serializing() {
    let mut f = AsdEncodingFixture::new();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "p".repeat(9 * 1024 * 1024);
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| crate::util::list_tree_json(&f.app));
    eprintln!("tree_public_title_bytes=9437184 largest_allocation={} refused={}", largest, result.is_err());
    assert!(largest <= 65536, "tree cloned metadata before its producer budget");
    assert!(result.is_err(), "oversize metadata became a successful tree");
}
#[test]
fn asd_metadata_tree_low_pool_cannot_allocate_a_large_intermediate() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "p".repeat(131072);
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 16384).unwrap();
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| crate::util::list_tree_json(&f.app));
    eprintln!("tree_public_title_bytes=131072 available_pool_bytes=16384 largest_allocation={} refused={}", largest, result.is_err());
    assert!(largest < 16384, "tree allocated a field before admission");
    assert!(result.is_err()); drop(pressure);
}
#[test]
fn asd_metadata_bindings_low_pool_cannot_clone_a_large_action() {
    use std::sync::atomic::Ordering;
    use crate::types::{Action, Bind};
    use crossterm::event::{KeyCode, KeyModifiers};
    let mut f = AsdEncodingFixture::new(); f.app.key_tables.clear();
    f.app.key_tables.insert("public".into(), vec![Bind { key: (KeyCode::Char('x'), KeyModifiers::CONTROL),
        action: Action::CommandChain(vec!["p".repeat(131072)]), repeat: true, note: None }]);
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 16384).unwrap();
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| crate::server::asd_metadata_bindings_probe(&f.app));
    eprintln!("binding_public_action_bytes=131072 available_pool_bytes=16384 largest_allocation={} output_bytes={}", largest, result.len());
    assert!(largest < 16384, "bindings formatted before producer admission");
    assert!(result.is_empty(), "refused bindings produced a partial array"); drop(pressure);
}

#[test]
fn asd_metadata_tree_keeps_original_schema_order_unicode_and_display_index() {
    let mut f = AsdEncodingFixture::new(); f.app.window_base_index = 7;
    f.app.windows[0].name = "public 界\"\n🙂".into();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().title = "wide 界🙂é\t\u{0008}".into();
    let old = crate::util::asd_metadata_tree_reference(&f.app).unwrap();
    let current = crate::util::list_tree_json(&f.app).unwrap();
    assert_eq!(&*current, old);
    let decoded: Vec<crate::util::WinTree> = serde_json::from_str(&current).unwrap();
    assert_eq!(decoded.len(), 1); assert_eq!(decoded[0].idx, f.app.win_display_index(0));
    assert_eq!(decoded[0].panes[0].id, 41);
}
#[test]
fn asd_metadata_bindings_keep_all_native_actions_keys_and_long_quoted_bodies() {
    use crate::types::{Action, Bind, FocusDir};
    use crossterm::event::{KeyCode, KeyModifiers};
    let mut f = AsdEncodingFixture::new(); f.app.key_tables.clear();
    let mut actions = vec![Action::DisplayPanes, Action::NewWindow, Action::SplitHorizontal, Action::SplitVertical,
        Action::KillPane, Action::NextWindow, Action::PrevWindow, Action::CopyMode, Action::Paste, Action::Detach,
        Action::RenameWindow, Action::WindowChooser, Action::SessionChooser, Action::ZoomPane,
        Action::SwitchTable("next 界\"\n".into()), Action::Command("p".repeat(131072)),
        Action::CommandChain(vec!["display-message 'a b'".into(), "literal #() \\".into(), "界\u{0008}\u{000c}".into()])];
    for dir in [FocusDir::Up, FocusDir::Down, FocusDir::Left, FocusDir::Right] { actions.push(Action::MoveFocus(dir)); }
    let mut binds = Vec::new();
    for (i, action) in actions.into_iter().enumerate() {
        binds.push(Bind { key: (if i % 2 == 0 { KeyCode::BackTab } else { KeyCode::F(12) },
            KeyModifiers::CONTROL | KeyModifiers::ALT | KeyModifiers::SHIFT), action, repeat: i % 2 == 0, note: Some("not serialized".into()) });
    }
    f.app.key_tables.insert("public 界\"\t".into(), binds);
    let old = crate::server::asd_metadata_bindings_reference(&f.app);
    let current = crate::server::asd_metadata_bindings_probe(&f.app);
    // Both represent exactly the original data. JSON may use the standard \b/\f
    // short escapes where the old native helper used \u0008/\u000c.
    let a: serde_json::Value = serde_json::from_str(&old).unwrap();
    let b: serde_json::Value = serde_json::from_str(&current).unwrap();
    assert_eq!(a, b); assert_eq!(b.as_array().unwrap().len(), 21);
}
#[test]
fn asd_metadata_reply_capacity_outlives_producer_and_all_shared_owners() {
    use std::sync::atomic::Ordering;
    let f = AsdEncodingFixture::new(); let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let value = crate::util::list_tree_json(&f.app).unwrap();
    assert!(pool.used.load(Ordering::Acquire) > before, "cache result lost its capacity owner");
    let value = value.into_shared().unwrap(); let other = value.clone();
    drop(value); assert!(pool.used.load(Ordering::Acquire) > before);
    assert!(serde_json::from_str::<serde_json::Value>(&other).is_ok());
    drop(other); assert_eq!(pool.used.load(Ordering::Acquire), before);
}
#[test]
fn asd_metadata_late_binding_refusal_retires_partial_array_and_all_scratch() {
    use std::sync::atomic::Ordering;
    use crate::types::{Action, Bind};
    use crossterm::event::{KeyCode, KeyModifiers};
    let mut f = AsdEncodingFixture::new(); f.app.key_tables.clear();
    let mk = |text: String| Bind { key: (KeyCode::Char('x'), KeyModifiers::NONE), action: Action::Command(text), repeat: false, note: None };
    f.app.key_tables.insert("public".into(), vec![mk("first complete".into()), mk("p".repeat(131072))]);
    let pool = crate::transport_memory::global(); let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 98304).unwrap();
    let used = pool.used.load(Ordering::Acquire);
    let result = crate::metadata_producer::bindings(&f.app);
    assert!(result.failed()); assert!(result.is_empty());
    assert_eq!(pool.used.load(Ordering::Acquire), used, "partial result or native scratch leaked");
    drop(pressure);
    let good = crate::metadata_producer::bindings(&f.app); assert!(!good.failed());
    assert_eq!(serde_json::from_str::<serde_json::Value>(&good).unwrap().as_array().unwrap().len(), 2);
}
#[test]
fn asd_metadata_empty_chain_still_has_a_finite_element_budget() {
    use crate::types::{Action, Bind};
    use crossterm::event::{KeyCode, KeyModifiers};
    let mut f = AsdEncodingFixture::new(); f.app.key_tables.clear();
    f.app.key_tables.insert("public".into(), vec![Bind { key: (KeyCode::Tab, KeyModifiers::NONE),
        action: Action::CommandChain(vec![String::new(); 4097]), repeat: false, note: None }]);
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| crate::metadata_producer::bindings(&f.app));
    assert!(result.failed()); assert!(result.is_empty()); assert!(largest < 65536);
}
#[test]
fn asd_metadata_deep_topology_refuses_before_recursive_serde_or_identity_change() {
    use crate::types::{Node, LayoutKind};
    let mut f = AsdEncodingFixture::new();
    let empty = || Node::Split { kind: LayoutKind::Horizontal, sizes: vec![], children: vec![] };
    let mut node = std::mem::replace(&mut f.app.windows[0].root, empty());
    for _ in 0..33 { node = Node::Split { kind: LayoutKind::Horizontal, sizes: vec![1], children: vec![node] }; }
    f.app.windows[0].root = node;
    let original = f.app.windows[0].id;
    let (result, largest) = crate::wire_json::allocation_probe::measure(|| crate::util::list_tree_json(&f.app));
    assert!(result.is_err()); assert!(largest < 65536);
    assert_eq!(f.app.windows[0].id, original); assert!(matches!(f.app.mode, crate::types::Mode::Passthrough));
}
#[test]
fn asd_metadata_literal_style_owns_capacity_and_refuses_before_low_pool_copy() {
    use std::sync::atomic::Ordering;
    let input = "p".repeat(131072); let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - before - 16384).unwrap();
    let (bad, largest) = crate::wire_json::allocation_probe::measure(|| crate::metadata_producer::literal(&input));
    assert!(bad.failed()); assert!(bad.is_empty()); assert!(largest < 16384); drop(pressure);
    let good = crate::metadata_producer::literal(&input); assert_eq!(&*good, input);
    assert!(pool.used.load(Ordering::Acquire) > before); drop(good);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}
#[test]
fn asd_metadata_floating_titles_follow_original_override_and_pane_identity() {
    let mut f = AsdEncodingFixture::new();
    for (n, title) in ["", "override 界\n"].iter().enumerate() {
        let mut pane = proxy_pane(42 + n, 8, 40); pane.title = "fallback 🙂".into();
        f.app.windows[0].floating.push(crate::types::FloatingPane { pane, x: 0, y: 0, w: 10, h: 5,
            border: "single".into(), id: 142 + n, title: (*title).into(), position: None });
    }
    let old = crate::util::asd_metadata_tree_reference(&f.app).unwrap();
    let current = crate::util::list_tree_json(&f.app).unwrap(); assert_eq!(&*current, old);
    let decoded: Vec<crate::util::WinTree> = serde_json::from_str(&current).unwrap();
    assert_eq!(decoded[0].panes.len(), 3); assert_eq!(decoded[0].panes[1].id, 42);
    assert_eq!(decoded[0].panes[1].title, "fallback 🙂"); assert_eq!(decoded[0].panes[2].title, "override 界\n");
}
#[test]
fn asd_metadata_wait_timeout_and_end_cannot_be_empty_success() {
    use crate::metadata_producer::{TreeReply, receive_with_timeout};
    for ended in [false, true] {
        let (tx, rx) = std::sync::mpsc::channel::<TreeReply>();
        let tx = if ended { drop(tx); None } else { Some(tx) };
        let value = receive_with_timeout(&rx, std::time::Duration::ZERO);
        assert_eq!(value.to_string(), if ended { "ERROR: terminal metadata producer ended" }
            else { "ERROR: terminal metadata wait expired" }); drop(tx);
    }
}
#[test]
fn asd_metadata_native_popup_preserves_title_and_moves_only_unique_storage() {
    for title in ["list-tree", "choose-tree"] {
        let mut f = AsdEncodingFixture::new();
        let crate::metadata_producer::TreeReply::Value(value) = crate::metadata_producer::reply(&f.app) else { panic!("public tree missing") };
        let other = value.clone();
        assert!(!crate::legacy_layout::native_named(&mut f.app, title, value));
        assert!(matches!(f.app.mode, crate::types::Mode::Passthrough));
        assert!(crate::legacy_layout::native_named(&mut f.app, title, other));
        let crate::types::Mode::PopupMode { command, output, .. } = &f.app.mode else { panic!("native semantic popup missing") };
        assert_eq!(command, title); assert!(serde_json::from_str::<serde_json::Value>(output).is_ok());
    }
}
#[test]
fn asd_metadata_capture_bucket_keeps_new_tree_after_input_and_stable_peers() {
    use crate::types::{CtrlReq, TempTarget};
    let (tx1, _rx1) = std::sync::mpsc::channel(); let (tx2, _rx2) = std::sync::mpsc::channel();
    let mut requests = vec![CtrlReq::Targeted(TempTarget::default(), Box::new(CtrlReq::ListTree(tx1))),
        CtrlReq::SendText("public input".into()), CtrlReq::ListTree(tx2)];
    requests.sort_by_key(crate::main_batch::priority);
    assert!(matches!(&requests[0], CtrlReq::SendText(_)));
    assert!(matches!(&requests[1], CtrlReq::Targeted(..)));
    assert!(matches!(&requests[2], CtrlReq::ListTree(_)));
}
#[test]
fn asd_metadata_native_prefix_json_roundtrips_every_special_character() {
    use crossterm::event::{KeyCode, KeyModifiers};
    for code in [KeyCode::Char('"'), KeyCode::Char('\\'), KeyCode::Char('\n'), KeyCode::Char('界'),
        KeyCode::BackTab, KeyCode::Enter, KeyCode::F(255)] {
        for mods in [KeyModifiers::NONE, KeyModifiers::CONTROL | KeyModifiers::ALT | KeyModifiers::SHIFT] {
            let key = (code, mods); let expected = crate::config::format_key_binding(&key);
            let encoded = crate::metadata_producer::key(Some(&key)); assert!(!encoded.failed());
            assert_eq!(serde_json::from_str::<String>(&encoded).unwrap(), expected);
        }
    }
    let empty = crate::metadata_producer::key(None); assert_eq!(&*empty, "\"\"");
}
#[test]
fn asd_metadata_failed_cache_cannot_claim_nc_after_flags_were_cleared() {
    let good = crate::metadata_producer::literal("valid");
    let refused = crate::metadata_producer::refused();
    let ready = crate::server::NcInputs { allow_nc: true, state_dirty: false, meta_dirty: false,
        bell_forward: false, has_squelch: false, have_cached_frame: true,
        version_matches: true, seen_full_frame: true };
    assert!(crate::metadata_producer::unchanged(ready, asd_metadata_cache([&good; 6])));
    for n in 0..6 {
        let mut fields = [&good; 6]; fields[n] = &refused;
        assert!(!crate::metadata_producer::unchanged(ready, asd_metadata_cache(fields)),
            "failed metadata was hidden by NC; the caller must rebuild/reply, not preserve stale success");
    }
}

fn asd_metadata_cache(fields: [&crate::capture_text::CaptureText; 6]) -> crate::metadata_producer::Cache<'_> {
    crate::metadata_producer::Cache { windows: fields[0], tree: fields[1], bindings: fields[2],
        style: fields[3], prefix: fields[4], prefix2: fields[5] }
}
#[test]
fn asd_metadata_cache_requires_json_fields_but_accepts_empty_literal_style() {
    let good = crate::metadata_producer::literal("valid"); let empty = crate::capture_text::CaptureText::new();
    let mut fields = [&good; 6]; fields[3] = &empty;
    assert!(!asd_metadata_cache(fields).invalid());
    for n in [0, 1, 2, 4, 5] {
        let mut fields = [&good; 6]; fields[n] = &empty;
        assert!(asd_metadata_cache(fields).invalid(), "uninitialized JSON cache was accepted");
    }
}
