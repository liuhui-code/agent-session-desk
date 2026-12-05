// ASD original MIT. One event at a time, with ordinary physical-record fairness.
use crate::event_payload::Intent;
use crate::transport_endpoint_io::Output;
use crate::transport_endpoint_state::Shared;
use crate::transport_memory::SharedText;
use crate::wire_record::{Error, Kind, HEADER_BYTES, MAX_RECORD};
use std::time::{Duration, Instant};

pub struct Active {
    wire: SharedText,
    seq: u64,
    id: Option<u64>,
    offset: usize,
    end: Instant,
}
impl Active {
    pub fn new(seq: u64, item: Intent, shared: &Shared) -> Result<Self, Error> {
        let (scope, memory) =
            shared.transition(|s| Ok((s.info.scope, s.events.take_encoding_memory(seq)?)))?;
        let end = Instant::now() + Duration::from_secs(30);
        shared.transition(|s| {
            s.event_until = Some(end);
            Ok(())
        })?;
        let wire = match memory {
            Some(memory) => crate::event_payload::encode_prepaid(&item, seq, scope, memory)?,
            None => crate::event_payload::encode(&item, seq, scope)?,
        };
        Ok(Self {
            wire,
            seq,
            id: None,
            offset: 0,
            end,
        })
    }
    pub fn part(&mut self, output: &mut Output, shared: &Shared) -> Result<bool, Error> {
        let id = match self.id {
            Some(id) => id,
            None => {
                let id = output.id()?;
                self.id = Some(id);
                id
            }
        };
        let end = (self.offset + MAX_RECORD - HEADER_BYTES).min(self.wire.len());
        shared.transition(|s| {
            if end == self.wire.len() {
                s.events.last_admitted(self.seq)?;
            }
            Ok(())
        })?;
        output.part(
            Kind::Event,
            id,
            self.offset,
            self.wire.len(),
            &self.wire.as_bytes()[self.offset..end],
            self.end,
        )?;
        self.offset = end;
        if end == self.wire.len() {
            shared.transition(|s| {
                s.event_until = None;
                s.events.written(self.seq)
            })?;
            shared.wake.pulse();
            return Ok(true);
        }
        Ok(false)
    }
}
