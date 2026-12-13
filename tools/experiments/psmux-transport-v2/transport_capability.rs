// ASD original MIT. Wire contract only; not registered/advertised by runtime.
use crate::wire_record::Error;
pub const QUERY: &str = "ASD-TRANSPORT-CAPABILITIES ; display-message -p ASD-TRANSPORT-UNSUPPORTED";
pub const UNSUPPORTED: &str = "ERROR: unknown command: ASD-TRANSPORT-CAPABILITIES\n";
pub const START: &str = "PERSISTENT ASD-TRANSPORT-2\n";
pub const ACK: &str = "ASD-TRANSPORT 2 2097152 65536\n";
pub const BASE: u16 = 15;
pub const ALL: u16 = 32767;
const NAMES: [&str; 15] = [
    "bounded-control-v1",
    "checkpoint-v1",
    "event-v1",
    "health-v1",
    "input-receipt-v1",
    "line-delta-v1",
    "viewport-v1",
    "copy-state-v1",
    "program-mouse-v1",
    "copy-interaction-v1",
    "copy-pointer-v1",
    "wheel-v1",
    "view-notify-v1",
    "view-resync-v1",
    "program-observation-v1",
];
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Features(pub u16);
fn error(reason: &'static str) -> Error {
    Error::new("capability", reason, 0, 0)
}
impl Features {
    pub fn valid(self) -> bool {
        (self.0 & 8192 == 0 || self.0 & 32 != 0)
            && self.0 & BASE == BASE
            && self.0 & !ALL == 0
            && (self.0 & (64 | 128 | 256 | 512 | 1024) == 0 || self.0 & 16 != 0)
            && (self.0 & 512 == 0 || self.0 & 128 != 0)
            && (self.0 & 1024 == 0 || self.0 & 512 != 0)
            && (self.0 & 2048 == 0 || self.0 & (16 | 128 | 256) == 16 | 128 | 256)
    }
    pub fn supports(self, selected: Self) -> bool {
        self.valid() && selected.valid() && selected.0 & !self.0 == 0
    }
    pub fn parse(data: &[u8]) -> Result<Self, Error> {
        if data.is_empty() {
            return Err(error("missing-base-features"));
        }
        let mut result = 0u16;
        let mut last: Option<usize> = None;
        for name in data.split(|&b| b == b',') {
            let i = NAMES
                .iter()
                .position(|n| n.as_bytes() == name)
                .ok_or_else(|| error("invalid-features"))?;
            if last.is_some_and(|old| i <= old) {
                return Err(error("invalid-features"));
            }
            last = Some(i);
            result |= 1 << i;
        }
        let value = Self(result);
        if !value.valid() {
            return Err(error("missing-base-features"));
        }
        Ok(value)
    }
    pub fn append(self, out: &mut String) -> Result<(), Error> {
        if !self.valid() {
            return Err(error("invalid-features"));
        }
        let mut first = true;
        for (i, name) in NAMES.iter().enumerate() {
            if self.0 & (1 << i) == 0 {
                continue;
            }
            if !first {
                out.push(',');
            }
            first = false;
            out.push_str(name);
        }
        Ok(())
    }
    pub fn line(self) -> Result<String, Error> {
        let mut out = String::with_capacity(256);
        out.push_str("ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 ");
        self.append(&mut out)?;
        out.push('\n');
        Ok(out)
    }
}
pub fn parse(data: &[u8]) -> Result<Option<Features>, Error> {
    if data == UNSUPPORTED.as_bytes() {
        return Ok(None);
    }
    let prefix = b"ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 ";
    if data.len() > 512
        || !data.starts_with(prefix)
        || data.len() <= prefix.len()
        || !data.ends_with(b"\n")
    {
        return Err(error("invalid-reply"));
    }
    Ok(Some(Features::parse(&data[prefix.len()..data.len() - 1])?))
}
