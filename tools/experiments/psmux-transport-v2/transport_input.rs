// ASD original MIT. Borrowed schema, paid immutable UTF8; no terminal side effect.
use std::sync::Arc;
#[path = "input_capacity.rs"]
pub mod capacity;
use crate::wire_record::{Error, Kind};
use base64::{engine::general_purpose::STANDARD, Engine};
use serde::Deserialize;
#[path = "transport_mouse_schema.rs"]
pub mod mouse;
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
    #[serde(default, deserialize_with = "integer")]
    cols: Option<u64>,
    #[serde(default, deserialize_with = "integer")]
    rows: Option<u64>,
    #[serde(default, deserialize_with = "integer")]
    view_epoch: Option<u64>,
    #[serde(default, deserialize_with = "integer")]
    view_seq: Option<u64>,
    #[serde(borrow, default, deserialize_with = "plain")]
    copy_action: Option<&'a str>,
    #[serde(default, deserialize_with = "signed")]
    copy_dx: Option<i64>,
    #[serde(default, deserialize_with = "signed")]
    copy_dy: Option<i64>,
    #[serde(default, deserialize_with = "signed")]
    copy_x: Option<i64>,
    #[serde(default, deserialize_with = "signed")]
    copy_y: Option<i64>,
    #[serde(default, deserialize_with = "integer")]
    copy_gesture: Option<u64>,
    #[serde(default, deserialize_with = "integer")]
    copy_lines: Option<u64>,
    #[serde(default, deserialize_with = "boolean")]
    copy_up: Option<bool>,
    #[serde(default, deserialize_with = "boolean")]
    copy_forward: Option<bool>,
    #[serde(default, deserialize_with = "mouse::value")]
    mouse: Option<mouse::Raw>,
}
fn plain<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<&'de str>, D::Error> {
    <&str>::deserialize(d).map(Some)
}
fn signed<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<i64>, D::Error> {
    i64::deserialize(d).map(Some)
}
fn boolean<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<bool>, D::Error> {
    bool::deserialize(d).map(Some)
}
fn integer<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<u64>, D::Error> {
    u64::deserialize(d).map(Some)
}
#[derive(Clone, Copy)]
pub struct Viewport {
    pub cols: u16,
    pub rows: u16,
    pub epoch: u64,
    pub seq: u64,
}
pub struct Input {
    pub request: u64,
    pub seq: u64,
    pub text: String,
    pub operation: Operation,
    pub encoded: usize,
    pub viewport: Option<Viewport>,
    pub copy: Option<crate::transport_copy_schema::Copy>,
    pub mouse: Option<mouse::Command>,
    _memory: capacity::Memory,
}
#[derive(Clone, Copy)]
pub enum Operation {
    Text,
    Key,
    Keys,
    Paste,
    Resize,
    Copy,
    Mouse,
    Wheel,
}
// Canonical finite token grammar shared with Go wirev2.ValidInputKey. No CLI
// reparsing, whitespace, extra command, duplicate or reordered modifiers.
fn valid_key(mut name: &str) -> bool {
    if name.is_empty() || name.len() > 64 {
        return false;
    }
    for prefix in ["C-", "M-", "S-"] {
        name = name.strip_prefix(prefix).unwrap_or(name);
    }
    if name.len() == 1 {
        let b = name.as_bytes()[0];
        return b.is_ascii_alphanumeric() || b"@[]\\^_/?-".contains(&b);
    }
    matches!(
        name,
        "Space"
            | "Enter"
            | "BSpace"
            | "Tab"
            | "BTab"
            | "Escape"
            | "Left"
            | "Right"
            | "Up"
            | "Down"
            | "Home"
            | "End"
            | "PPage"
            | "NPage"
            | "DC"
            | "IC"
            | "F1"
            | "F2"
            | "F3"
            | "F4"
            | "F5"
            | "F6"
            | "F7"
            | "F8"
            | "F9"
            | "F10"
            | "F11"
            | "F12"
    )
}
pub fn parse(data: &[u8], binding: [u8; 16], prior: u64, next: u64) -> Result<Input, Error> {
    parse_owned(data, binding, prior, next, None)
}
pub fn parse_prepaid(
    data: &[u8],
    binding: [u8; 16],
    prior: u64,
    next: u64,
    pool: &Arc<capacity::Capacity>,
) -> Result<Input, Error> {
    parse_owned(data, binding, prior, next, Some(pool))
}
fn parse_owned(
    data: &[u8],
    binding: [u8; 16],
    prior: u64,
    next: u64,
    pool: Option<&Arc<capacity::Capacity>>,
) -> Result<Input, Error> {
    crate::wire_json::inspect(Kind::Input, data)?;
    let r: Raw<'_> = serde_json::from_slice(data).map_err(|_| error("schema"))?;
    if r.schema != 1 || r.kind != "input" {
        return Err(error("schema"));
    }
    let operation = match r.operation {
        "text" => Operation::Text,
        "key" => Operation::Key,
        "keys" => Operation::Keys,
        "paste" => Operation::Paste,
        "resize" => Operation::Resize,
        "copy" => Operation::Copy,
        "mouse" => Operation::Mouse,
        "wheel" => Operation::Wheel,
        _ => return Err(error("schema")),
    };
    if r.request_id <= prior
        || r.input_seq != next
        || next == 0
        || crate::transport_bind::id(r.binding)? != binding
    {
        return Err(error("order-or-binding"));
    }
    if let Some(event) = r.mouse {
        if !matches!(operation, Operation::Mouse | Operation::Wheel)
            || !r.payload_b64.is_empty()
            || r.cols.is_some()
            || r.rows.is_some()
            || r.copy_gesture.is_some()
            || r.copy_action.is_some()
            || r.copy_x.is_some()
            || r.copy_y.is_some()
            || r.copy_dx.is_some()
            || r.copy_dy.is_some()
            || r.copy_lines.is_some()
            || r.copy_up.is_some()
            || r.copy_forward.is_some()
        {
            return Err(error("mouse-command"));
        }
        let mouse = mouse::parse(event, r.request_id, r.view_epoch, r.view_seq)?;
        if matches!(operation,Operation::Wheel) && !matches!(mouse.event.action,mouse::Action::WheelUp|mouse::Action::WheelDown){return Err(error("wheel-command"));}
        return Ok(Input {
            request: r.request_id,
            seq: r.input_seq,
            text: String::new(),
            operation,
            encoded: data.len(),
            viewport: None,
            copy: None,
            mouse: Some(mouse),
            _memory: capacity::fund(0, std::mem::size_of::<Input>(), pool)?,
        });
    }
    if matches!(operation, Operation::Mouse | Operation::Wheel) {
        return Err(error("mouse-command"));
    }
    let copy = if matches!(operation, Operation::Copy) {
        let (Some(action), Some(epoch), Some(seq)) = (r.copy_action, r.view_epoch, r.view_seq)
        else {
            return Err(error("copy-command"));
        };
        if r.cols.is_some() || r.rows.is_some() || epoch == 0 || seq == 0 {
            return Err(error("copy-command"));
        }
        let action = crate::transport_copy_schema::parse(
            action,
            r.copy_dx,
            r.copy_dy,
            r.copy_lines,
            r.copy_up,
            r.copy_forward,
            r.copy_x,
            r.copy_y,
        )?;
        let gesture = if action.pointer() {
            let g = r
                .copy_gesture
                .filter(|g| *g > 0)
                .ok_or_else(|| error("copy-gesture"))?;
            let starting = matches!(
                action,
                crate::transport_copy_schema::Action::Pointer(0, ..)
                    | crate::transport_copy_schema::Action::DragBegin(..)
            );
            if starting && g != r.request_id || !starting && g >= r.request_id {
                return Err(error("copy-gesture"));
            }
            g
        } else {
            if r.copy_gesture.is_some() {
                return Err(error("copy-gesture"));
            }
            0
        };
        Some(crate::transport_copy_schema::Copy {
            action,
            epoch,
            seq,
            gesture,
        })
    } else {
        if r.copy_gesture.is_some()
            || r.copy_action.is_some()
            || r.copy_x.is_some()
            || r.copy_y.is_some()
            || r.copy_dx.is_some()
            || r.copy_dy.is_some()
            || r.copy_lines.is_some()
            || r.copy_up.is_some()
            || r.copy_forward.is_some()
        {
            return Err(error("copy-command"));
        }
        None
    };
    if let Some(copy) = copy {
        if !copy.action.payload() {
            if !r.payload_b64.is_empty() {
                return Err(error("copy-command"));
            }
            return Ok(Input {
                request: r.request_id,
                seq: r.input_seq,
                text: String::new(),
                operation,
                encoded: data.len(),
                viewport: None,
                mouse: None,
                copy: Some(copy),
                _memory: capacity::fund(0, std::mem::size_of::<Input>(), pool)?,
            });
        }
    }
    if matches!(operation, Operation::Resize) {
        let (Some(cols), Some(rows), Some(epoch), Some(seq)) =
            (r.cols, r.rows, r.view_epoch, r.view_seq)
        else {
            return Err(error("viewport"));
        };
        if cols == 0
            || cols > 500
            || rows == 0
            || rows > 200
            || epoch == 0
            || seq == 0
            || !r.payload_b64.is_empty()
        {
            return Err(error("viewport"));
        }
        let memory = capacity::fund(0, std::mem::size_of::<Input>(), pool)?;
        return Ok(Input {
            request: r.request_id,
            seq: r.input_seq,
            text: String::new(),
            operation,
            encoded: data.len(),
            viewport: Some(Viewport {
                cols: cols as u16,
                rows: rows as u16,
                epoch,
                seq,
            }),
            mouse: None,
            copy: None,
            _memory: memory,
        });
    }
    if copy.is_none()
        && (r.cols.is_some() || r.rows.is_some() || r.view_epoch.is_some() || r.view_seq.is_some())
    {
        return Err(error("viewport"));
    }
    let b64 = r.payload_b64.as_bytes();
    let limit = if matches!(
        operation,
        Operation::Text | Operation::Paste | Operation::Copy
    ) {
        87384
    } else {
        88
    };
    if b64.is_empty() || b64.len() > limit || b64.len() % 4 != 0 {
        return Err(error("payload"));
    }
    let n = b64.len() / 4 * 3;
    let memory = capacity::fund(
        n,
        std::mem::size_of::<Input>()
            + if matches!(operation, Operation::Keys) {
                std::mem::size_of::<String>()
            } else {
                0
            },
        pool,
    )?;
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
    if matches!(operation, Operation::Key | Operation::Keys) && !valid_key(&text) {
        return Err(error("key"));
    }
    if copy.is_some_and(|v| matches!(v.action, crate::transport_copy_schema::Action::Key))
        && !valid_key(&text)
    {
        return Err(error("copy-key"));
    }
    Ok(Input {
        request: r.request_id,
        seq: r.input_seq,
        text,
        operation,
        encoded: data.len(),
        viewport: None,
        copy,
        mouse: None,
        _memory: memory,
    })
}

#[cfg(test)]
#[path = "transport_input_tests.rs"]
mod tests;
