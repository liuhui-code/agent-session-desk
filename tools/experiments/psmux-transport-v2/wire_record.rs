// ASD original implementation, MIT. ADR-0097 envelope; no endpoint advertises it yet.
use std::fmt;
use std::io::{self, Read, Write};

pub const HEADER_BYTES: usize = 24;
pub const MAX_RECORD: usize = 65_536;
pub const MAX_VIEW: usize = 2 * 1024 * 1024;
pub const MAX_CONTROL: usize = 8 * 1024;
pub const MAX_ACTION: usize = 96 * 1024;
pub const FIRST: u16 = 1;
pub const LAST: u16 = 2;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[repr(u8)]
pub enum Kind {
    Control = 1,
    Input = 2,
    Event = 3,
    View = 4,
}
impl Kind {
    pub fn limit(self) -> usize {
        match self {
            Self::Control => MAX_CONTROL,
            Self::Input | Self::Event => MAX_ACTION,
            Self::View => MAX_VIEW,
        }
    }
    fn parse(value: u8) -> Result<Self, Error> {
        match value {
            1 => Ok(Self::Control),
            2 => Ok(Self::Input),
            3 => Ok(Self::Event),
            4 => Ok(Self::View),
            _ => Err(Error::new("header", "unknown-kind", 0, 0)),
        }
    }
}

// Only structured metadata may be formatted. OS messages can contain endpoints.
#[derive(Clone, Debug)]
pub struct Error {
    pub phase: &'static str,
    pub reason: &'static str,
    pub declared: usize,
    pub read: usize,
    pub io_kind: Option<io::ErrorKind>,
}
impl Error {
    pub fn new(phase: &'static str, reason: &'static str, declared: usize, read: usize) -> Self {
        Self {
            phase,
            reason,
            declared,
            read,
            io_kind: None,
        }
    }
}
impl fmt::Display for Error {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(
            f,
            "terminal v2 {}: {} (declared={} read={})",
            self.phase, self.reason, self.declared, self.read
        )
    }
}
impl std::error::Error for Error {}

#[derive(Debug)]
pub struct Record {
    pub kind: Kind,
    pub flags: u16,
    pub id: u64,
    pub offset: u32,
    pub total: u32,
    pub data: Vec<u8>,
}

fn validate(
    kind: Kind,
    flags: u16,
    id: u64,
    offset: u32,
    total: u32,
    bytes: usize,
) -> Result<(), Error> {
    if bytes == 0 || bytes > MAX_RECORD - HEADER_BYTES {
        return Err(Error::new(
            "header",
            "record-limit",
            bytes + HEADER_BYTES,
            0,
        ));
    }
    if id == 0 || total == 0 || total as usize > kind.limit() || flags & !(FIRST | LAST) != 0 {
        return Err(Error::new("header", "invalid-header", total as usize, 0));
    }
    let end = u64::from(offset) + bytes as u64;
    if end > u64::from(total)
        || (flags & FIRST != 0) != (offset == 0)
        || (flags & LAST != 0) != (end == u64::from(total))
    {
        return Err(Error::new("header", "invalid-fragment", total as usize, 0));
    }
    if kind == Kind::Control && flags != FIRST | LAST {
        return Err(Error::new(
            "header",
            "fragmented-control",
            total as usize,
            0,
        ));
    }
    Ok(())
}

fn read_part(
    r: &mut impl Read,
    data: &mut [u8],
    phase: &'static str,
    declared: usize,
    prior: usize,
) -> Result<usize, Error> {
    let mut done = 0;
    while done < data.len() {
        match r.read(&mut data[done..]) {
            Ok(0) => break,
            Ok(n) => done += n,
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            Err(e) => {
                let mut error = Error::new(phase, "read-failed", declared, prior + done);
                error.io_kind = Some(e.kind());
                return Err(error);
            }
        }
    }
    Ok(done)
}

pub fn read_header(r: &mut impl Read) -> Result<Option<Header>, Error> {
    let mut header = [0; HEADER_BYTES];
    let n = read_part(r, &mut header[..4], "header", HEADER_BYTES, 0)?;
    if n == 0 {
        return Ok(None);
    }
    if n != 4 {
        return Err(Error::new("header", "incomplete-header", HEADER_BYTES, n));
    }
    let size = u32::from_be_bytes(header[..4].try_into().unwrap()) as usize;
    if size <= HEADER_BYTES || size > MAX_RECORD {
        return Err(Error::new("header", "record-limit", size, 4));
    }
    let n = read_part(r, &mut header[4..], "header", size, 4)? + 4;
    if n != HEADER_BYTES {
        return Err(Error::new("header", "incomplete-header", size, n));
    }
    if header[4] != 2 {
        return Err(Error::new("header", "version-changed", size, HEADER_BYTES));
    }
    let kind = Kind::parse(header[5])?;
    let flags = u16::from_be_bytes(header[6..8].try_into().unwrap());
    let id = u64::from_be_bytes(header[8..16].try_into().unwrap());
    let offset = u32::from_be_bytes(header[16..20].try_into().unwrap());
    let total = u32::from_be_bytes(header[20..24].try_into().unwrap());
    validate(kind, flags, id, offset, total, size - HEADER_BYTES)?;
    Ok(Some(Header {
        kind,
        flags,
        id,
        offset,
        total,
        bytes: size - HEADER_BYTES,
    }))
}
#[derive(Clone, Copy, Debug)]
pub struct Header {
    pub kind: Kind,
    pub flags: u16,
    pub id: u64,
    pub offset: u32,
    pub total: u32,
    pub bytes: usize,
}
pub fn read_body(r: &mut impl Read, header: Header, data: &mut [u8]) -> Result<(), Error> {
    validate(
        header.kind,
        header.flags,
        header.id,
        header.offset,
        header.total,
        header.bytes,
    )?;
    if data.len() != header.bytes {
        return Err(Error::new("body", "buffer-size", header.bytes, 0));
    }
    let size = HEADER_BYTES + header.bytes;
    let n = read_part(r, data, "body", size, HEADER_BYTES)?;
    if n != data.len() {
        return Err(Error::new(
            "body",
            "incomplete-body",
            size,
            n + HEADER_BYTES,
        ));
    }
    Ok(())
}
pub fn read_record(r: &mut impl Read) -> Result<Option<Record>, Error> {
    let Some(header) = read_header(r)? else {
        return Ok(None);
    };
    let mut data = vec![0; header.bytes];
    read_body(r, header, &mut data)?;
    Ok(Some(Record {
        kind: header.kind,
        flags: header.flags,
        id: header.id,
        offset: header.offset,
        total: header.total,
        data,
    }))
}

fn write_part(w: &mut impl Write, data: &[u8], phase: &'static str) -> Result<(), Error> {
    let mut done = 0;
    while done < data.len() {
        match w.write(&data[done..]) {
            Ok(0) => return Err(Error::new(phase, "no-progress", data.len(), done)),
            Ok(n) => done += n,
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            Err(e) => {
                let mut error = Error::new(phase, "write-failed", data.len(), done);
                error.io_kind = Some(e.kind());
                return Err(error);
            }
        }
    }
    Ok(())
}

pub fn write_record(w: &mut impl Write, record: &Record) -> Result<(), Error> {
    write_payload(
        w,
        record.kind,
        record.flags,
        record.id,
        record.offset,
        record.total,
        &record.data,
    )
}
pub fn write_payload(
    w: &mut impl Write,
    kind: Kind,
    flags: u16,
    id: u64,
    offset: u32,
    total: u32,
    data: &[u8],
) -> Result<(), Error> {
    validate(kind, flags, id, offset, total, data.len())?;
    let mut header = [0; HEADER_BYTES];
    header[..4].copy_from_slice(&((HEADER_BYTES + data.len()) as u32).to_be_bytes());
    header[4] = 2;
    header[5] = kind as u8;
    header[6..8].copy_from_slice(&flags.to_be_bytes());
    header[8..16].copy_from_slice(&id.to_be_bytes());
    header[16..20].copy_from_slice(&offset.to_be_bytes());
    header[20..24].copy_from_slice(&total.to_be_bytes());
    write_part(w, &header, "header-write")?;
    write_part(w, data, "body-write")
}

pub fn write_message(w: &mut impl Write, kind: Kind, id: u64, data: &[u8]) -> Result<(), Error> {
    if id == 0 || data.is_empty() || data.len() > kind.limit() {
        return Err(Error::new("message", "message-limit", data.len(), 0));
    }
    let mut offset = 0;
    while offset < data.len() {
        let end = (offset + MAX_RECORD - HEADER_BYTES).min(data.len());
        let flags = if offset == 0 { FIRST } else { 0 } | if end == data.len() { LAST } else { 0 };
        write_payload(
            w,
            kind,
            flags,
            id,
            offset as u32,
            data.len() as u32,
            &data[offset..end],
        )?;
        offset = end;
    }
    Ok(())
}

#[cfg(test)]
#[path = "wire_record_tests.rs"]
mod tests;
