// ASD original MIT. One original copy gesture, no PTY or synthetic release.
use crate::event_source::{future::YankReservation, Source};
use crate::input_admission::{self, MainPermit, ReleasePermit};
use crate::transport_copy_authority::Stamp;
use crate::transport_endpoint_state::Shared;
use crate::transport_memory::{global, Lease};
use crate::transport_scope::Scope;
use crate::wire_record::Error;
use std::sync::Arc;

pub const CAPTURE_BYTES: usize = 6 * 65536 + 1024;
pub const CONTEXT_BYTES: usize = 4096;
fn bad(reason: &'static str) -> Error {
    Error::new("copy-gesture", reason, 0, 0)
}
pub struct Prepaid {
    pub future: Option<Box<YankReservation>>,
    pub capture: Lease,
    pub context: Lease,
}
pub struct Reservation {
    scope: Scope,
    gesture: u64,
    stamp: Stamp,
    main: Option<ReleasePermit>,
    prepaid: Prepaid,
    _memory: Lease,
}
impl Reservation {
    pub fn reserve(
        source: &Arc<Source>,
        shared: &Arc<Shared>,
        scope: Scope,
        gesture: u64,
        stamp: Stamp,
        host: bool,
    ) -> Result<Box<Self>, Error> {
        let main = input_admission::release().ok_or_else(|| bad("resource-limit"))?;
        let mut memory = global()
            .take(CAPTURE_BYTES + CONTEXT_BYTES + std::mem::size_of::<Self>())
            .ok_or_else(|| bad("resource-limit"))?;
        let capture = memory.split(CAPTURE_BYTES).ok_or_else(|| bad("resource-limit"))?;
        let context = memory.split(CONTEXT_BYTES).ok_or_else(|| bad("resource-limit"))?;
        let future = if host {
            let future=source.reserve_yank(shared,gesture)?;
            if !future.matches(shared,scope,gesture){return Err(bad("scope"));}
            Some(future)
        }else{None};
        Ok(Box::new(Self {
            scope, gesture, stamp, main: Some(main),
            prepaid: Prepaid { future, capture, context }, _memory: memory,
        }))
    }
    pub fn matches(&self, scope: Scope, gesture: u64, stamp: Stamp) -> bool {
        self.scope == scope && self.gesture == gesture && self.stamp == stamp
    }
    pub fn take_main(&mut self) -> Result<MainPermit, Error> {
        self.main.take().map(MainPermit::Release).ok_or_else(|| bad("release-owner"))
    }
    pub fn into_prepaid(self: Box<Self>) -> Prepaid {
        self.prepaid
    }
}
pub struct Gestures {
    active: Option<Box<Reservation>>,
}
impl Gestures {
    pub const fn new() -> Self { Self { active: None } }
    pub fn cancel(&mut self) { self.active = None; }
    pub fn install(&mut self, mut owner: Box<Reservation>, stamp: Stamp) {
        owner.stamp = stamp;
        self.active = Some(owner);
    }
    pub fn current(&self, scope: Scope, gesture: u64, stamp: Stamp) -> bool {
        self.active.as_ref().is_some_and(|v| v.matches(scope, gesture, stamp))
    }
    pub fn update(&mut self, scope: Scope, gesture: u64, stamp: Stamp) -> Result<(), Error> {
        let owner = self.active.as_mut().ok_or_else(|| bad("missing-owner"))?;
        if owner.scope != scope || owner.gesture != gesture {
            return Err(bad("scope"));
        }
        owner.stamp = stamp;
        Ok(())
    }
    pub fn take(&mut self, binding: [u8; 16], gesture: u64) -> Result<Box<Reservation>, Error> {
        if !self.active.as_ref().is_some_and(|v| {
            v.scope.binding.bytes() == binding && v.gesture == gesture
        }) {
            return Err(bad("missing-owner"));
        }
        Ok(self.active.take().unwrap())
    }
}
