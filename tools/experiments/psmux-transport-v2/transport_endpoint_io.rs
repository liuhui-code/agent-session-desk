// ASD original MIT. One existing authenticated socket, bounded control buffer.
use crate::transport_memory::{global, Lease};
use crate::wire_record::{self, Error, Kind, HEADER_BYTES, MAX_CONTROL, MAX_RECORD};
use std::io::{self, BufReader, Read, Write};
use std::net::{Shutdown, TcpStream};
use std::time::{Duration, Instant};

pub struct Socket {
    reader: BufReader<TcpStream>,
    record_start: Option<Instant>,
    read_end: Option<Instant>,
    highest: u64,
    next_output: u64,
    failed_output: bool,
    binary: bool,
    data: Option<Box<[u8; MAX_CONTROL]>>,
    _memory: Lease,
}
fn error(reason: &'static str) -> Error {
    Error::new("endpoint", reason, 0, 0)
}
impl Socket {
    pub fn new(reader: BufReader<TcpStream>) -> Result<Self, Error> {
        let Some(memory) = global().take(MAX_CONTROL + 2048 + std::mem::size_of::<Self>()) else {
            let mut writer = BoundedWriter {
                socket: reader.get_ref(),
                end: Instant::now() + Duration::from_secs(3),
            };
            let _ = writer.write_all(b"ASD-VIEW-ERROR resource-limit\n");
            let _ = reader.get_ref().shutdown(Shutdown::Both);
            return Err(error("resource-limit"));
        };
        Ok(Self {
            reader,
            record_start: None,
            read_end: None,
            highest: 0,
            next_output: 1,
            failed_output: false,
            binary: false,
            data: Some(Box::new([0; MAX_CONTROL])),
            _memory: memory,
        })
    }
    pub fn acknowledgement(&mut self) -> Result<(), Error> {
        let mut writer = BoundedWriter {
            socket: self.reader.get_ref(),
            end: Instant::now() + Duration::from_secs(3),
        };
        let data = crate::transport_capability::ACK.as_bytes();
        let mut sent = 0;
        while sent < data.len() {
            match writer.write(&data[sent..]) {
                Ok(n) if n > 0 => sent += n,
                result => {
                    self.failed_output = true;
                    let mut e = Error::new("ack-write", "write-failed", data.len(), sent);
                    e.io_kind = Some(result.err().map_or(io::ErrorKind::WriteZero, |e| e.kind()));
                    return Err(e);
                }
            }
        }
        self.binary = true;
        Ok(())
    }
    pub fn control(&mut self, end: Option<Instant>) -> Result<Option<usize>, Error> {
        self.record_start = None;
        self.read_end = end;
        let Some(header) = wire_record::read_header(self)? else {
            return Ok(None);
        };
        // Refuse kind/sequence before touching its body or allocating by length.
        if header.kind != Kind::Control {
            return Err(Error::new(
                "endpoint",
                "unexpected-kind",
                HEADER_BYTES + header.bytes,
                HEADER_BYTES,
            ));
        }
        if header.id <= self.highest {
            return Err(Error::new(
                "endpoint",
                "message-id-reused",
                HEADER_BYTES + header.bytes,
                HEADER_BYTES,
            ));
        }
        let mut data = self.data.take().ok_or_else(|| error("buffer-state"))?;
        // Move the one paid buffer out temporarily; no per-control allocation.
        let result = wire_record::read_body(self, header, &mut data[..header.bytes]);
        self.data = Some(data);
        result?;
        self.highest = header.id;
        Ok(Some(header.bytes))
    }
    pub fn payload(&self, size: usize) -> &[u8] {
        &self.data.as_ref().unwrap()[..size]
    }
    pub fn send(&mut self, kind: Kind, data: &[u8]) -> Result<(), Error> {
        if self.failed_output
            || self.next_output == u64::MAX
            || data.is_empty()
            || data.len() > kind.limit()
        {
            return Err(error("output-state"));
        }
        let id = self.next_output;
        self.next_output += 1;
        let message_end = Instant::now() + Duration::from_secs(30);
        for (i, part) in data.chunks(MAX_RECORD - HEADER_BYTES).enumerate() {
            let offset = i * (MAX_RECORD - HEADER_BYTES);
            let flags = if offset == 0 { wire_record::FIRST } else { 0 }
                | if offset + part.len() == data.len() {
                    wire_record::LAST
                } else {
                    0
                };
            let mut writer = BoundedWriter {
                socket: self.reader.get_ref(),
                end: message_end.min(Instant::now() + Duration::from_secs(10)),
            };
            if let Err(e) = wire_record::write_payload(
                &mut writer,
                kind,
                flags,
                id,
                offset as u32,
                data.len() as u32,
                part,
            ) {
                self.failed_output = true;
                return Err(e);
            }
        }
        Ok(())
    }
    pub fn failure(&mut self, e: &Error) {
        if self.failed_output {
            return;
        }
        if !self.binary {
            self.failed_output = true;
            let mut writer = BoundedWriter {
                socket: self.reader.get_ref(),
                end: Instant::now() + Duration::from_secs(3),
            };
            let _ = writer.write_all(b"ASD-VIEW-ERROR resource-limit\n");
            return;
        }
        // Only trusted static classes and numbers; no raw IO error or payload.
        let text=format!("{{\"schema\":1,\"type\":\"failed\",\"phase\":\"{}\",\"reason\":\"{}\",\"declared\":{},\"read\":{}}}",e.phase,e.reason,e.declared,e.read);
        let _ = self.send(Kind::Control, text.as_bytes());
    }
}
impl Read for Socket {
    fn read(&mut self, data: &mut [u8]) -> io::Result<usize> {
        let now = Instant::now();
        let end = self
            .read_end
            .into_iter()
            .chain(self.record_start.map(|at| at + Duration::from_secs(10)))
            .min();
        let timeout = if self.record_start.is_some() {
            Some(Duration::from_secs(5))
        } else {
            None
        };
        let timeout = match end {
            Some(end) => Some(
                timeout.unwrap_or(Duration::MAX).min(
                    end.checked_duration_since(now)
                        .filter(|n| !n.is_zero())
                        .ok_or(io::ErrorKind::TimedOut)?,
                ),
            ),
            None => timeout,
        };
        self.reader.get_ref().set_read_timeout(timeout)?;
        let n = self.reader.read(data)?;
        if n > 0 && self.record_start.is_none() {
            self.record_start = Some(Instant::now());
        }
        Ok(n)
    }
}
impl Drop for Socket {
    fn drop(&mut self) {
        let _ = self.reader.get_ref().shutdown(Shutdown::Both);
    }
}
struct BoundedWriter<'a> {
    socket: &'a TcpStream,
    end: Instant,
}
impl Write for BoundedWriter<'_> {
    fn write(&mut self, data: &[u8]) -> io::Result<usize> {
        let left = self
            .end
            .checked_duration_since(Instant::now())
            .filter(|n| !n.is_zero())
            .ok_or(io::ErrorKind::TimedOut)?;
        self.socket
            .set_write_timeout(Some(left.min(Duration::from_secs(5))))?;
        self.socket.write(data)
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}
