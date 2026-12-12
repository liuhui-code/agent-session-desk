// ASD original MIT. Exact identity/membership, no process is created here.
#[test]
fn asd_format_topology_keeps_identity_through_rename_and_copy_but_not_respawn() {
    let mut f = AsdEncodingFixture::new();
    let old = crate::format_task_topology::Topology::capture(&f.app, false, false).unwrap();
    assert!(old.valid(&f.app).is_ok());
    f.app.session_name = "public renamed".into();
    f.app.windows[0].name = "public window".into();
    let pane = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    pane.term = std::sync::Arc::new(std::sync::Mutex::new(vt100::Parser::new(24, 80, 10)));
    assert!(old.valid(&f.app).is_ok(), "frozen/copy parser is not native Run identity");
    let pane = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    pane.data_version = std::sync::Arc::new(std::sync::atomic::AtomicU64::new(0));
    assert_eq!(old.valid(&f.app).unwrap_err().reason, "target-changed");
}
#[test]
fn asd_format_topology_maps_reordered_windows_and_rejects_dead_transition() {
    let mut f = AsdEncodingFixture::new();
    let mut other = make_scrollback_app(false).windows.remove(0);
    other.id = 81;
    if let crate::types::Node::Leaf(p) = &mut other.root { p.id = 82; }
    f.app.windows.push(other);
    let old = crate::format_task_topology::Topology::capture(&f.app, false, false).unwrap();
    f.app.windows.reverse();
    assert!(old.valid(&f.app).is_ok());
    assert_eq!(old.resolve(&f.app, 0, Some(0)).unwrap(), (1, Some(0)));
    if let crate::types::Node::Leaf(p) = &mut f.app.windows[1].root { p.dead = !p.dead; }
    assert_eq!(old.valid(&f.app).unwrap_err().reason, "target-changed");
}
#[test]
fn asd_format_topology_does_not_clone_buffers_or_names_that_job_does_not_use() {
    let mut f = AsdEncodingFixture::new();
    f.app.named_buffers.insert("public".into(), "p".repeat(2 * 1024 * 1024));
    f.app.paste_buffers.push("p".repeat(2 * 1024 * 1024));
    let (snapshot, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format_task_topology::Topology::capture(&f.app, false, false).unwrap()
    });
    assert!(snapshot.named.is_empty()); assert_eq!(snapshot.buffers, 0);
    assert!(largest <= 8192, "unneeded state graph copied: {}", largest);
    let (snapshot, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::format_task_topology::Topology::capture(&f.app, false, true).unwrap()
    });
    assert_eq!(snapshot.named, vec!["public"]); assert_eq!(snapshot.buffers, 1);
    assert!(largest <= 8192, "buffer BODY was copied: {}", largest);
}
#[test]
fn asd_native_observation_cannot_latch_a_replaced_or_removed_hint() {
    use std::sync::{Arc, atomic::{AtomicBool, Ordering}};
    let mut f = AsdEncodingFixture::new();
    let original = Arc::new(AtomicBool::new(false));
    let replacement = Arc::new(AtomicBool::new(false));
    let hint = |latch| crate::types::CwdHint { pid: None, requested: "public".into(), stale: None, settled: latch };
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().cwd_hint = Some(hint(original.clone()));
    assert!(crate::format_native::finish(&f.app, 0, Some(0), &Some(original.clone()), false).is_ok());
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().cwd_hint = Some(hint(replacement.clone()));
    assert_eq!(crate::format_native::finish(&f.app, 0, Some(0), &Some(original), true).unwrap_err().reason, "target-changed");
    assert!(!replacement.load(Ordering::Relaxed));
    assert!(crate::format_native::finish(&f.app, 0, Some(0), &None, false).is_err());
    assert!(crate::format_native::finish(&f.app, 0, Some(0), &Some(replacement.clone()), true).is_ok());
    assert!(replacement.load(Ordering::Relaxed));
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().cwd_hint = None;
    assert!(crate::format_native::finish(&f.app, 0, Some(0), &Some(replacement), false).is_err());
    assert!(crate::format_native::finish(&f.app, 0, Some(0), &None, false).is_ok());
}
#[test]
fn asd_native_observation_rejects_cached_pid_change_even_without_epoch_change() {
    let mut f = AsdEncodingFixture::new();
    let before = crate::format_task_topology::Topology::capture(&f.app, false, false).unwrap();
    crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap().child_pid = Some(998877);
    assert_eq!(before.valid(&f.app).unwrap_err().reason, "target-changed");
}
#[test]
fn asd_native_capture_preserves_poisoned_parser_refusal_not_busy_or_empty() {
    let f = AsdEncodingFixture::new();
    let parser = crate::tree::active_pane(&f.app.windows[0].root, &vec![]).unwrap().term.clone();
    assert!(std::thread::spawn(move || { let _held = parser.lock().unwrap(); panic!("public poison fixture"); }).join().is_err());
    let scope = crate::format_budget::Scope::enter().unwrap();
    let result = crate::format_native::capture(&f.app, 0, Some(0), crate::format_native::Kind::Path);
    match result { Err(error) => assert_eq!(error.reason, "resource-limit"), _ => panic!("poisoned parser became a value") }
    assert_eq!(scope.finish(String::new()).unwrap_err().reason, "resource-limit");
}
