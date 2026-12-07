// ASD original MIT. One existing authenticated socket, bounded control buffer.
use crate::transport_memory::{global, Lease};
use crate::wire_record::{self, Error, Kind, HEADER_BYTES, MAX_RECORD};
use std::io::{self, BufReader, Read, Write};
use std::net::{Shutdown, TcpStream};
use std::time::{Duration, Instant};

pub struct Socket {
    reader: BufReader<TcpStream>,
    record_start: Option<Instant>,
    read_end: Option<Instant>,
    ingress: Option<crate::transport_ingress::Ingress>,
    next_output: u64,
    failed_output: bool,
    binary: bool,
    _memory: Lease,
}
fn error(reason: &'static str) -> Error {
    Error::new("endpoint", reason, 0, 0)
}
impl Socket {
    pub fn new(reader: BufReader<TcpStream>) -> Result<Self, Error> {
        // Original reader stack is prepaid at accept, through native join.
        let Some(memory) = global().take(reader.capacity() + std::mem::size_of::<Self>()) else {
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
            ingress: Some(crate::transport_ingress::Ingress::new()?),
            next_output: 1,
            failed_output: false,
            binary: false,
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
        match self.message(end, false)? {
            Some(crate::transport_ingress::Incoming::Control(n)) => Ok(Some(n)),
            None => Ok(None),
            _ => Err(error("unexpected-kind")),
        }
    }
    pub fn message(
        &mut self,
        end: Option<Instant>,
        inputs: bool,
    ) -> Result<Option<crate::transport_ingress::Incoming>, Error> {
        // Ingress resets only before a NEW header. InputStart hands the SAME
        // record back to this reader; preserve its first-byte physical clock.
        let mut ingress = self.ingress.take().ok_or_else(|| error("buffer-state"))?;
        self.read_end = match (end, ingress.end()) {
            (Some(a), Some(b)) => Some(a.min(b)),
            (a, b) => a.or(b),
        };
        let result = ingress.next(self, inputs);
        self.ingress = Some(ingress);
        result
    }
    pub fn input_until(&self) -> Option<Instant> {
        self.ingress.as_ref().and_then(|i| i.end())
    }
    pub fn input_payload(&self) -> &[u8] {
        self.ingress.as_ref().unwrap().input()
    }
    pub fn output(&mut self) -> Result<Output, Error> {
        let memory = global()
            .take(std::mem::size_of::<Output>() + 512)
            .ok_or_else(|| error("resource-limit"))?;
        let socket = self
            .reader
            .get_ref()
            .try_clone()
            .map_err(|_| error("writer-start"))?;
        self.failed_output = true; // all later output belongs to the one writer
        Ok(Output {
            socket,
            next: self.next_output,
            failed: false,
            _memory: memory,
        })
    }
    pub fn payload(&self, size: usize) -> &[u8] {
        self.ingress.as_ref().unwrap().payload(size)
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
impl crate::transport_ingress::Reader for Socket {
    fn begin_record(&mut self) {
        self.record_start = None;
    }
    fn record_started(&self) -> Option<Instant> {
        self.record_start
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

// One socket handle, not a second connection or input path. Only the fixed
// writer uses it. Queue/state locks are never held across these writes.
pub struct Output {
    socket: TcpStream,
    next: u64,
    failed: bool,
    _memory: Lease,
}
impl Output {
    pub fn id(&mut self) -> Result<u64, Error> {
        if self.failed || self.next == u64::MAX {
            return Err(error("output-state"));
        }
        let id = self.next;
        self.next += 1;
        Ok(id)
    }
    pub fn part(
        &mut self,
        kind: Kind,
        id: u64,
        offset: usize,
        total: usize,
        data: &[u8],
        end: Instant,
    ) -> Result<(), Error> {
        if self.failed {
            return Err(error("output-state"));
        }
        let flags = if offset == 0 { wire_record::FIRST } else { 0 }
            | if offset + data.len() == total {
                wire_record::LAST
            } else {
                0
            };
        let mut writer = BoundedWriter {
            socket: &self.socket,
            end: end.min(Instant::now() + Duration::from_secs(10)),
        };
        let _observation = crate::transport_io_observation::Write::begin();
        let result = wire_record::write_payload(
            &mut writer,
            kind,
            flags,
            id,
            offset as u32,
            total as u32,
            data,
        );
        if result.is_err() {
            self.failed = true;
        }
        result
    }
    pub fn control(&mut self, data: &[u8]) -> Result<(), Error> {
        self.control_until(data, None)
    }
    pub fn control_until(&mut self, data: &[u8], view_until: Option<Instant>) -> Result<(), Error> {
        let now = Instant::now();
        if view_until.is_some_and(|at| at <= now) {
            return Err(error("view-send-timeout"));
        }
        let id = self.id()?;
        self.part(
            Kind::Control,
            id,
            0,
            data.len(),
            data,
            view_until.map_or(now + Duration::from_secs(5), |at| {
                at.min(now + Duration::from_secs(5))
            }),
        )
    }
    pub fn failure(&mut self, e: &Error) {
        if self.failed {
            return;
        }
        let text = format!("{{\"schema\":1,\"type\":\"failed\",\"phase\":\"{}\",\"reason\":\"{}\",\"declared\":{},\"read\":{}}}",e.phase,e.reason,e.declared,e.read);
        let _ = self.control(text.as_bytes());
    }
    pub fn shutdown(&self) {
        let _ = self.socket.shutdown(Shutdown::Both);
    }
}
impl Drop for Output {
    fn drop(&mut self) {
        self.shutdown();
    }
}
