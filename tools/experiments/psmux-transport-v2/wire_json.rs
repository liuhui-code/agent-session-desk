// ASD original, MIT. Allocation-free JSON preflight; not endpoint authorization.
use crate::wire_message::{Decoder, Message};
use crate::wire_record::{Error, Kind};
use std::io::Read;

#[path = "wire_json_text.rs"]
mod text;

pub const MAX_DEPTH: u32 = 16;
pub const MAX_FIELDS: usize = 64;
pub const MAX_KEY_BYTES: usize = 64;
pub const MAX_BUDGET: usize = 8 * 1024 * 1024;
pub const MAX_ROWS: u32 = 200;
pub const MAX_RUNS_PER_ROW: u32 = 500;
pub const MAX_RUNS: u32 = 100_000;

#[derive(Default, Debug, Clone, Copy, PartialEq, Eq)]
pub struct Usage {
    pub nodes: u32,
    pub objects: u32,
    pub arrays: u32,
    pub fields: u32,
    pub strings: u32,
    pub decoded_bytes: u32,
    pub budget_bytes: u32,
    pub depth: u32,
    pub rows: u32,
    pub runs: u32,
}

pub fn inspect(kind: Kind, data: &[u8]) -> Result<Usage, Error> {
    let mut p = Cursor {
        data,
        i: 0,
        usage: Usage::default(),
    };
    if data.is_empty() || data.len() > kind.limit() {
        return Err(p.error("message-limit"));
    }
    if std::str::from_utf8(data).is_err() {
        return Err(p.error("invalid-utf8"));
    }
    p.space();
    if p.peek() != b'{' {
        return Err(p.error("invalid-json"));
    }
    p.value(0, Role::Any)?;
    p.space();
    if p.i != data.len() {
        return Err(p.error("invalid-json"));
    }
    Ok(p.usage)
}

#[derive(Clone, Copy)]
enum Role {
    Any,
    Rows,
    Changes,
    Runs,
    Row,
    ChangedRow,
    Run,
}
struct Cursor<'a> {
    data: &'a [u8],
    i: usize,
    usage: Usage,
}
impl Cursor<'_> {
    fn error(&self, reason: &'static str) -> Error {
        Error::new("json", reason, self.data.len(), self.i)
    }
    fn charge(&mut self, n: usize) -> Result<(), Error> {
        if n > MAX_BUDGET - self.usage.budget_bytes as usize {
            return Err(self.error("budget-limit"));
        }
        self.usage.budget_bytes += n as u32;
        Ok(())
    }
    fn peek(&self) -> u8 {
        self.data.get(self.i).copied().unwrap_or(0)
    }
    fn space(&mut self) {
        while self.i < self.data.len() && matches!(self.peek(), b' ' | b'\t' | b'\n' | b'\r') {
            self.i += 1;
        }
    }
    fn value(&mut self, mut depth: u32, role: Role) -> Result<(), Error> {
        self.space();
        if matches!(role, Role::Rows | Role::Changes | Role::Runs) && self.peek() != b'[' {
            return Err(self.error("collection-shape"));
        }
        if matches!(role, Role::Row | Role::ChangedRow | Role::Run) && self.peek() != b'{' {
            return Err(self.error("collection-shape"));
        }
        self.charge(16)?;
        self.usage.nodes += 1;
        match self.peek() {
            b'{' | b'[' => {
                if depth >= MAX_DEPTH {
                    return Err(self.error("depth-limit"));
                }
                depth += 1;
                self.usage.depth = self.usage.depth.max(depth);
                if self.peek() == b'{' {
                    self.object(depth, role)
                } else {
                    self.array(depth, role)
                }
            }
            b'"' => {
                let n = self.quoted()?;
                self.charge(24 + n as usize)?;
                self.usage.strings += 1;
                self.usage.decoded_bytes += n;
                Ok(())
            }
            b't' => self.literal(b"true"),
            b'f' => self.literal(b"false"),
            b'n' => self.literal(b"null"),
            _ => self.number(),
        }
    }
    fn object(&mut self, depth: u32, role: Role) -> Result<(), Error> {
        self.charge(32)?;
        self.usage.objects += 1;
        self.i += 1;
        self.space();
        if self.peek() == b'}' {
            self.i += 1;
            return Ok(());
        }
        let mut keys = [(0usize, 0usize); MAX_FIELDS];
        let mut count = 0;
        loop {
            if count == MAX_FIELDS {
                return Err(self.error("field-limit"));
            }
            let (start, end) = self.key()?;
            for (a, b) in keys[..count].iter().copied() {
                if self.data[a..b] == self.data[start..end] {
                    return Err(self.error("duplicate-key"));
                }
            }
            keys[count] = (start, end);
            count += 1;
            let key = &self.data[start..end];
            if !allowed(role, key) {
                return Err(self.error("unknown-field"));
            }
            let child = collection(key);
            self.charge(16 + end - start)?;
            self.usage.fields += 1;
            self.usage.decoded_bytes += (end - start) as u32;
            self.space();
            if self.peek() != b':' {
                return Err(self.error("invalid-json"));
            }
            self.i += 1;
            self.value(depth, child)?;
            self.space();
            if self.peek() == b'}' {
                self.i += 1;
                return Ok(());
            }
            if self.peek() != b',' {
                return Err(self.error("invalid-json"));
            }
            self.i += 1;
            self.space();
        }
    }
    fn array(&mut self, depth: u32, role: Role) -> Result<(), Error> {
        self.charge(24)?;
        self.usage.arrays += 1;
        self.i += 1;
        self.space();
        if self.peek() == b']' {
            self.i += 1;
            return Ok(());
        }
        let mut count = 0;
        loop {
            let child = match role {
                Role::Rows | Role::Changes => {
                    if count >= MAX_ROWS || self.usage.rows >= MAX_ROWS {
                        return Err(self.error("collection-limit"));
                    }
                    self.usage.rows += 1;
                    if matches!(role, Role::Rows) {
                        Role::Row
                    } else {
                        Role::ChangedRow
                    }
                }
                Role::Runs => {
                    if count >= MAX_RUNS_PER_ROW || self.usage.runs >= MAX_RUNS {
                        return Err(self.error("collection-limit"));
                    }
                    self.usage.runs += 1;
                    Role::Run
                }
                _ => Role::Any,
            };
            self.charge(8)?;
            self.value(depth, child)?;
            count += 1;
            self.space();
            if self.peek() == b']' {
                self.i += 1;
                return Ok(());
            }
            if self.peek() != b',' {
                return Err(self.error("invalid-json"));
            }
            self.i += 1;
            self.space();
        }
    }
}
fn collection(key: &[u8]) -> Role {
    match key {
        b"rows_v2" => Role::Rows,
        b"changes" => Role::Changes,
        b"runs" => Role::Runs,
        _ => Role::Any,
    }
}
fn allowed(role: Role, key: &[u8]) -> bool {
    match role {
        Role::Row => key == b"runs",
        Role::ChangedRow => matches!(key, b"runs" | b"row"),
        Role::Run => matches!(
            key,
            b"text" | b"fg" | b"bg" | b"flags" | b"width" | b"link" | b"ul" | b"ulc"
        ),
        _ => true,
    }
}

#[derive(Default)]
pub struct JsonDecoder {
    wire: Decoder,
    failed: Option<Error>,
}
impl JsonDecoder {
    pub fn next(&mut self, reader: &mut impl Read) -> Result<Option<(Message, Usage)>, Error> {
        if let Some(error) = &self.failed {
            return Err(error.clone());
        }
        let message = match self.wire.next(reader) {
            Ok(Some(m)) => m,
            Ok(None) => return Ok(None),
            Err(e) => return self.fail(e),
        };
        match inspect(message.kind, &message.data) {
            Ok(usage) => Ok(Some((message, usage))),
            Err(e) => self.fail(e),
        }
    }
    fn fail<T>(&mut self, error: Error) -> Result<T, Error> {
        self.wire = Decoder::default(); // Release both incomplete assembly slots.
        self.failed = Some(error.clone());
        Err(error)
    }
}

#[cfg(test)]
#[path = "wire_json_tests.rs"]
mod tests;

#[cfg(test)]
pub(crate) use tests::allocation_probe;
