// Synthetic pipe peer only. No sockets, terminal input, clipboard, or file access.
#![allow(dead_code)]
#[path = "wire_message.rs"]
mod wire_message;
#[path = "wire_record.rs"]
mod wire_record;
use std::io::{self, Write};
use wire_message::{Decoder, Fragments, Message};
use wire_record::{write_record, Error, Kind, Record, FIRST, LAST};

fn run() -> Result<(), Error> {
    let mut output = io::stdout().lock();
    if std::env::args().nth(1).as_deref() == Some("--emit") {
        let view = Message {
            kind: Kind::View,
            id: 1,
            data: "中文e\u{301}".repeat(20_000).into_bytes(),
        };
        let mut fragments = Fragments::new(&view)?;
        write_record(&mut output, &fragments.next().unwrap())?;
        write_record(
            &mut output,
            &Record {
                kind: Kind::Control,
                id: 2,
                flags: FIRST | LAST,
                offset: 0,
                total: 4,
                data: b"ping".to_vec(),
            },
        )?;
        for fragment in fragments {
            write_record(&mut output, &fragment)?;
        }
    } else {
        let mut input = io::stdin().lock();
        let mut decoder = Decoder::default();
        let mut next_id: u64 = 0;
        while let Some(mut message) = decoder.next(&mut input)? {
            next_id = next_id
                .checked_add(1)
                .ok_or_else(|| Error::new("message", "id-overflow", 0, 0))?;
            message.id = next_id; // Reply direction has its own monotonically allocated ids.
            for fragment in Fragments::new(&message)? {
                write_record(&mut output, &fragment)?;
            }
        }
    }
    output
        .flush()
        .map_err(|_| Error::new("flush", "write-failed", 0, 0))
}
fn main() -> std::process::ExitCode {
    match run() {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("{error}"); // Static reason and numeric structure only.
            std::process::ExitCode::from(2)
        }
    }
}
