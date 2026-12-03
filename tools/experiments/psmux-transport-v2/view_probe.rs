// Independent synthetic schema fixture producer, ASD original MIT.
// No PTY, socket, clipboard, user input, files or runtime capability changes.
#![allow(dead_code)]
#[path = "wire_message.rs"]
mod wire_message;
#[path = "wire_record.rs"]
mod wire_record;
use std::io::{self, Write};
use wire_message::{Fragments, Message};
use wire_record::{write_record, Error, Kind};

fn fixture(mode: &str) -> Result<Vec<u8>, Error> {
    let (rows, cols, delta, binding) = match mode {
        "--dense" => (200, 500, false, "01000000000000000000000000000000"),
        "--unicode" => (1, 10, false, "01000000000000000000000000000000"),
        "--delta" => (2, 10, true, "01000000000000000000000000000000"),
        "--bad-binding" => (1, 10, false, "00000000000000000000000000000000"),
        _ => return Err(Error::new("fixture", "unknown-mode", 0, 0)),
    };
    let kind = if delta { "delta" } else { "checkpoint" };
    let mut text = format!(
        "{{\"schema\":1,\"type\":\"{kind}\",\"binding\":\"{binding}\",\
        \"backend_epoch\":\"02000000000000000000000000000000\",\
        \"pane_epoch\":\"03000000000000000000000000000000\",\
        \"session_name\":\"owned\",\"pane_id\":0,\"view_epoch\":1,\
        \"seq\":{},\"base_seq\":{},\"cols\":{cols},\"rows\":{rows},\
        \"cursor_row\":0,\"cursor_col\":0,\"hide_cursor\":false,\"cursor_shape\":0,\
        \"alternate_screen\":false,\"wants_mouse\":false,\"copy_mode\":false,\
        \"scroll_offset\":0,\"{}\":[",
        if delta { 2 } else { 1 },
        if delta { 1 } else { 0 },
        if delta { "changes" } else { "rows_v2" }
    );
    let dense_run = r#"{"text":"x","fg":"default","bg":"default","flags":0,"width":1}"#;
    let unicode_run = r#"{"text":"界\uD83D\uDE42e\u0301","fg":"idx:255","bg":"rgb:1,2,3","flags":255,"width":5,"link":"file:///C:/owned/a.md","ul":3,"ulc":"rgb:4,5,6"}"#;
    let count = if mode == "--dense" { rows } else { 1 };
    for row in 0..count {
        if row != 0 {
            text.push(',');
        }
        if delta {
            text.push_str(r#"{"row":1,"runs":["#);
        } else {
            text.push_str(r#"{"runs":["#);
        }
        let runs = if mode == "--dense" { 160 } else { 1 };
        for run in 0..runs {
            if run != 0 {
                text.push(',');
            }
            text.push_str(if mode == "--dense" {
                dense_run
            } else {
                unicode_run
            });
        }
        text.push_str("]}");
    }
    text.push_str("]}");
    Ok(text.into_bytes()) // Fixed synthetic geometry, not a product encoder.
}
fn run() -> Result<(), Error> {
    let mode = std::env::args().nth(1).unwrap_or_default();
    let message = Message {
        kind: Kind::View,
        id: 1,
        data: fixture(&mode)?,
    };
    let mut output = io::stdout().lock();
    let mut fragments = Fragments::new(&message)?;
    write_record(&mut output, &fragments.next().unwrap())?;
    let control = Message {
        kind: Kind::Control,
        id: 2,
        data: br#"{"type":"pong"}"#.to_vec(),
    };
    for fragment in Fragments::new(&control)? {
        write_record(&mut output, &fragment)?;
    }
    for fragment in fragments {
        write_record(&mut output, &fragment)?;
    }
    output
        .flush()
        .map_err(|_| Error::new("flush", "write-failed", 0, 0))
}
fn main() -> std::process::ExitCode {
    match run() {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(e) => {
            eprintln!("{e}");
            std::process::ExitCode::from(2)
        }
    }
}
#[test]
fn independent_fixture_bounds() {
    let dense = fixture("--dense").unwrap();
    assert_eq!(dense.len(), 2_018_629);
    assert!(dense.len() < wire_record::MAX_VIEW);
    assert!(fixture("--unicode").unwrap().len() < 1024);
    assert!(fixture("--delta").unwrap().len() < 1024);
    assert!(fixture("--invalid").is_err());
}
