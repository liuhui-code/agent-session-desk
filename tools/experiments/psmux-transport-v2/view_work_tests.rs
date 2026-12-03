use super::*;

#[test]
fn row_cache_binds_the_actual_parser_revision_and_geometry() {
    let parser = Arc::new(Mutex::new(vt100::Parser::new(3, 8, 30)));
    let key = Key::new(&parser, 0, 3, 8);
    let mut cache = Rows::default();
    cache.put(key.clone(), "[]");
    assert_eq!(&*cache.get(&key).unwrap(), "[]");
    assert!(cache.get(&Key::new(&parser, 1, 3, 8)).is_none());
    assert!(cache.get(&Key::new(&parser, 0, 4, 8)).is_none());
    let other = Arc::new(Mutex::new(vt100::Parser::new(3, 8, 30)));
    assert!(cache.get(&Key::new(&other, 0, 3, 8)).is_none());
    assert!(cache.get(&Key::new(&parser, u64::MAX, 3, 8)).is_none());
    drop(parser);
    assert!(cache.get(&key).is_none());
}

#[test]
fn cache_storage_is_bounded_and_replaces_the_same_parser() {
    let mut cache = Rows::default();
    let parsers: Vec<_> = (0..9)
        .map(|_| Arc::new(Mutex::new(vt100::Parser::new(3, 8, 0))))
        .collect();
    let text = "x".repeat(MAX_BYTES / MAX_ENTRIES);
    for parser in &parsers {
        cache.put(Key::new(parser, 0, 3, 8), &text);
    }
    assert_eq!(cache.entries.len(), MAX_ENTRIES);
    assert!(cache.bytes <= MAX_BYTES);
    cache.put(Key::new(&parsers[8], 1, 3, 8), "[]");
    assert_eq!(cache.entries.len(), MAX_ENTRIES);
    cache.put(Key::new(&parsers[8], 2, 3, 8), &(text + "x"));
    assert_eq!(
        cache.get(&Key::new(&parsers[8], 1, 3, 8)).unwrap().as_ref(),
        "[]"
    );
}

#[test]
fn compact_filter_preserves_identity_copy_search_and_side_effects() {
    let metadata = r#"{"layout":{},"session_name":"owned","status_message":null}"#;
    let a = signature(metadata, "{\"rows_v2\":[]}").unwrap();
    let b = signature(&metadata.replace("owned", "other"), "{\"rows_v2\":[]}").unwrap();
    let search = signature(&metadata.replace("null", "\"/term\""), "{\"rows_v2\":[]}").unwrap();
    let selected = signature(metadata, "{\"rows_v2\":[],\"sel_end_col\":4}").unwrap();
    let mut one = PushFilter::default();
    assert!(one.accept(Some(&a)));
    assert!(!one.accept(Some(&a)));
    assert!(one.accept(Some(&selected)));
    assert!(one.accept(Some(&search)));
    assert!(one.accept(Some(&b)));
    assert!(PushFilter::default().accept(Some(&a))); // New client gets a full baseline.
    let clipboard = r#"{"session_name":"owned","clipboard_osc52":"QUJD"}"#;
    assert!(signature(clipboard, "{}").is_none());
    assert!(signature("ASD-VIEW-ERROR frame-limit 3000000 2097152", "{}").is_none());
    assert!(one.accept(None));
    assert!(one.accept(None)); // Errors/one-shots never deduplicated as screen data.
}

#[test]
fn final_view_detach_releases_rows_and_does_not_cache_one_shot_queries() {
    let parser = Arc::new(Mutex::new(vt100::Parser::new(3, 8, 30)));
    let key = Key::new(&parser, 0, 3, 8);
    attached();
    remember(key.clone(), "[]");
    assert!(rows(&key).is_some());
    detached();
    assert!(rows(&key).is_none());
    remember(key.clone(), "[]");
    assert!(rows(&key).is_none());
    detached(); // Defensive repeated detach must not underflow.
    assert!(stats().contains("view-clients=0"));
}

#[test]
fn signature_handles_json_escaped_search_prompts() {
    let metadata = r#"{"session_name":"owned","status_message":"Search \"x\" \\path","status_label":7,"status_cursor":8}"#;
    let stamp = signature(metadata, "{}").expect("valid escaped JSON is a valid view stamp");
    let mut filter = PushFilter::default();
    assert!(filter.accept(Some(&stamp)));
    assert!(!filter.accept(Some(&stamp)));
    let changed = signature(&metadata.replace("path", "other"), "{}").unwrap();
    assert!(filter.accept(Some(&changed)));
}
