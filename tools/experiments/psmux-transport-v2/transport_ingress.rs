// ASD original MIT. One paid action assembly, controls may pass between parts.
use crate::transport_memory::{global, Lease};
use crate::wire_record::{self as wire, Error, Header, Kind};
use std::io::Read;
pub trait Reader: Read {
    fn begin_record(&mut self);
    fn record_started(&self) -> Option<Instant> {
        None
    }
}
use std::time::{Duration, Instant};

pub enum Incoming {
    Control(usize),
    InputStart,
    Input(usize),
}
struct Action {
    id: u64,
    total: usize,
    offset: usize,
    end: Instant,
}
pub struct Ingress {
    control: Box<[u8; wire::MAX_CONTROL]>,
    input: Box<[u8]>,
    highest: u64,
    pending: Option<Header>,
    action: Option<Action>,
    complete: bool,
    _memory: Lease,
}
fn error(reason: &'static str) -> Error {
    Error::new("input-read", reason, 0, 0)
}
impl Ingress {
    pub fn new() -> Result<Self, Error> {
        let memory = global()
            .take(wire::MAX_CONTROL + wire::MAX_ACTION + std::mem::size_of::<Self>())
            .ok_or_else(|| error("resource-limit"))?;
        let mut input = Vec::new();
        input
            .try_reserve_exact(wire::MAX_ACTION)
            .map_err(|_| error("resource-limit"))?;
        if input.capacity() != wire::MAX_ACTION {
            return Err(error("resource-limit"));
        }
        input.resize(wire::MAX_ACTION, 0);
        Ok(Self {
            control: Box::new([0; wire::MAX_CONTROL]),
            input: input.into_boxed_slice(),
            _memory: memory,
            highest: 0,
            pending: None,
            action: None,
            complete: false,
        })
    }
    pub fn end(&self) -> Option<Instant> {
        self.action
            .as_ref()
            .filter(|_| !self.complete)
            .map(|a| a.end)
    }
    pub fn payload(&self, n: usize) -> &[u8] {
        &self.control[..n]
    }
    pub fn input(&self) -> &[u8] {
        &self.input[..self.action.as_ref().unwrap().total]
    }
    pub fn next(&mut self, r: &mut impl Reader, inputs: bool) -> Result<Option<Incoming>, Error> {
        if self.complete {
            if let Some(a) = &self.action {
                self.input[..a.total].fill(0);
            }
            self.action = None;
            self.complete = false;
        }
        loop {
            let h = match self.pending.take() {
                Some(h) => h,
                None => {
                    r.begin_record();
                    match wire::read_header(r)? {
                        Some(h) => h,
                        None if self.action.is_none() => return Ok(None),
                        None => return Err(error("incomplete-message")),
                    }
                }
            };
            if h.kind == Kind::Control {
                if h.id <= self.highest {
                    return Err(error("message-id-reused"));
                }
                self.highest = h.id;
                wire::read_body(r, h, &mut self.control[..h.bytes])?;
                return Ok(Some(Incoming::Control(h.bytes)));
            }
            if h.kind != Kind::Input || !inputs {
                return Err(error("unexpected-kind"));
            }
            if h.offset == 0 && self.action.is_none() {
                if h.id <= self.highest {
                    return Err(error("message-id-reused"));
                }
                self.action = Some(Action {
                    id: h.id,
                    total: h.total as usize,
                    offset: 0,
                    end: r.record_started().unwrap_or_else(Instant::now) + Duration::from_secs(30),
                });
                self.highest = h.id;
                self.pending = Some(h);
                return Ok(Some(Incoming::InputStart));
            }
            let a = self.action.as_mut().ok_or_else(|| error("missing-first"))?;
            if h.id != a.id || h.total as usize != a.total || h.offset as usize != a.offset {
                return Err(error("fragment-order"));
            }
            if Instant::now() >= a.end {
                return Err(error("message-timeout"));
            }
            wire::read_body(r, h, &mut self.input[a.offset..a.offset + h.bytes])?;
            a.offset += h.bytes;
            if a.offset == a.total {
                self.complete = true;
                return Ok(Some(Incoming::Input(a.offset)));
            }
        }
    }
}

#[cfg(test)]
#[path = "transport_ingress_tests.rs"]
mod tests;
