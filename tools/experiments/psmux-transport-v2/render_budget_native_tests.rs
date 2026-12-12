// ASD original MIT. Original internal status evaluator, public synthetic fields.
#[test]
fn asd_internal_status_rejects_large_padding_before_an_unpaid_allocation() {
    let mut f = AsdEncodingFixture::new();
    f.app.status_left = "#{p1048576:#{l:x}}".into();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::server::helpers::expand_status_formats(&f.app, "default")
    });
    eprintln!("public_padding=1048576 largest_status_allocation={}", largest);
    assert!(largest <= 65536, "internal status bypassed the producer's temporary budget");
    assert!(value.status_left.is_empty(), "an invalid status prefix was published");
    assert_eq!(&*value.status_format_json, "[]");
}

#[test]
fn asd_internal_tabs_reject_large_padding_before_an_unpaid_allocation() {
    let mut f = AsdEncodingFixture::new();
    f.app.window_status_current_format = "#{p1048576:#{l:x}}".into();
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::server::helpers::list_windows_json_with_tabs(&f.app).unwrap()
    });
    eprintln!("public_padding=1048576 largest_tab_allocation={}", largest);
    assert!(largest <= 65536, "tab decorator bypassed producer admission");
    let windows: serde_json::Value = serde_json::from_str(&value).unwrap();
    assert_eq!(windows[0]["id"], f.app.windows[0].id);
    assert_eq!(windows[0]["name"], f.app.windows[0].name);
    assert_eq!(windows[0]["tab_text"], "");
}

#[test]
fn asd_internal_status_keeps_literal_geometry_when_decoration_is_rejected() {
    let mut f = AsdEncodingFixture::new();
    f.app.codepoint_widths = vec!["U+2502=2".into()];
    f.app.terminal_overrides = vec!["xterm*:Tc".into()];
    f.app.status_left = "#{p1048576:x}".into();
    let value = crate::server::helpers::expand_status_formats(&f.app, "default");
    assert!(!value.rejected);
    assert_eq!(value.client_render_options.codepoint_widths, Some(f.app.codepoint_widths.clone()));
    assert_eq!(value.client_render_options.terminal_overrides, Some(f.app.terminal_overrides.clone()));
    assert!(value.status_left.is_empty());
}
#[test]
fn asd_internal_status_refuses_invalid_literal_metadata_without_large_copy() {
    let mut f = AsdEncodingFixture::new();
    f.app.codepoint_widths = vec!["x".repeat(65537)];
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::server::helpers::expand_status_formats(&f.app, "default")
    });
    assert!(value.rejected);
    assert!(largest <= 65536);
    assert!(value.client_render_options.codepoint_widths.is_none());
    f.app.codepoint_widths = vec!["U+2502=2".into(); 65];
    assert!(crate::server::helpers::expand_status_formats(&f.app, "default").rejected);
}
#[test]
fn asd_internal_status_retains_producer_quote_through_frame_assembly() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    f.app.status_left = "public 界🙂".into();
    f.app.status_format = vec!["quote\"\\界\n".into()];
    let baseline = crate::transport_memory::global().used.load(Ordering::Acquire);
    let value = crate::server::helpers::expand_status_formats(&f.app, "default");
    assert_eq!(value.status_left, "public 界🙂");
    let json: Vec<String> = serde_json::from_str(&value.status_format_json).unwrap();
    assert_eq!(json, f.app.status_format);
    assert!(!crate::format_budget::active());
    assert!(crate::transport_memory::global().used.load(Ordering::Acquire) > baseline);
    drop(value);
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), baseline);
}
#[test]
fn asd_internal_tabs_refuse_bad_identity_and_retain_valid_unicode_cache() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    f.app.windows[0].name = "public 界🙂\"".into();
    let baseline = crate::transport_memory::global().used.load(Ordering::Acquire);
    let value = crate::server::helpers::list_windows_json_with_tabs(&f.app).unwrap();
    let json: serde_json::Value = serde_json::from_str(&value).unwrap();
    assert_eq!(json[0]["name"], f.app.windows[0].name);
    assert!(crate::transport_memory::global().used.load(Ordering::Acquire) > baseline);
    drop(value);
    assert_eq!(crate::transport_memory::global().used.load(Ordering::Acquire), baseline);
    f.app.windows[0].name = "x".repeat(65537);
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| {
        crate::server::helpers::list_windows_json_with_tabs(&f.app)
    });
    assert!(value.is_err());
    assert!(largest <= 65536);
}
