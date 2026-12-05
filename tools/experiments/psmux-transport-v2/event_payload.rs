// ASD original MIT. Bounded OSC52 custody and canonical event encoding.
use crate::capture_text::CaptureText;
use crate::transport_memory::{global, Lease, SharedText};
use crate::transport_scope::Scope;
use crate::wire_record::Error;
use std::fmt::{self, Write};

const ALPHABET: &[u8] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
pub const MAX_TEXT: usize = 65536;
fn error(reason: &'static str) -> Error {
    Error::new("event", reason, 0, 0)
}
#[derive(Clone)]
pub struct Intent {
    pub id: u64,
    pub origin: Option<([u8; 16], u64)>,
    pub selector: [u8; 8],
    pub selector_len: usize,
    pub text: SharedText,
}
pub fn decode(data: &[u8]) -> Result<Option<SharedText>, Error> {
    if data.len() > 98304 {
        return Ok(None);
    }
    let symbols = data.iter().filter(|b| !b.is_ascii_whitespace()).count();
    if symbols > 87384 || symbols % 4 == 1 {
        return Ok(None);
    }
    let capacity = symbols.div_ceil(4) * 3;
    let memory = global()
        .take(capacity)
        .ok_or_else(|| error("resource-limit"))?;
    let mut bytes = Vec::new();
    bytes
        .try_reserve_exact(capacity)
        .map_err(|_| error("resource-limit"))?;
    let extra = global()
        .take(bytes.capacity().saturating_sub(capacity))
        .ok_or_else(|| error("resource-limit"))?;
    let mut block = [b'='; 4];
    let mut used = 0;
    let mut padded = false;
    for b in data.iter().copied().filter(|b| !b.is_ascii_whitespace()) {
        if padded {
            return Ok(None);
        }
        block[used] = b;
        used += 1;
        if used == 4 {
            if !decode_block(block, &mut bytes) {
                return Ok(None);
            }
            padded = block.contains(&b'=');
            block = [b'='; 4];
            used = 0;
        }
    }
    if used != 0 && (block[..used].contains(&b'=') || !decode_block(block, &mut bytes)) {
        return Ok(None);
    }
    if bytes.len() > MAX_TEXT || bytes.contains(&0) {
        return Ok(None);
    }
    let Ok(text) = String::from_utf8(bytes) else {
        return Ok(None);
    };
    crate::transport_memory::adopt(&global(), text, [Some(memory), Some(extra)])
        .map(Some)
        .ok_or_else(|| error("resource-limit"))
}
fn decode_block(b: [u8; 4], out: &mut Vec<u8>) -> bool {
    let value = |b| ALPHABET.iter().position(|n| *n == b).map(|n| n as u8);
    let (Some(a), Some(c)) = (value(b[0]), value(b[1])) else {
        return false;
    };
    out.push((a << 2) | (c >> 4));
    if b[2] == b'=' {
        return b[3] == b'=' && c & 15 == 0;
    }
    let Some(d) = value(b[2]) else {
        return false;
    };
    out.push((c << 4) | (d >> 2));
    if b[3] == b'=' {
        return d & 3 == 0;
    }
    let Some(e) = value(b[3]) else {
        return false;
    };
    out.push((d << 6) | e);
    true
}
fn prefix(out: &mut impl Write, item: &Intent, seq: u64, scope: Scope) -> fmt::Result {
    if item.id == 0
        || seq == 0
        || item.text.len() > MAX_TEXT
        || item.text.contains('\0')
        || item.selector_len > item.selector.len()
        || !item.selector[..item.selector_len]
            .iter()
            .all(|b| b"cpqs01234567".contains(b))
    {
        return Err(fmt::Error);
    }
    let (source, audience, request) = match item.origin {
        None => ("program_osc52", "pane_subscribers", 0),
        Some((target, request)) if target == scope.binding.bytes() && request != 0 => {
            ("user_yank", "origin_binding", request)
        }
        _ => return Err(fmt::Error),
    };
    write!(out,"{{\"schema\":1,\"type\":\"clipboard\",\"binding\":\"{:032x}\",\"backend_epoch\":\"{:032x}\",\"pane_epoch\":\"{:032x}\",\"event_id\":{},\"delivery_seq\":{},\"source\":\"{}\",\"audience\":\"{}\",\"request_id\":{},\"selector\":\"",u128::from_be_bytes(scope.binding.bytes()),u128::from_be_bytes(scope.backend.bytes()),u128::from_be_bytes(scope.pane.bytes()),item.id,seq,source,audience,request)?;
    // The observer only admits the fixed ASCII selector alphabet.
    out.write_str(
        std::str::from_utf8(&item.selector[..item.selector_len]).map_err(|_| fmt::Error)?,
    )?;
    out.write_str("\",\"text_b64\":\"")
}
struct Count(usize);
impl Write for Count {
    fn write_str(&mut self, s: &str) -> fmt::Result {
        self.0 = self.0.checked_add(s.len()).ok_or(fmt::Error)?;
        Ok(())
    }
}
pub fn encoded_len(item: &Intent, seq: u64, scope: Scope) -> Result<usize, Error> {
    let mut count = Count(0);
    prefix(&mut count, item, seq, scope).map_err(|_| error("message-limit"))?;
    count
        .0
        .checked_add(item.text.len().div_ceil(3) * 4 + 2)
        .filter(|n| *n <= crate::wire_record::MAX_ACTION)
        .ok_or_else(|| error("message-limit"))
}
fn write_event(out: &mut impl Write, item: &Intent, seq: u64, scope: Scope) -> fmt::Result {
    prefix(out, item, seq, scope)?;
    for b in item.text.as_bytes().chunks(3) {
        let a = b[0];
        let c = b.get(1).copied().unwrap_or(0);
        let d = b.get(2).copied().unwrap_or(0);
        let chars = [
            ALPHABET[(a >> 2) as usize],
            ALPHABET[(((a & 3) << 4) | (c >> 4)) as usize],
            if b.len() > 1 {
                ALPHABET[(((c & 15) << 2) | (d >> 6)) as usize]
            } else {
                b'='
            },
            if b.len() > 2 {
                ALPHABET[(d & 63) as usize]
            } else {
                b'='
            },
        ];
        out.write_str(std::str::from_utf8(&chars).unwrap())?;
    }
    out.write_str("\"}")
}
pub fn encode(item: &Intent, seq: u64, scope: Scope) -> Result<SharedText, Error> {
    let size = encoded_len(item, seq, scope)?;
    let mut out = CaptureText::new();
    write_event(&mut out, item, seq, scope).map_err(|_| error("resource-limit"))?;
    if out.len() != size {
        return Err(error("message-limit"));
    }
    out.into_shared().map_err(|_| error("resource-limit"))
}
struct Fixed {
    value: String,
    limit: usize,
}
impl Write for Fixed {
    fn write_str(&mut self, text: &str) -> fmt::Result {
        if self
            .value
            .len()
            .checked_add(text.len())
            .is_none_or(|n| n > self.limit)
        {
            return Err(fmt::Error);
        }
        self.value.push_str(text);
        Ok(())
    }
}
pub fn encode_prepaid(
    item: &Intent,
    seq: u64,
    scope: Scope,
    reservation: Lease,
) -> Result<SharedText, Error> {
    let size = encoded_len(item, seq, scope)?;
    let quote = crate::transport_memory::text_quote(size).ok_or_else(|| error("resource-limit"))?;
    if reservation.bytes() < quote {
        return Err(error("resource-limit"));
    }
    let mut out = Fixed {
        value: String::new(),
        limit: size,
    };
    out.value
        .try_reserve_exact(size)
        .map_err(|_| error("resource-limit"))?;
    if out.value.capacity() != size {
        return Err(error("resource-limit"));
    }
    write_event(&mut out, item, seq, scope).map_err(|_| error("resource-limit"))?;
    if out.value.len() != size {
        return Err(error("message-limit"));
    }
    crate::transport_memory::adopt_prepaid(out.value, reservation)
        .ok_or_else(|| error("resource-limit"))
}
