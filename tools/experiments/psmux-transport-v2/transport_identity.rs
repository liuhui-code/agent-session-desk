// ASD original MIT. Runtime epochs are opaque identities, not auth secrets.
use crate::wire_record::Error;
use std::fmt;
use std::num::NonZeroU128;
use std::sync::Mutex;

#[derive(Clone, Copy, PartialEq, Eq)]
pub struct Epoch(NonZeroU128);
impl fmt::Debug for Epoch {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("Epoch(redacted)")
    }
}
fn error(reason: &'static str) -> Error {
    Error::new("identity", reason, 0, 0)
}
impl Epoch {
    fn from_bytes(bytes: [u8; 16]) -> Result<Self, Error> {
        NonZeroU128::new(u128::from_be_bytes(bytes))
            .map(Self)
            .ok_or_else(|| error("zero-entropy"))
    }
    pub fn bytes(self) -> [u8; 16] {
        self.0.get().to_be_bytes()
    }
    pub fn fresh() -> Result<Self, Error> {
        let mut bytes = [0u8; 16];
        os_fill(&mut bytes)?;
        Self::from_bytes(bytes)
    }
}
#[cfg(unix)]
fn os_fill(bytes: &mut [u8; 16]) -> Result<(), Error> {
    use std::io::Read;
    std::fs::File::open("/dev/urandom")
        .and_then(|mut f| f.read_exact(bytes))
        .map_err(|_| error("entropy-unavailable"))
}
#[cfg(windows)]
fn os_fill(bytes: &mut [u8; 16]) -> Result<(), Error> {
    use windows_sys::Win32::Security::Cryptography::{
        BCryptGenRandom, BCRYPT_USE_SYSTEM_PREFERRED_RNG,
    };
    // BCrypt owns no new provider handle in this mode. The writable 16-byte
    // array outlives the call; cbBuffer is bytes, not UTF-16 units.
    let status = unsafe {
        BCryptGenRandom(
            std::ptr::null_mut(),
            bytes.as_mut_ptr(),
            16,
            BCRYPT_USE_SYSTEM_PREFERRED_RNG,
        )
    };
    if status >= 0 {
        Ok(())
    } else {
        Err(error("entropy-unavailable"))
    }
}
#[cfg(not(any(unix, windows)))]
fn os_fill(_: &mut [u8; 16]) -> Result<(), Error> {
    Err(error("platform-unavailable"))
}
struct Slot(Mutex<Option<Epoch>>);
impl Slot {
    const fn new() -> Self {
        Self(Mutex::new(None))
    }
    fn get(&self, create: impl FnOnce() -> Result<Epoch, Error>) -> Result<Epoch, Error> {
        let mut value = self.0.lock().map_err(|_| error("provider-unavailable"))?;
        if let Some(id) = *value {
            return Ok(id);
        }
        let id = create()?;
        *value = Some(id);
        Ok(id)
    }
}
static BACKEND: Slot = Slot::new();
pub fn backend_epoch() -> Result<Epoch, Error> {
    BACKEND.get(Epoch::fresh)
}
pub fn current_backend_epoch() -> Result<Option<Epoch>, Error> {
    BACKEND
        .0
        .lock()
        .map(|value| *value)
        .map_err(|_| error("provider-unavailable"))
}

#[cfg(test)]
#[path = "transport_identity_tests.rs"]
mod tests;
