// ASD original MIT. Borrowed small control schema; no authentication/PTY access.
use crate::transport_capability::Features;
use crate::wire_record::{Error, Kind};
use serde::Deserialize;
use std::fmt::Write;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Request<'a> {
    pub id: u64,
    pub features: Features,
    pub session: &'a str,
    pub pane: u64,
    pub cols: u16,
    pub rows: u16,
}
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Bound<'a> {
    pub request: Request<'a>,
    pub binding: [u8; 16],
    pub backend: [u8; 16],
    pub pane: [u8; 16],
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct RawRequest<'a> {
    schema: u8,
    #[serde(rename = "type")]
    kind: &'a str,
    request_id: u64,
    features: &'a str,
    session_name: &'a str,
    pane_id: u64,
    cols: u16,
    rows: u16,
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct RawBound<'a> {
    schema: u8,
    #[serde(rename = "type")]
    kind: &'a str,
    request_id: u64,
    features: &'a str,
    session_name: &'a str,
    pane_id: u64,
    cols: u16,
    rows: u16,
    binding: &'a str,
    backend_epoch: &'a str,
    pane_epoch: &'a str,
}
fn error(reason: &'static str) -> Error {
    Error::new("bind", reason, 0, 0)
}
fn preflight(data: &[u8]) -> Result<(), Error> {
    crate::wire_json::inspect(Kind::Control, data)?;
    // All string values in this schema are canonical plain UTF-8. Refuse
    // escapes before serde can create scratch for a rejected borrowed value.
    if data.contains(&b'\\') {
        return Err(error("invalid-string"));
    }
    Ok(())
}
fn valid(r: Request<'_>) -> bool {
    r.id != 0
        && r.features.valid()
        && r.cols > 0
        && r.cols <= 500
        && r.rows > 0
        && r.rows <= 200
        && !r.session.is_empty()
        && r.session.len() <= 256
        && !r.session.chars().any(char::is_control)
        && !r.session.contains(['"', '\\'])
}
fn request<'a>(
    schema: u8,
    kind: &str,
    expected: &str,
    id: u64,
    features: &str,
    session: &'a str,
    pane: u64,
    cols: u16,
    rows: u16,
) -> Result<Request<'a>, Error> {
    if schema != 1 || kind != expected {
        return Err(error("schema"));
    }
    let r = Request {
        id,
        features: Features::parse(features.as_bytes()).map_err(|_| error("features"))?,
        session,
        pane,
        cols,
        rows,
    };
    if !valid(r) {
        return Err(error("bounds"));
    }
    Ok(r)
}
pub fn parse_request(data: &[u8], offered: Features) -> Result<Request<'_>, Error> {
    preflight(data)?;
    let raw: RawRequest<'_> = serde_json::from_slice(data).map_err(|_| error("schema"))?;
    let r = request(
        raw.schema,
        raw.kind,
        "bind",
        raw.request_id,
        raw.features,
        raw.session_name,
        raw.pane_id,
        raw.cols,
        raw.rows,
    )?;
    if !offered.supports(r.features) {
        return Err(error("features"));
    }
    Ok(r)
}
pub(crate) fn id(data: &str) -> Result<[u8; 16], Error> {
    if data.len() != 32 {
        return Err(error("identity"));
    }
    let mut out = [0u8; 16];
    for (i, b) in data.bytes().enumerate() {
        let n = match b {
            b'0'..=b'9' => b - b'0',
            b'a'..=b'f' => b - b'a' + 10,
            _ => return Err(error("identity")),
        };
        out[i / 2] = out[i / 2] * 16 + n;
    }
    if out == [0; 16] {
        return Err(error("identity"));
    }
    Ok(out)
}
pub fn parse_bound(data: &[u8]) -> Result<Bound<'_>, Error> {
    preflight(data)?;
    let r: RawBound<'_> = serde_json::from_slice(data).map_err(|_| error("schema"))?;
    Ok(Bound {
        request: request(
            r.schema,
            r.kind,
            "bound",
            r.request_id,
            r.features,
            r.session_name,
            r.pane_id,
            r.cols,
            r.rows,
        )?,
        binding: id(r.binding)?,
        backend: id(r.backend_epoch)?,
        pane: id(r.pane_epoch)?,
    })
}
fn encode(r: Request<'_>, bound: Option<Bound<'_>>) -> Result<Vec<u8>, Error> {
    if !valid(r) {
        return Err(error("invalid-request"));
    }
    if let Some(b) = bound {
        if b.request != r || b.binding == [0; 16] || b.backend == [0; 16] || b.pane == [0; 16] {
            return Err(error("identity"));
        }
    }
    let mut out = String::with_capacity(512 + r.session.len());
    write!(
        &mut out,
        "{{\"schema\":1,\"type\":\"{}\",\"request_id\":{},\"features\":\"",
        if bound.is_some() { "bound" } else { "bind" },
        r.id
    )
    .map_err(|_| error("encode"))?;
    r.features.append(&mut out)?;
    write!(
        &mut out,
        "\",\"session_name\":\"{}\",\"pane_id\":{},\"cols\":{},\"rows\":{}",
        r.session, r.pane, r.cols, r.rows
    )
    .map_err(|_| error("encode"))?;
    if let Some(b) = bound {
        for (name, bytes) in [
            ("binding", b.binding),
            ("backend_epoch", b.backend),
            ("pane_epoch", b.pane),
        ] {
            write!(&mut out, ",\"{name}\":\"").map_err(|_| error("encode"))?;
            const H: &[u8] = b"0123456789abcdef";
            for n in bytes {
                out.push(H[(n >> 4) as usize] as char);
                out.push(H[(n & 15) as usize] as char);
            }
            out.push('"');
        }
    }
    out.push('}');
    if out.len() > crate::wire_record::MAX_CONTROL {
        return Err(error("message-limit"));
    }
    Ok(out.into_bytes())
}
pub fn encode_request(r: Request<'_>) -> Result<Vec<u8>, Error> {
    encode(r, None)
}
pub fn encode_bound(b: Bound<'_>) -> Result<Vec<u8>, Error> {
    encode(b.request, Some(b))
}
