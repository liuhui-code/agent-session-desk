// ASD original MIT. Explicit fixture bridge, never a v2 capability/service.
// Disabled unless the isolated backend process sets ASD_TRANSPORT_PROBE=1.
use crate::reply_flow::{Gate, Permit};
use crate::reply_payload::{Allowance, Sender};
use crate::transport_memory::Lease;
use crate::transport_scope::{ScopeCell, Seed};
use crate::types::{AppState, CtrlReq};
use std::io::{self, Write};
use std::net::TcpStream;
use std::sync::{mpsc, Arc, LazyLock};
use std::time::{Duration, Instant};

const COMMAND: &str = "ASD-TRANSPORT-SNAPSHOT-PROBE";
static PENDING: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(4));
pub struct Request {
    pane: u64,
    scope: Option<(Seed, Arc<ScopeCell>)>,
    response: Sender,
    _permit: Permit,
    _memory: Lease,
}
// Probe-only writer: each OS write has a no-progress bound and all writes
// share a total bound. This is not the eventual v2 fair writer/supervisor.
struct ProbeWriter<'a> {
    socket: &'a TcpStream,
    end: Instant,
}
impl Write for ProbeWriter<'_> {
    fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
        let remaining = self
            .end
            .checked_duration_since(Instant::now())
            .ok_or_else(|| io::Error::from(io::ErrorKind::TimedOut))?;
        self.socket
            .set_write_timeout(Some(remaining.min(Duration::from_secs(5))))?;
        self.socket.write(bytes)
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}
fn record_error(out: &mut impl Write, reason: &str) {
    let _ = crate::reply_line::line(out, reason);
}
pub fn serve(
    line: &str,
    socket: &TcpStream,
    tx: &mpsc::Sender<CtrlReq>,
    allowance: Allowance,
) -> bool {
    let mut args = line.split_ascii_whitespace();
    if args.next() != Some(COMMAND)
        || std::env::var_os("ASD_TRANSPORT_PROBE").as_deref() != Some(std::ffi::OsStr::new("1"))
    {
        return false;
    }
    let mut writer = ProbeWriter {
        socket,
        end: Instant::now() + Duration::from_secs(30),
    };
    let out = &mut writer;
    let version = args.next();
    let pane = args.next().and_then(|p| p.parse::<u64>().ok());
    if !matches!(version, Some("1" | "2")) || pane.is_none() || args.next().is_some() {
        record_error(out, "ASD-PROBE-ERROR invalid-request");
        return true;
    }
    let Some(permit) = PENDING.enter() else {
        record_error(out, "ASD-PROBE-ERROR resource-limit");
        return true;
    };
    let Some(memory) = crate::transport_memory::global().take(std::mem::size_of::<Request>())
    else {
        record_error(out, "ASD-PROBE-ERROR resource-limit");
        return true;
    };
    let scope = if version == Some("2") {
        let Some(cell) = ScopeCell::new() else {
            record_error(out, "ASD-PROBE-ERROR resource-limit");
            return true;
        };
        let seed = match Seed::fresh() {
            Ok(seed) => seed,
            Err(_) => {
                record_error(out, "ASD-PROBE-ERROR identity-unavailable");
                return true;
            }
        };
        Some((seed, cell))
    } else {
        None
    };
    let observed = scope.as_ref().map(|(_, cell)| cell.clone());
    let Some((response, receiver)) = crate::reply_payload::channel(allowance, None) else {
        record_error(out, "ASD-PROBE-ERROR resource-limit"); return true;
    };
    if tx
        .send(CtrlReq::TransportCapture(Request {
            pane: pane.unwrap(),
            scope,
            response,
            _permit: permit,
            _memory: memory,
        }))
        .is_err()
    {
        record_error(out, "ASD-PROBE-ERROR producer-ended");
        return true;
    }
    match receiver.recv_timeout(Duration::from_secs(3)) {
        Ok(reply) if reply.starts_with('{') => {
            let header = if let Some(cell) = observed {
                match cell.get() {
                    Some(scope) => out.write_all(&scope.probe_header()),
                    None => {
                        record_error(out, "ASD-PROBE-ERROR identity-unavailable");
                        return true;
                    }
                }
            } else {
                crate::reply_line::line(out, "ASD-TRANSPORT-SNAPSHOT-PROBE 1")
            };
            if header.is_ok() {
                let _ = crate::wire_record::write_message(
                    out,
                    crate::wire_record::Kind::View,
                    1,
                    reply.as_bytes(),
                );
                let _ = out.flush();
            }
        }
        Ok(reply) => record_error(out, &reply),
        Err(_) => record_error(out, "ASD-PROBE-ERROR producer-unavailable"),
    }
    true
}
pub fn handle(app: &mut AppState, request: Request) {
    if request.response.closed() {
        return;
    }
    let result = crate::transport_capture::capture(app, request.pane).and_then(|captured| {
        if request.response.closed() {
            return Err(crate::wire_record::Error::new(
                "identity",
                "request-cancelled",
                0,
                0,
            ));
        }
        if let Some((seed, cell)) = &request.scope {
            let scope = crate::transport_native_scope::establish(
                app,
                &captured.session,
                request.pane,
                *seed,
            )?;
            crate::transport_native_scope::check(
                app,
                &captured.session,
                request.pane,
                seed.binding,
                scope,
            )?;
            let encoded = crate::transport_view::encode(&captured.view(
                scope.binding.bytes(),
                scope.backend.bytes(),
                scope.pane.bytes(),
                1,
                1,
            ))?;
            cell.store(scope)?;
            Ok(encoded)
        } else {
            // Version 1 retains its original public fixture-only identities.
            crate::transport_view::encode(&captured.view([1; 16], [2; 16], [3; 16], 1, 1))
        }
    });
    match result {
        Ok(encoded) => match encoded.into_shared() {
            Ok(shared) => {
                let _ = request.response.send_shared(shared);
            }
            Err(_) => {
                let _ = request
                    .response
                    .send("ASD-PROBE-ERROR resource-limit".into());
            }
        },
        Err(error) => {
            let text = match (error.phase, error.reason) {
                ("view-encode", "message-limit") => format!(
                    "ASD-PROBE-ERROR frame-limit {} {}",
                    error.declared,
                    crate::wire_record::MAX_VIEW
                ),
                ("view-capture", "target-mismatch" | "target-missing") => {
                    "ASD-PROBE-ERROR target-mismatch".into()
                }
                // Error fields are static structural classes, never source
                // text/URI or OS error strings. Keep the real refusal stage.
                _ => format!("ASD-PROBE-ERROR {} {}", error.phase, error.reason),
            };
            let _ = request.response.send(text);
        }
    }
}
