// ASD original MIT. Borrowed schema, paid immutable UTF8; no terminal side effect.
use crate::transport_memory::{global, Lease};
use crate::wire_record::{Error, Kind};
use base64::{engine::general_purpose::STANDARD, Engine};
use serde::Deserialize;
fn error(reason: &'static str) -> Error {
    Error::new("input", reason, 0, 0)
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Raw<'a> {
    schema: u8,
    #[serde(rename = "type")]
    kind: &'a str,
    request_id: u64,
    binding: &'a str,
    input_seq: u64,
    operation: &'a str,
    payload_b64: &'a str,
}
pub struct Input {
    pub request: u64,
    pub seq: u64,
    pub text: String,
    pub encoded: usize,
    _memory: Lease,
}
pub fn parse(data: &[u8], binding: [u8; 16], prior: u64, next: u64) -> Result<Input, Error> {
    crate::wire_json::inspect(Kind::Input, data)?;
    let r: Raw<'_> = serde_json::from_slice(data).map_err(|_| error("schema"))?;
    if r.schema != 1 || r.kind != "input" || r.operation != "text" {
        return Err(error("schema"));
    }
    if r.request_id <= prior
        || r.input_seq != next
        || next == 0
        || crate::transport_bind::id(r.binding)? != binding
    {
        return Err(error("order-or-binding"));
    }
    let b64 = r.payload_b64.as_bytes();
    if b64.is_empty() || b64.len() > 87384 || b64.len() % 4 != 0 {
        return Err(error("payload"));
    }
    let n = b64.len() / 4 * 3;
    let memory = global()
        .take(n + std::mem::size_of::<Input>())
        .ok_or_else(|| error("resource-limit"))?;
    let mut bytes = Vec::new();
    bytes
        .try_reserve_exact(n)
        .map_err(|_| error("resource-limit"))?;
    if bytes.capacity() != n {
        return Err(error("resource-limit"));
    }
    bytes.resize(n, 0);
    let used = STANDARD
        .decode_slice(b64, &mut bytes)
        .map_err(|_| error("payload"))?;
    if used == 0 || used > 65536 {
        return Err(error("payload"));
    }
    bytes.truncate(used);
    let text = String::from_utf8(bytes).map_err(|_| error("payload"))?;
    Ok(Input {
        request: r.request_id,
        seq: r.input_seq,
        text,
        encoded: data.len(),
        _memory: memory,
    })
}

#[cfg(test)]
#[path = "transport_input_tests.rs"]
mod tests;
