// ASD original MIT. Original-binding future yank credit and prepaid storage.
use super::{error, Source};
use crate::event_payload::{self, Intent};
use crate::event_slots::FuturePermit;
use crate::transport_endpoint_state::Shared;
use crate::transport_memory::{global, text_quote, Lease};
use crate::transport_scope::Scope;
use crate::wire_record::{Error, MAX_ACTION};
use std::sync::{atomic::Ordering, Arc, Weak};

// No Drop may reenter State. The opaque permit only flips its cancellation bit;
// the next original queue operation retires that fixed metadata reference.
pub struct YankReservation {
    source: Arc<Source>,
    target: Weak<Shared>,
    scope: Scope,
    permit: FuturePermit,
    text: Option<Lease>,
    frame: Option<Lease>,
    _memory: Lease,
}
impl Source {
    // This completes before the original press changes native selection state.
    pub fn reserve_yank(
        self: &Arc<Self>,
        shared: &Arc<Shared>,
        gesture: u64,
    ) -> Result<Box<YankReservation>, Error> {
        if gesture == 0 {
            return Err(error("yank-source"));
        }
        let text_bytes =
            text_quote(event_payload::MAX_TEXT).ok_or_else(|| error("resource-limit"))?;
        let frame_bytes = text_quote(MAX_ACTION).ok_or_else(|| error("resource-limit"))?;
        let mut memory = global()
            .take(text_bytes + frame_bytes + std::mem::size_of::<YankReservation>())
            .ok_or_else(|| error("resource-limit"))?;
        let text = memory
            .split(text_bytes)
            .ok_or_else(|| error("resource-limit"))?;
        let frame = memory
            .split(frame_bytes)
            .ok_or_else(|| error("resource-limit"))?;
        let audience = self.audience.lock().unwrap();
        if !self.allowed.load(Ordering::Acquire)
            || !self.alive.load(Ordering::Acquire)
            || !audience
                .viewers
                .iter()
                .flatten()
                .any(|v| v.target.ptr_eq(&Arc::downgrade(shared)))
        {
            return Err(error("yank-scope"));
        }
        let (scope, permit) = shared.transition(|s| {
            if !s.events_enabled
                || s.info.scope.backend != self.backend
                || s.info.scope.pane != self.pane
            {
                return Err(error("yank-scope"));
            }
            // Capacity is a pre-press refusal, not a terminal stream failure.
            // transition's outer Err is reserved for actual scope/health faults.
            Ok(s.events
                .reserve_future(gesture, MAX_ACTION)
                .map(|permit| (s.info.scope, permit)))
        })??;
        drop(audience);
        Ok(Box::new(YankReservation {
            source: self.clone(),
            target: Arc::downgrade(shared),
            scope,
            permit,
            text: Some(text),
            frame: Some(frame),
            _memory: memory,
        }))
    }
}
impl YankReservation {
    pub fn gesture(&self) -> u64 {
        self.permit.gesture()
    }
    pub fn matches(&self, shared: &Arc<Shared>, scope: Scope, gesture: u64) -> bool {
        self.scope == scope
            && self.gesture() == gesture
            && self.target.ptr_eq(&Arc::downgrade(shared))
    }
    // Consume only at the real originating release; there is no replay/fallback.
    // Existing Source publication order is preserved, independent of view slots.
    pub fn publish(mut self: Box<Self>, request: u64, text: &str) -> Result<u64, Error> {
        if request <= self.gesture() || text.len() > event_payload::MAX_TEXT || text.contains('\0')
        {
            return Err(error("yank-source"));
        }
        if text.is_empty() {
            return Ok(0);
        }
        let shared = self.target.upgrade().ok_or_else(|| error("closed"))?;
        let text = crate::transport_memory::copy_prepaid(
            text,
            self.text.take().ok_or_else(|| error("future-state"))?,
        )
        .ok_or_else(|| error("resource-limit"))?;
        let source = self.source.clone();
        let mut audience = source.audience.lock().unwrap();
        if !source.allowed.load(Ordering::Acquire)
            || !source.alive.load(Ordering::Acquire)
            || !audience
                .viewers
                .iter()
                .flatten()
                .any(|v| v.target.ptr_eq(&Arc::downgrade(&shared)))
        {
            return Err(error("yank-scope"));
        }
        let id = audience
            .next
            .checked_add(1)
            .ok_or_else(|| error("sequence-exhausted"))?;
        let frame = self.frame.take().ok_or_else(|| error("future-state"))?;
        shared.transition(|s| {
            if !s.events_enabled || s.info.scope != self.scope {
                return Err(error("yank-scope"));
            }
            let mut selector = [0; 8];
            selector[0] = b'c';
            s.events.push_reserved(
                &mut self.permit,
                Intent {
                    id,
                    origin: Some((self.scope.binding.bytes(), request)),
                    selector,
                    selector_len: 1,
                    text,
                },
                self.scope,
                frame,
            )
        })?;
        audience.next = id;
        drop(audience);
        shared.wake.pulse();
        Ok(id)
    }
}
