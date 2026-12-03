// ASD original implementation, MIT. Fixed assembly slots, not a message-id map.
use crate::wire_record::{read_record, Error, Kind, Record, FIRST, HEADER_BYTES, LAST, MAX_RECORD};
use std::io::Read;

#[derive(Debug)]
pub struct Message {
    pub kind: Kind,
    pub id: u64,
    pub data: Vec<u8>,
}

pub struct Fragments<'a> {
    message: &'a Message,
    offset: usize,
}
impl<'a> Fragments<'a> {
    pub fn new(message: &'a Message) -> Result<Self, Error> {
        if message.id == 0 || message.data.is_empty() || message.data.len() > message.kind.limit() {
            return Err(Error::new(
                "message",
                "message-limit",
                message.data.len(),
                0,
            ));
        }
        Ok(Self { message, offset: 0 })
    }
}
impl Iterator for Fragments<'_> {
    type Item = Record;
    fn next(&mut self) -> Option<Record> {
        if self.offset >= self.message.data.len() {
            return None;
        }
        let end = (self.offset + MAX_RECORD - HEADER_BYTES).min(self.message.data.len());
        let flags = if self.offset == 0 { FIRST } else { 0 }
            | if end == self.message.data.len() {
                LAST
            } else {
                0
            };
        let record = Record {
            kind: self.message.kind,
            id: self.message.id,
            flags,
            offset: self.offset as u32,
            total: self.message.data.len() as u32,
            data: self.message.data[self.offset..end].to_vec(),
        };
        self.offset = end;
        Some(record)
    }
}

struct Assembly {
    kind: Kind,
    id: u64,
    total: u32,
    data: Vec<u8>,
}

#[derive(Default)]
pub struct Decoder {
    highest: u64,
    view: Option<Assembly>,
    action: Option<Assembly>,
    failed: Option<Error>,
}
impl Decoder {
    pub fn next(&mut self, reader: &mut impl Read) -> Result<Option<Message>, Error> {
        if let Some(error) = &self.failed {
            return Err(error.clone());
        }
        loop {
            let record = match read_record(reader) {
                Ok(Some(record)) => record,
                Ok(None) if self.view.is_none() && self.action.is_none() => return Ok(None),
                Ok(None) => return self.fail(Error::new("message", "incomplete-message", 0, 0)),
                Err(error) => return self.fail(error),
            };
            match self.accept(record) {
                Ok(Some(message)) => return Ok(Some(message)),
                Ok(None) => continue,
                Err(error) => return self.fail(error),
            }
        }
    }
    fn fail<T>(&mut self, error: Error) -> Result<T, Error> {
        self.view = None;
        self.action = None;
        self.failed = Some(error.clone());
        Err(error)
    }
    fn accept(&mut self, record: Record) -> Result<Option<Message>, Error> {
        let first = record.flags & FIRST != 0;
        let slot = if record.kind == Kind::View {
            &mut self.view
        } else {
            &mut self.action
        };
        if first {
            if record.kind != Kind::Control && slot.is_some() {
                return Err(Error::new("message", "assembly-slot-full", 0, 0));
            }
            if record.id <= self.highest {
                return Err(Error::new("message", "message-id-reused", 0, 0));
            }
            self.highest = record.id;
            if record.flags & LAST != 0 {
                return Ok(Some(Message {
                    kind: record.kind,
                    id: record.id,
                    data: record.data,
                }));
            }
            *slot = Some(Assembly {
                kind: record.kind,
                id: record.id,
                total: record.total,
                data: Vec::with_capacity(record.total as usize),
            });
        }
        let a = slot
            .as_mut()
            .ok_or_else(|| Error::new("message", "fragment-out-of-order", 0, 0))?;
        if a.id != record.id
            || a.kind != record.kind
            || a.total != record.total
            || a.data.len() as u64 != u64::from(record.offset)
        {
            return Err(Error::new(
                "message",
                "fragment-out-of-order",
                record.total as usize,
                0,
            ));
        }
        a.data.extend_from_slice(&record.data);
        if record.flags & LAST == 0 {
            return Ok(None);
        }
        let a = slot.take().unwrap();
        Ok(Some(Message {
            kind: a.kind,
            id: a.id,
            data: a.data,
        }))
    }
}

#[cfg(test)]
#[path = "wire_message_tests.rs"]
mod tests;
