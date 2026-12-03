// Isolated synthetic contract peer. No AUTH service, PTY, files or clipboard.
#![allow(dead_code)]
#[path = "transport_bind.rs"]
mod transport_bind;
#[path = "transport_capability.rs"]
mod transport_capability;
#[path = "wire_json.rs"]
mod wire_json;
#[path = "wire_message.rs"]
mod wire_message;
#[path = "wire_record.rs"]
mod wire_record;
use std::io::{self, Read, Write};
use wire_record::{write_record, Error, Kind};
fn err() -> Error {
    Error::new("fixture", "rejected", 0, 0)
}
fn run() -> Result<(), Error> {
    let mut input = io::stdin().lock();
    let mut output = io::stdout().lock();
    match std::env::args().nth(1).as_deref() {
        Some("--caps") => loop {
            let mut size = [0u8; 2];
            if input.read(&mut size[..1]).map_err(|_| err())? == 0 {
                break;
            };
            input.read_exact(&mut size[1..]).map_err(|_| err())?;
            let count = u16::from_be_bytes(size) as usize;
            if count > 513 {
                return Err(err());
            };
            let mut data = [0u8; 513];
            input.read_exact(&mut data[..count]).map_err(|_| err())?;
            match transport_capability::parse(&data[..count]) {
                Ok(Some(f)) => writeln!(output, "OK {}", f.0),
                Ok(None) => writeln!(output, "NO"),
                Err(e) => writeln!(output, "ERR {} {}", e.phase, e.reason),
            }
            .map_err(|_| err())?;
        },
        Some(mode @ ("--bind" | "--check-bound")) => {
            let mut decoder = wire_message::Decoder::default();
            let m = decoder.next(&mut input)?.ok_or_else(err)?;
            if m.kind != Kind::Control {
                return Err(err());
            }
            if mode == "--check-bound" {
                let b = transport_bind::parse_bound(&m.data)?;
                let ack = wire_message::Message {
                    kind: Kind::Control,
                    id: 1,
                    data: transport_bind::encode_bound(b)?,
                };
                for part in wire_message::Fragments::new(&ack)? {
                    write_record(&mut output, &part)?;
                }
                return output.flush().map_err(|_| err());
            }
            let r = transport_bind::parse_request(
                &m.data,
                transport_capability::Features(transport_capability::ALL),
            )?;
            let b = transport_bind::Bound {
                request: r,
                binding: [1; 16],
                backend: [2; 16],
                pane: [3; 16],
            };
            let ack = wire_message::Message {
                kind: Kind::Control,
                id: 1,
                data: transport_bind::encode_bound(b)?,
            };
            for part in wire_message::Fragments::new(&ack)? {
                write_record(&mut output, &part)?;
            }
            // One-shot fixture: each process models one bind; no input/event
            // service or unsupported runtime capability is being advertised.
        }
        _ => return Err(err()),
    }
    output.flush().map_err(|_| err())
}
fn main() -> std::process::ExitCode {
    match run() {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(_) => std::process::ExitCode::from(2),
    }
}
#[cfg(test)]
#[path = "transport_handshake_tests.rs"]
mod tests;
