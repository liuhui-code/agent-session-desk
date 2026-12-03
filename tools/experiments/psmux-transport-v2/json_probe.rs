// Isolated synthetic stdin/stdout inspector. No sockets, PTY, host or user I/O.
#![allow(dead_code)]
#[path = "wire_json.rs"]
mod wire_json;
#[path = "wire_message.rs"]
mod wire_message;
#[path = "wire_record.rs"]
mod wire_record;
use std::io::{self, Read, Write};
use wire_record::{Error, Kind, MAX_VIEW};

fn report(output: &mut impl Write, result: Result<wire_json::Usage, Error>) -> io::Result<()> {
    match result {
        Ok(u) => writeln!(
            output,
            "OK {} {} {} {} {} {} {} {} {} {}",
            u.nodes,
            u.objects,
            u.arrays,
            u.fields,
            u.strings,
            u.decoded_bytes,
            u.budget_bytes,
            u.depth,
            u.rows,
            u.runs
        ),
        Err(e) => writeln!(
            output,
            "ERR {} {} {} {}",
            e.phase, e.reason, e.declared, e.read
        ),
    }
}
fn run() -> io::Result<bool> {
    let mut input = io::stdin().lock();
    let mut output = io::stdout().lock();
    if std::env::args().nth(1).as_deref() == Some("--records") {
        let mut decoder = wire_json::JsonDecoder::default();
        loop {
            match decoder.next(&mut input) {
                Ok(Some((_, usage))) => report(&mut output, Ok(usage))?,
                Ok(None) => break,
                Err(e) => {
                    report(&mut output, Err(e))?;
                    output.flush()?;
                    return Ok(false);
                }
            }
        }
    } else {
        // This mode represents independent inspect calls, not a live decoder.
        loop {
            let mut kind = [0u8; 1];
            if input.read(&mut kind)? == 0 {
                break;
            }
            let mut length = [0u8; 4];
            input.read_exact(&mut length)?;
            let count = u32::from_be_bytes(length) as usize;
            if count > MAX_VIEW {
                report(
                    &mut output,
                    Err(Error::new("json", "message-limit", count, 0)),
                )?;
                output.flush()?;
                return Ok(false);
            }
            let mut data = vec![0; count];
            input.read_exact(&mut data)?;
            let result = match kind[0] {
                1 => wire_json::inspect(Kind::Control, &data),
                2 => wire_json::inspect(Kind::Input, &data),
                3 => wire_json::inspect(Kind::Event, &data),
                4 => wire_json::inspect(Kind::View, &data),
                _ => Err(Error::new("json", "message-limit", data.len(), 0)),
            };
            report(&mut output, result)?;
        }
    }
    output.flush()?;
    Ok(true)
}
fn main() -> std::process::ExitCode {
    match run() {
        Ok(true) => std::process::ExitCode::SUCCESS,
        _ => std::process::ExitCode::from(2), // No OS error strings or payload.
    }
}
