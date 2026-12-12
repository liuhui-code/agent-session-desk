// ASD original MIT. Finite auxiliary helpers, not agent/pane process lifetime.
use crate::{format_task::State, wire_record::Error};
use std::io::ErrorKind;
use std::time::Duration;
#[cfg(unix)]
#[path = "format_shell_unix.rs"] mod native;
#[cfg(windows)]
#[path = "format_shell_windows.rs"] mod native;
const OUTPUT: usize = 65536;
fn error(reason: &'static str) -> Error { Error::new("control-format", reason, 0, 0) }
pub fn run(command: &str, state: &State) -> Result<String, Error> {
    if command.len() > 65536 || !crate::format_budget::workspace(5 * OUTPUT + 8192) {
        return Err(error("resource-limit"));
    }
    bounded(command, || state.live())
}
pub fn bounded(command: &str, mut check: impl FnMut() -> Result<(), Error>) -> Result<String, Error> {
    if command.len() > 65536 { return Err(error("resource-limit")); }
    check()?;
    let mut child = native::Process::spawn(command).map_err(|_| error("shell-unavailable"))?;
    let mut output = Vec::with_capacity(OUTPUT);
    let mut eof = false;
    let mut buffer = [0u8; 4096];
    loop {
        check()?;
        match child.read(&mut buffer) {
            Ok(0) => eof = true,
            Ok(count) => {
                if output.len() + count > OUTPUT { return Err(error("shell-output-limit")); }
                output.extend_from_slice(&buffer[..count]);
            }
            Err(error) if matches!(error.kind(), ErrorKind::WouldBlock | ErrorKind::Interrupted) => {}
            Err(_) => return Err(error("shell-read")),
        }
        let finished = child.finished().map_err(|_| error("shell-wait"))?;
        if eof && finished {
            let status = child.reap().map_err(|_| error("shell-wait"))?;
            if !status.success() { return Ok(String::new()); }
            let value = String::from_utf8_lossy(&output);
            if value.len() > OUTPUT { return Err(error("shell-output-limit")); }
            return Ok(value.trim().to_string());
        }
        if !eof { std::thread::yield_now(); }
        // Fixed workers only. A silent pipe does not consume Main or spin.
        std::thread::sleep(Duration::from_millis(2));
    }
}
