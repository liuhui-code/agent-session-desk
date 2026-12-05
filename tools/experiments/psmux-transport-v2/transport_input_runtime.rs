// ASD original MIT. Fixed request owners; no native wait or socket under state.
use crate::transport_endpoint_io::Output;
use crate::transport_endpoint_rpc::Client;
use crate::transport_endpoint_state::{error, Shared, State};
use crate::transport_input_rpc::{self, Pending};
use crate::wire_record::Error;
use std::sync::Arc;
use std::time::{Duration, Instant};

pub struct Barrier {
    pub prior: u64,
    pub following: Option<u64>,
    pub until: Instant,
}
pub struct Inputs {
    capacity: Arc<crate::transport_input::capacity::Capacity>,
    slots: [Option<Pending>; 32],
    bytes: usize,
    pub next: u64,
    retired: u64,
    retired_bytes: u64,
    credit_sent: u64,
    pub barrier: Option<Barrier>,
}
impl Inputs {
    pub fn new() -> Result<Self, Error> {
        let capacity = crate::transport_input::capacity::Capacity::new()?;
        Ok(Self {
            capacity,
            slots: std::array::from_fn(|_| None),
            bytes: 0,
            next: 1,
            retired: 0,
            retired_bytes: 0,
            credit_sent: 0,
            barrier: None,
        })
    }
    pub fn begin(&mut self, prior: u64, until: Instant) -> Result<(), Error> {
        if self.barrier.is_some() {
            return Err(error("input-order"));
        }
        self.barrier = Some(Barrier {
            prior,
            following: None,
            until,
        });
        Ok(())
    }
    pub fn following(&mut self, id: u64) {
        if let Some(b) = &mut self.barrier {
            b.following.get_or_insert(id);
        }
    }
    pub fn accept(
        &mut self,
        client: &Arc<Client>,
        shared: &Arc<Shared>,
        data: &[u8],
        binding: [u8; 16],
        features: crate::transport_capability::Features,
        baseline: (u64, u64),
        gestures: &mut crate::transport_mouse_gestures::Gestures,
        copy_gesture: &mut crate::transport_copy_gesture::Gestures,
    ) -> Result<(u64, bool), Error> {
        let barrier = self.barrier.as_ref().ok_or_else(|| error("input-order"))?;
        let input = crate::transport_input::parse_prepaid(
            data,
            binding,
            barrier.prior,
            self.next,
            &self.capacity,
        )?;
        if input
            .mouse
            .is_some_and(|m| features.0 & 256 == 0 || baseline != (m.epoch, m.seq))
        {
            return Err(error("mouse-baseline"));
        }
        if matches!(input.operation,crate::transport_input::Operation::Wheel) && features.0&2048==0 {return Err(error("wheel-unavailable"));}
        let copy_releasing = input.copy.is_some_and(|v| matches!(v.action,
            crate::transport_copy_schema::Action::Pointer(2 | 3, _, _)));
        let releasing = copy_releasing || input
            .mouse
            .is_some_and(|m| m.event.action == crate::transport_input::mouse::Action::Release);
        if releasing && input.encoded > 4096 {
            return Err(error("mouse-release-limit"));
        }
        if input
            .viewport
            .is_some_and(|v| features.0 & 64 == 0 || baseline != (v.epoch, v.seq))
        {
            return Err(error("viewport-baseline"));
        }
        if input.copy.is_some_and(|v| {
            features.0 & 128 == 0
                || v.action.interaction() && features.0 & 512 == 0
                || v.action.pointer() && features.0 & 1024 == 0
                || baseline != (v.epoch, v.seq)
        }) {
            return Err(error("copy-baseline"));
        }
        if barrier.following.is_some_and(|id| input.request >= id) {
            return Err(error("input-order"));
        }
        // A peer cannot spend credits reserved for an accepted gesture's release.
        if self.slots.iter().filter(|s| s.is_some()).count() >= if releasing { 32 } else { 30 }
            || self.bytes + input.encoded
                > if releasing {
                    256 * 1024
                } else {
                    256 * 1024 - 8192
                }
        {
            return Err(error("input-credit"));
        }
        let id = input.request;
        let mutating = input.viewport.is_some() || input.copy.is_some() || matches!(input.operation,crate::transport_input::Operation::Wheel);
        let release = if releasing && !copy_releasing {
            let m = input.mouse.unwrap();
            let scope =
                crate::native_mouse_release::Scope::new(binding, m.event.gesture, m.event.button)
                    .ok_or_else(|| error("mouse-gesture-state"))?;
            Some(
                gestures
                    .take_release(scope)
                    .map_err(|_| error("mouse-gesture-state"))?,
            )
        } else {
            None
        };
        let copy_release = if copy_releasing {
            Some(copy_gesture.take(binding, input.copy.unwrap().gesture)?)
        } else { None };
        let pending = transport_input_rpc::request(client, shared, input, self.capacity.clone(), release, copy_release)?;
        self.bytes += pending.encoded;
        self.slots
            .iter_mut()
            .find(|p| p.is_none())
            .unwrap()
            .replace(pending);
        self.next = self
            .next
            .checked_add(1)
            .ok_or_else(|| error("sequence-exhausted"))?;
        self.barrier = None;
        Ok((id, mutating))
    }
    pub fn next_dispatch(&self) -> Option<u64> {
        if self.barrier.is_some() {
            return None;
        }
        let first = self
            .slots
            .iter()
            .flatten()
            .filter(|p| p.blocks_following())
            .min_by_key(|p| p.seq)?;
        // A state mutation cannot use a native queue handoff as completion of
        // its prefix. Text/key/paste keep pipelining on the original FIFO;
        // resize waits actual known results (or already-retired predecessors).
        if first.mutation
            && self
                .slots
                .iter()
                .flatten()
                .any(|p| p.seq < first.seq && p.result.is_none())
        {
            return None;
        }
        first.dispatch.as_ref().map(|_| first.request)
    }
    pub fn take_dispatch(&mut self, id: u64) -> Option<Box<transport_input_rpc::Request>> {
        self.slots
            .iter_mut()
            .flatten()
            .find(|p| p.request == id)?
            .dispatch
            .take()
    }
    pub fn poll(
        &mut self,
        gestures: &mut crate::transport_mouse_gestures::Gestures,
    ) -> Result<(), Error> {
        // Slots are reused after retirement; physical position is not input
        // order. Keep the first observed native cause in original sequence.
        let mut order: [usize; 32] = std::array::from_fn(|i| i);
        order.sort_unstable_by_key(|i| self.slots[*i].as_ref().map(|p| p.seq));
        for i in order {
            if let Some(p) = &mut self.slots[i] {
                p.poll()?;
                p.finish_gesture(gestures)?;
            }
        }
        Ok(())
    }
    pub fn deadline(&self) -> Option<(Instant, &'static str)> {
        self.slots
            .iter()
            .flatten()
            .filter(|p| p.result.is_none())
            .map(|p| (p.until, p.timeout_reason()))
            .chain(
                self.barrier
                    .as_ref()
                    .map(|b| (b.until, "input-assembly-timeout")),
            )
            .min()
    }
    pub fn next_result(
        &mut self,
    ) -> Option<(
        u64,
        u64,
        &'static str,
        u64,
        Option<crate::transport_input_rpc::StateApplied>,
    )> {
        let p = self.slots.iter_mut().flatten().min_by_key(|p| p.seq)?;
        if p.admitted() && !p.received {
            p.received = true;
            return Some((p.request, p.seq, "received", 0, None));
        }
        let (reason, items) = p.result?;
        Some((p.request, p.seq, reason, items, p.applied))
    }
    pub fn sent(&mut self, id: u64, stage: &str) -> Result<(), Error> {
        if stage == "received" {
            return Ok(());
        }
        let slot = self
            .slots
            .iter_mut()
            .find(|p| p.as_ref().is_some_and(|p| p.request == id))
            .ok_or_else(|| error("input-result-order"))?;
        let p = slot.as_ref().unwrap();
        if p.seq != self.retired + 1 || p.result.is_none() {
            return Err(error("input-result-order"));
        }
        let total = self
            .retired_bytes
            .checked_add(p.encoded as u64)
            .ok_or_else(|| error("sequence-exhausted"))?;
        let p = slot.take().unwrap();
        self.bytes -= p.encoded;
        self.retired = p.seq;
        self.retired_bytes = total;
        Ok(())
    }
    pub fn has_work(&self) -> bool {
        self.credit().is_some()
            || self
                .slots
                .iter()
                .flatten()
                .min_by_key(|p| p.seq)
                .is_some_and(|p| p.result.is_some() || p.admitted() && !p.received)
    }
    pub fn credit(&self) -> Option<(u64, u64)> {
        (self.retired > self.credit_sent).then_some((self.retired, self.retired_bytes))
    }
    pub fn credit_written(&mut self, seq: u64) -> Result<(), Error> {
        if seq <= self.credit_sent || seq > self.retired {
            return Err(error("input-credit-order"));
        }
        self.credit_sent = seq;
        Ok(())
    }
}
pub fn receive(shared: &Arc<Shared>, client: &Arc<Client>, data: &[u8]) -> Result<(), Error> {
    shared.transition(|s| {
        let (id, mutating) = s.inputs.accept(
            client,
            shared,
            data,
            s.info.scope.binding.bytes(),
            client.features,
            (s.info.epoch, s.info.seq),
            &mut s.gestures,
            &mut s.copy_gesture,
        )?;
        if mutating {
            s.phase = crate::transport_endpoint_state::Phase::Mutating;
        }
        s.last_request = s.last_request.max(id);
        Ok(())
    })
}
pub fn write(output: &mut Output, shared: &Arc<Shared>, binding: &str) -> Result<(), Error> {
    let round = Instant::now();
    for _ in 0..4 {
        let credit = shared.transition(|s| Ok(s.inputs.credit()))?;
        if let Some((seq, bytes)) = credit {
            output.control(format!("{{\"schema\":1,\"type\":\"input_credit\",\"binding\":\"{}\",\"through_input_seq\":{},\"released_bytes\":{}}}",binding,seq,bytes).as_bytes())?;
            shared.transition(|s| s.inputs.credit_written(seq))?;
            if round.elapsed() >= Duration::from_millis(2) {
                break;
            }
            continue;
        }
        let next = shared.transition(|s| {
            s.inputs.poll(&mut s.gestures)?;
            Ok(s.inputs.next_result())
        })?;
        let Some((id, seq, stage, items, applied)) = next else {
            break;
        };
        let kind = if stage == "received" || stage == "input_written" {
            stage
        } else {
            "input_rejected"
        };
        match applied {
            Some(transport_input_rpc::StateApplied::Viewport(v)) => {
                output.control(format!("{{\"schema\":1,\"type\":\"viewport_result\",\"request_id\":{},\"input_seq\":{},\"binding\":\"{}\",\"cols\":{},\"rows\":{},\"native_calls\":{}}}",id,seq,binding,v.cols,v.rows,v.native_calls).as_bytes())?;
            }
            Some(transport_input_rpc::StateApplied::Copy(v)) => {
                let suffix = v
                    .yank
                    .map(|id| format!(",\"yank_event_id\":{}", id))
                    .unwrap_or_default();
                output.control(format!("{{\"schema\":1,\"type\":\"copy_state_result\",\"request_id\":{},\"input_seq\":{},\"binding\":\"{}\",\"cols\":{},\"rows\":{},\"copy_mode\":{},\"scroll_offset\":{}{}}}",id,seq,binding,v.cols,v.rows,v.copy,v.offset,suffix).as_bytes())?;
            }
            Some(transport_input_rpc::StateApplied::Wheel(v)) => {
                output.control(format!("{{\"schema\":1,\"type\":\"wheel_result\",\"request_id\":{},\"input_seq\":{},\"binding\":\"{}\",\"cols\":{},\"rows\":{},\"copy_mode\":{},\"scroll_offset\":{},\"native_written\":{},\"queued_items\":{}}}",id,seq,binding,v.state.cols,v.state.rows,v.state.copy,v.state.offset,v.native,v.queued).as_bytes())?;
            }
            None => {
                output.control(format!("{{\"schema\":1,\"type\":\"{}\",\"request_id\":{},\"input_seq\":{},\"binding\":\"{}\",\"queued_items\":{},\"reason\":\"{}\"}}",kind,id,seq,binding,items,if kind=="input_rejected"{stage}else{""}).as_bytes())?;
            }
        }
        shared.transition(|s| {
            let mutating = s
                .inputs
                .slots
                .iter()
                .flatten()
                .any(|p| p.request == id && p.mutation);
            s.inputs.sent(id, stage)?;
            if mutating && stage != "received" {
                s.phase = crate::transport_endpoint_state::Phase::NeedsView;
            }
            Ok(())
        })?;
        if round.elapsed() >= Duration::from_millis(2) {
            break;
        }
    }
    Ok(())
}
// A capture must not allocate the next view while the prior wire owner lives.
// Input/subscription need no new view; an early valid ACK can authorize them.
fn next_dispatch(s: &State) -> Option<u64> {
    if s.inputs.barrier.is_some() {
        return None;
    }
    let capture = s
        .pending
        .as_ref()
        .filter(|p| p.dispatch.is_some())
        .map(|p| p.request);
    let subscribe = s
        .subscription
        .as_ref()
        .filter(|p| p.dispatch.is_some())
        .map(|p| p.request);
    let next = capture
        .into_iter()
        .chain(subscribe)
        .chain(s.inputs.next_dispatch())
        .min()?;
    if capture == Some(next) && s.view_until.is_some() {
        return None;
    }
    Some(next)
}
pub fn dispatchable(s: &State) -> bool {
    next_dispatch(s).is_some()
}
pub fn dispatch(s: &mut State) -> Option<crate::types::CtrlReq> {
    let next = next_dispatch(s)?;
    if s.inputs.next_dispatch() == Some(next) {
        return s
            .inputs
            .take_dispatch(next)
            .map(crate::types::CtrlReq::TransportInput);
    }
    if s.pending.as_ref().is_some_and(|p| p.request == next) {
        return s
            .pending
            .as_mut()?
            .dispatch
            .take()
            .map(crate::types::CtrlReq::TransportEndpoint);
    }
    s.subscription
        .as_mut()?
        .dispatch
        .take()
        .map(crate::types::CtrlReq::TransportEventSubscribe)
}
