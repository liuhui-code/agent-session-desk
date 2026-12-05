// ASD original MIT. Binding-owned gesture resources, no synthesized input.
use crate::delivery_ledger::Refusal;
use crate::native_mouse_release::{Reservation, Scope};

#[derive(Clone, Copy, PartialEq, Eq)]
enum Phase {
    Press,
    Active,
    Closing,
}
struct Entry {
    scope: Scope,
    phase: Phase,
    resource: Option<Box<Reservation>>,
}
pub struct Gestures {
    binding: [u8; 16],
    closed: bool,
    slots: [Option<Entry>; 2],
}
impl Gestures {
    pub fn new(binding: [u8; 16]) -> Self {
        Self {
            binding,
            closed: false,
            slots: [None, None],
        }
    }
    pub fn install(&mut self, scope: Scope, resource: Box<Reservation>) -> Result<(), Refusal> {
        if self.closed {
            return Err(Refusal::Closed);
        }
        if scope.binding() != self.binding || resource.scope() != scope {
            return Err(Refusal::WrongWriter);
        }
        resource.validate_scope(scope)?;
        if self
            .slots
            .iter()
            .flatten()
            .any(|s| s.scope.gesture() == scope.gesture() || s.scope.button() == scope.button())
        {
            return Err(Refusal::Resource);
        }
        let slot = self
            .slots
            .iter_mut()
            .find(|s| s.is_none())
            .ok_or(Refusal::Resource)?;
        *slot = Some(Entry {
            scope,
            phase: Phase::Press,
            resource: Some(resource),
        });
        Ok(())
    }
    fn index(&self, scope: Scope) -> Result<usize, Refusal> {
        if self.closed {
            return Err(Refusal::Closed);
        }
        if scope.binding() != self.binding {
            return Err(Refusal::WrongWriter);
        }
        self.slots
            .iter()
            .position(|s| s.as_ref().is_some_and(|s| s.scope == scope))
            .ok_or(Refusal::Unavailable)
    }
    // The controller calls this only after the original press fence result.
    pub fn contains(&self, scope: Scope) -> bool {
        self.index(scope).is_ok()
    }
    pub fn press_result(&mut self, scope: Scope, written: bool) -> Result<(), Refusal> {
        let i = self.index(scope)?;
        let s = self.slots[i].as_mut().unwrap();
        if s.phase != Phase::Press {
            return Err(Refusal::Unavailable);
        }
        if written {
            s.phase = Phase::Active;
        } else {
            self.slots[i] = None;
        }
        Ok(())
    }
    pub fn motion(&self, scope: Scope) -> Result<(), Refusal> {
        let s = self.slots[self.index(scope)?].as_ref().unwrap();
        if s.phase != Phase::Active {
            return Err(Refusal::Unavailable);
        }
        s.resource
            .as_ref()
            .ok_or(Refusal::Unavailable)?
            .validate_scope(scope)
    }
    pub fn take_release(&mut self, scope: Scope) -> Result<Box<Reservation>, Refusal> {
        self.motion(scope)?;
        let i = self.index(scope)?;
        let s = self.slots[i].as_mut().unwrap();
        let resource = s.resource.take().ok_or(Refusal::Unavailable)?;
        s.phase = Phase::Closing;
        Ok(resource)
    }
    // A Main handoff or dropped ticket is not retirement. The controller must
    // observe native completion (or a confirmed mode-defined no-report result).
    pub fn release_result(&mut self, scope: Scope) -> Result<(), Refusal> {
        let i = self.index(scope)?;
        if self.slots[i].as_ref().unwrap().phase != Phase::Closing {
            return Err(Refusal::Unavailable);
        }
        self.slots[i] = None;
        Ok(())
    }
    pub fn is_open(&self) -> bool {
        self.slots.iter().any(|s| s.is_some())
    }
    pub fn close(&mut self) {
        self.closed = true;
        for s in &mut self.slots {
            *s = None;
        }
    }
}
