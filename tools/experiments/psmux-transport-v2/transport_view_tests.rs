use super::*;
#[test]
fn actual_vt_checkpoint_preserves_width_palette_underline_and_explicit_target() {
    let mut parser = vt100::Parser::new(3, 20, 0);
    parser.process(b"\x1b]4;1;rgb:12/34/56\x07\x1b[31m\x1b[4:3m\x1b[58;2;9;8;7m\x1b]8;;file:///tmp/owned.md\x07");
    parser.process("界e\u{301}🙂".as_bytes());
    parser.process(b"\x1b]8;;\x07\x1b[0m end");
    let cells = Snapshot::capture(parser.screen(), 3, 20, true, false).unwrap();
    let view = View {
        program: None,
        identity: Identity {
            session: "owned",
            pane: 0,
            binding: [1; 16],
            backend: [2; 16],
            pane_epoch: [3; 16],
        },
        epoch: 1,
        seq: 1,
        meta: Metadata {
            cols: 20,
            rows: 3,
            cursor_row: 0,
            cursor_col: 9,
            cursor_shape: 0,
            hide_cursor: false,
            alternate: false,
            mouse: false,
            copy: false,
            offset: 0,
        },
        decoration: Decoration {
            status: "",
            prompt: None,
            selection: None,
            cursor: None,
            highlights: &[],
        },
        cells: &cells,
    };
    let encoded = encode(&view).unwrap();
    let decoded: serde_json::Value = serde_json::from_str(&encoded).unwrap();
    assert_eq!(decoded["schema"], 1);
    assert_eq!(decoded["rows_v2"].as_array().unwrap().len(), 3);
    let run = &decoded["rows_v2"][0]["runs"][0];
    assert_eq!(run["text"], "界e\u{301}🙂");
    assert_eq!(run["width"], 5);
    assert_eq!(run["fg"], "rgb:18,52,86");
    assert_eq!(run["ul"], 3);
    assert_eq!(run["ulc"], "rgb:9,8,7");
    assert_eq!(run["link"], "file:///tmp/owned.md");
    assert!(
        decoded.get("content").is_none()
            && decoded.get("windows").is_none()
            && decoded.get("bindings").is_none()
    );
}

fn fixture(cells: &Snapshot, cols: u16, rows: u16) -> View<'_> {
    View {
        program: None,
        identity: Identity {
            session: "owned",
            pane: 0,
            binding: [1; 16],
            backend: [2; 16],
            pane_epoch: [3; 16],
        },
        epoch: 1,
        seq: 1,
        meta: Metadata {
            cols,
            rows,
            cursor_row: 0,
            cursor_col: 0,
            cursor_shape: 0,
            hide_cursor: false,
            alternate: false,
            mouse: false,
            copy: false,
            offset: 0,
        },
        decoration: Decoration {
            status: "",
            prompt: None,
            selection: None,
            cursor: None,
            highlights: &[],
        },
        cells,
    }
}

#[test]
fn native_unset_cursor_survives_without_inventing_a_host_override() {
    let cells = Snapshot::blank_v2(3, 20).unwrap();
    let mut view = fixture(&cells, 20, 3);
    view.meta.cursor_shape = 255;
    let out = encode(&view).unwrap();
    let json: serde_json::Value = serde_json::from_str(&out).unwrap();
    assert_eq!(json["cursor_shape"], 255);
    for bad in [7, 254] {
        view.meta.cursor_shape = bad;
        assert!(encode(&view).is_err());
    }
}

#[test]
fn actual_dense_vt_over_wire_limit_refuses_before_output_allocation() {
    use std::sync::atomic::Ordering;
    let mut parser = vt100::Parser::new(100, 500, 0);
    for row in 0..100 {
        if row != 0 {
            parser.process(b"\r\n")
        }
        for col in 0..500 {
            parser.process(if col % 2 == 0 {
                b"\x1b[31mx"
            } else {
                b"\x1b[32mx"
            });
        }
    }
    let cells = Snapshot::capture_v2(parser.screen(), 100, 500).unwrap();
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let error = match encode(&fixture(&cells, 500, 100)) {
        Ok(_) => panic!("dense view exceeded wire limit without refusal"),
        Err(e) => e,
    };
    assert_eq!(
        (error.phase, error.reason),
        ("view-encode", "message-limit")
    );
    assert!(error.declared > crate::wire_record::MAX_VIEW);
    assert_eq!(pool.used.load(Ordering::Acquire), before);
    eprintln!("dense synthetic VT: rows=100 cols=500 encoded_bytes={} wire_limit={} output_retained_bytes=0",error.declared,crate::wire_record::MAX_VIEW);
}

#[test]
fn blank_checkpoint_prompt_uses_utf8_byte_boundaries_and_releases_owners() {
    use std::sync::atomic::Ordering;
    let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    {
        let cells = Snapshot::blank_v2(3, 20).unwrap();
        let mut view = fixture(&cells, 20, 3);
        view.meta.copy = true;
        view.decoration.status = "search 界e\u{301}";
        view.decoration.prompt = Some((7, 10));
        view.decoration.selection = Some(Selection {
            start_row: 0,
            start_col: 3,
            end_row: 1,
            end_col: 1,
            mode: "char",
        });
        view.decoration.cursor = Some((1, 1));
        view.decoration.highlights = &[[1, 0, 2, 1]];
        let out = encode(&view).unwrap();
        let value: serde_json::Value = serde_json::from_str(&out).unwrap();
        assert_eq!(value["status_cursor"], 10);
        assert_eq!(value["selection"]["end_col"], 1);
        assert_eq!(value["copy_hl"][0][3], 1);
        assert_eq!(value["rows_v2"][2]["runs"][0]["width"], 20);
        view.decoration.prompt = Some((7, 8));
        assert!(matches!(
            encode(&view),
            Err(Error {
                phase: "view-encode",
                reason: "prompt",
                ..
            })
        ));
    }
    assert_eq!(pool.used.load(Ordering::Acquire), before);
}

#[test]
fn line_baseline_advances_only_after_its_ack_and_uses_complete_fallback() {
    let cells = Snapshot::blank_v2(3, 20).unwrap();
    let mut v = fixture(&cells, 20, 3);
    let mut state = line::State::default();
    let (full, index) = indexed(&v).unwrap();
    assert!(state
        .choose(&v, full, index, 0, false)
        .unwrap()
        .contains("checkpoint"));
    v.seq = 2;
    let (full, index) = indexed(&v).unwrap();
    assert!(state.choose(&v, full, index, 0, true).is_err());
    let (full, index) = indexed(&v).unwrap();
    let out = state.choose(&v, full, index, 1, true).unwrap();
    let json: serde_json::Value = serde_json::from_str(&out).unwrap();
    assert_eq!(json["type"], "delta");
    assert_eq!(json["base_seq"], 1);
    assert_eq!(json["changes"].as_array().unwrap().len(), 0);
    v.epoch = 2;
    v.seq = 3;
    let (full, index) = indexed(&v).unwrap();
    let out = state.choose(&v, full, index, 2, true).unwrap();
    let json: serde_json::Value = serde_json::from_str(&out).unwrap();
    assert_eq!(json["type"], "checkpoint");
    assert_eq!(json["base_seq"], 0);
    state.clear();
}
