use super::*;
fn snapshot(hint: bool) -> Snapshot {
    let latch = Arc::new(AtomicBool::new(false));
    Snapshot { kind: Kind::Path, pid: None, observer: None, announced: Some("/public/announced".into()),
        hint: hint.then(|| Hint { requested: "/public/requested".into(), stale: Some("/public/stale".into()), settled: latch.clone() }),
        hint_stamp: hint.then_some(latch) }
}
#[test]
fn requested_path_latches_only_after_main_validates_the_original_hint() {
    let snapshot = snapshot(true);
    for live in [None, Some("/public/stale".into())] {
        let value = snapshot.path(false, || live, &mut |_| None, || "fallback".into());
        assert_eq!(value.text, "/public/requested"); assert!(!value.settle);
    }
    let value = snapshot.path(false, || Some("/public/changed".into()), &mut |_| None, || "fallback".into());
    assert_eq!(value.text, "/public/changed"); assert!(value.settle);
    let latch = value.hint.unwrap().unwrap();
    assert!(!latch.load(Ordering::Relaxed), "worker must not commit a latch");
    latch.store(true, Ordering::Relaxed);
    let value = snapshot.path(false, || Some("/public/stale".into()), &mut |_| None, || "fallback".into());
    assert_eq!(value.text, "/public/stale"); assert!(!value.settle);
}
#[test]
fn translated_bridge_announcement_does_not_read_a_stale_native_directory() {
    let snapshot = snapshot(false);
    let value = snapshot.path(true, || panic!("unnecessary PEB read"), &mut |_| Some("PUBLIC_TRANSLATED".into()), || panic!("unnecessary fallback"));
    assert_eq!(value.text, "PUBLIC_TRANSLATED");
    let value = snapshot.path(true, || Some("PUBLIC_LIVE".into()), &mut |_| None, || panic!("unnecessary fallback"));
    assert_eq!(value.text, "PUBLIC_LIVE");
}
#[test]
fn missing_native_directory_uses_announcement_then_fallback_without_guessing() {
    let mut snapshot = snapshot(false);
    let value = snapshot.path(false, || None, &mut |_| None, || "fallback".into());
    assert_eq!(value.text, "/public/announced");
    snapshot.announced = None;
    assert_eq!(snapshot.path(false, || None, &mut |_| None, || "fallback".into()).text, "fallback");
}
#[derive(Debug)]
struct Ended;
impl portable_pty::ProcessObserver for Ended {
    fn is_alive(&self, _: u32) -> std::io::Result<bool> { Ok(false) }
}
#[test]
fn ended_original_process_is_not_a_successful_shell_or_path_fallback() {
    let mut snapshot = snapshot(false);
    snapshot.pid = Some(77); snapshot.observer = Some(Box::new(Ended));
    assert_eq!(snapshot.original().unwrap_err().reason, "target-changed");
}
