// ASD original MIT. Borrowed controls: schema, binding and request order first.
use crate::transport_bind;
use crate::wire_record::{Error, Kind};
use serde::Deserialize;

pub enum Control {
    Ack { id: u64, epoch: u64, seq: u64 },
    Checkpoint { id: u64 },
    Update { id: u64, epoch: u64, seq: u64 },
    Resync { id: u64, epoch: u64, seq: u64 },
    Ping { id: u64, nonce: u64 },
    Subscribe { id: u64 },
    Received { id: u64, seq: u64 },
    Consumed { id: u64, seq: u64 },
}
#[derive(Deserialize)]
#[serde(deny_unknown_fields)]
struct Raw<'a> {
    schema: u8,
    #[serde(rename = "type")]
    kind: &'a str,
    request_id: u64,
    binding: &'a str,
    #[serde(default, deserialize_with = "present_integer")]
    view_epoch: Option<u64>,
    #[serde(default, deserialize_with = "present_integer")]
    seq: Option<u64>,
    #[serde(default, deserialize_with = "present_integer")]
    nonce: Option<u64>,
    #[serde(default, deserialize_with = "present_integer")]
    delivery_seq: Option<u64>,
    #[serde(default, deserialize_with = "present_bool")]
    program_clipboard: Option<bool>,
}
fn present_bool<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<bool>, D::Error> {
    bool::deserialize(d).map(Some)
}
fn present_integer<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<u64>, D::Error> {
    u64::deserialize(d).map(Some)
}
fn error(reason: &'static str) -> Error {
    Error::new("endpoint", reason, 0, 0)
}
pub fn parse(data: &[u8], binding: [u8; 16], prior: u64) -> Result<Control, Error> {
    crate::wire_json::inspect(Kind::Control, data)?;
    if data.contains(&b'\\') {
        return Err(error("control-schema"));
    }
    let r: Raw<'_> = serde_json::from_slice(data).map_err(|_| error("control-schema"))?;
    if r.schema != 1
        || r.request_id <= prior
        || transport_bind::id(r.binding).map_err(|_| error("control-binding"))? != binding
    {
        return Err(error("control-order"));
    }
    if r.view_epoch.is_none() && r.seq.is_none() && r.nonce.is_none() {
        match (r.kind, r.delivery_seq, r.program_clipboard) {
            ("event_subscribe", None, Some(true)) => {
                return Ok(Control::Subscribe { id: r.request_id })
            }
            ("event_received", Some(seq), None) if seq > 0 => {
                return Ok(Control::Received {
                    id: r.request_id,
                    seq,
                })
            }
            ("event_consumed", Some(seq), None) if seq > 0 => {
                return Ok(Control::Consumed {
                    id: r.request_id,
                    seq,
                })
            }
            _ => {}
        }
    }
    if r.delivery_seq.is_some() || r.program_clipboard.is_some() {
        return Err(error("control-schema"));
    }
    match (r.kind, r.view_epoch, r.seq, r.nonce) {
        ("view_ack", Some(epoch), Some(seq), None) if epoch != 0 && seq != 0 => Ok(Control::Ack {
            id: r.request_id,
            epoch,
            seq,
        }),
        ("view_resync", Some(epoch), Some(seq), None) if epoch > 0 && seq > 0 => {
            Ok(Control::Resync {
                id: r.request_id,
                epoch,
                seq,
            })
        }
        ("view_update", Some(epoch), Some(seq), None) if epoch > 0 && seq > 0 => {
            Ok(Control::Update {
                id: r.request_id,
                epoch,
                seq,
            })
        }
        ("checkpoint", None, None, None) => Ok(Control::Checkpoint { id: r.request_id }),
        ("ping", None, None, Some(nonce)) if nonce != 0 => Ok(Control::Ping {
            id: r.request_id,
            nonce,
        }),
        _ => Err(error("control-schema")),
    }
}

#[cfg(test)]
#[path = "transport_resync_control_tests.rs"]
mod resync_tests;
