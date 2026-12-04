// ASD original MIT. Native identity metadata; not a protocol/input permission.
use crate::transport_identity::{backend_epoch, Epoch};
use crate::transport_memory::{global, Lease};
use crate::wire_record::Error;
use std::sync::{Arc, OnceLock};

#[derive(Clone, Copy)]
pub struct Seed {
    pub binding: Epoch,
    pub backend: Epoch,
    pub candidate_pane: Epoch,
}
impl Seed {
    // Called by the existing connection worker, never the server/UI loop.
    pub fn fresh() -> Result<Self, Error> {
        Ok(Self {
            binding: Epoch::fresh()?,
            backend: backend_epoch()?,
            candidate_pane: Epoch::fresh()?,
        })
    }
}
#[derive(Clone, Copy, PartialEq, Eq)]
pub struct Scope {
    pub binding: Epoch,
    pub backend: Epoch,
    pub pane: Epoch,
}
const PREFIX: &[u8] = b"ASD-TRANSPORT-SNAPSHOT-PROBE 2 ";
pub const HEADER_BYTES: usize = PREFIX.len() + 32 * 3 + 3;
impl Scope {
    // Test-bridge header only: real v2 uses the typed bound schema. No raw
    // OSC, secret, title, process path or terminal text can enter this header.
    pub fn probe_header(self) -> [u8; HEADER_BYTES] {
        let mut out = [b' '; HEADER_BYTES];
        out[..PREFIX.len()].copy_from_slice(PREFIX);
        let mut at = PREFIX.len();
        const HEX: &[u8] = b"0123456789abcdef";
        for id in [self.binding, self.backend, self.pane] {
            for byte in id.bytes() {
                out[at] = HEX[(byte >> 4) as usize];
                out[at + 1] = HEX[(byte & 15) as usize];
                at += 2;
            }
            at += 1;
        }
        out[HEADER_BYTES - 1] = b'\n';
        out
    }
}
pub struct ScopeCell {
    value: OnceLock<Scope>,
    _memory: Lease,
}
impl ScopeCell {
    pub fn new() -> Option<Arc<Self>> {
        let memory =
            global().take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())?;
        Some(Arc::new(Self {
            value: OnceLock::new(),
            _memory: memory,
        }))
    }
    pub fn store(&self, value: Scope) -> Result<(), Error> {
        self.value
            .set(value)
            .map_err(|_| Error::new("identity", "scope-already-set", 0, 0))
    }
    pub fn get(&self) -> Option<Scope> {
        self.value.get().copied()
    }
}

#[cfg(test)]
#[path = "transport_scope_tests.rs"]
mod tests;
