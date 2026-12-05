// ASD original MIT. Optional observer owned by the actual original pane writer.
#[path = "event_future.rs"]
pub mod future;
use crate::event_payload::{self, Intent};
use crate::transport_endpoint_state::Shared;
use crate::transport_memory::{global, Lease};
use crate::transport_scope::Scope;
use crate::wire_record::Error;
use std::sync::{
    atomic::{AtomicBool, Ordering},
    Arc, Mutex, Weak,
};

struct Viewer {
    target: Weak<Shared>,
    _allocation: Arc<Lease>,
}
struct Audience {
    next: u64,
    viewers: [Option<Viewer>; 4],
}
pub struct Source {
    backend: crate::transport_identity::Epoch,
    pane: crate::transport_identity::Epoch,
    audience: Mutex<Audience>,
    allowed: AtomicBool,
    alive: AtomicBool,
    _memory: Lease,
}
fn error(reason: &'static str) -> Error {
    Error::new("event", reason, 0, 0)
}
impl Source {
    pub fn new(scope: Scope, allowed: bool) -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            backend: scope.backend,
            pane: scope.pane,
            audience: Mutex::new(Audience {
                next: 0,
                viewers: std::array::from_fn(|_| None),
            }),
            allowed: AtomicBool::new(allowed),
            alive: AtomicBool::new(true),
            _memory: memory,
        }))
    }
    pub fn policy(&self, allowed: bool) {
        let _publication = self.audience.lock().unwrap();
        self.allowed.store(allowed, Ordering::Release);
    }
    pub fn retire(&self) {
        self.alive.store(false, Ordering::Release);
        let viewers: [Option<Arc<Shared>>; 4] = {
            let mut a = self.audience.lock().unwrap();
            std::array::from_fn(|i| a.viewers[i].take().and_then(|v| v.target.upgrade()))
        };
        for view in viewers.into_iter().flatten() {
            view.finish(Some(Error::new("identity", "stale-scope", 0, 0)));
        }
    }
    pub fn subscribe(&self, shared: &Arc<Shared>) -> Result<(), Error> {
        let mut a = self.audience.lock().unwrap();
        if !self.alive.load(Ordering::Acquire) {
            return Err(error("scope"));
        }
        shared.transition(|s| {
            if s.info.scope.backend != self.backend || s.info.scope.pane != self.pane {
                return Err(error("scope"));
            }
            s.events_enabled = true;
            Ok(())
        })?;
        if a.viewers
            .iter()
            .flatten()
            .any(|v| v.target.ptr_eq(&Arc::downgrade(shared)))
        {
            return Ok(());
        }
        let slot = a
            .viewers
            .iter_mut()
            .find(|v| v.as_ref().is_none_or(|v| v.target.strong_count() == 0))
            .ok_or_else(|| error("capacity"))?;
        *slot = Some(Viewer {
            target: Arc::downgrade(shared),
            _allocation: shared.retain_allocation(),
        });
        Ok(())
    }
    pub fn unsubscribe(&self, binding: crate::transport_identity::Epoch) {
        let mut a = self.audience.lock().unwrap();
        for slot in &mut a.viewers {
            if slot.as_ref().is_some_and(|v| {
                v.target
                    .upgrade()
                    .is_none_or(|s| s.state.lock().unwrap().info.scope.binding == binding)
            }) {
                *slot = None;
            }
        }
    }
    // Original request only. This cannot broadcast a user action to peers.
    pub fn user_yank(&self, shared: &Arc<Shared>, request: u64, text: &str) -> Result<u64, Error> {
        if request == 0 || text.len() > event_payload::MAX_TEXT || text.contains('\0') {
            return Err(error("yank-source"));
        }
        let payload = crate::transport_memory::copy(text).ok_or_else(|| error("resource-limit"))?;
        let mut audience = self.audience.lock().unwrap();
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
        audience.next = audience
            .next
            .checked_add(1)
            .ok_or_else(|| error("sequence-exhausted"))?;
        let id = audience.next;
        let result = shared.transition(|s| {
            if !s.events_enabled
                || s.info.scope.backend != self.backend
                || s.info.scope.pane != self.pane
            {
                return Err(error("yank-scope"));
            }
            let mut selector = [0; 8];
            selector[0] = b'c';
            s.events.push(
                Intent {
                    id,
                    origin: Some((s.info.scope.binding.bytes(), request)),
                    selector,
                    selector_len: 1,
                    text: payload,
                },
                s.info.scope,
            )
        });
        shared.wake.pulse();
        result.map(|_| id)
    }
}
impl vt100::ClipboardObserver for Source {
    fn clipboard(&self, selector: &[u8], data: &[u8]) {
        if !self.allowed.load(Ordering::Acquire)
            || !self.alive.load(Ordering::Acquire)
            || selector.len() > 8
            || !selector.iter().all(|b| b"cpqs01234567".contains(b))
        {
            return;
        }
        // Single serial publication point: source IDs and per-client delivery
        // order cannot invert. No caller holds State while entering this lock.
        let mut audience = self.audience.lock().unwrap();
        if !self.allowed.load(Ordering::Acquire) || !self.alive.load(Ordering::Acquire) {
            return;
        }
        let viewers: [Option<Arc<Shared>>; 4] = std::array::from_fn(|i| {
            audience.viewers[i]
                .as_ref()
                .and_then(|v| v.target.upgrade())
                .filter(|v| !v.state.lock().unwrap().closed)
        });
        if viewers.iter().all(Option::is_none) {
            return;
        }
        let result: Result<Option<Intent>, Error> = (|| {
            let Some(text) = event_payload::decode(data)? else {
                return Ok(None);
            };
            audience.next = audience
                .next
                .checked_add(1)
                .ok_or_else(|| error("sequence-exhausted"))?;
            let mut sel = [0; 8];
            sel[..selector.len()].copy_from_slice(selector);
            Ok(Some(Intent {
                id: audience.next,
                origin: None,
                selector: sel,
                selector_len: selector.len(),
                text,
            }))
        })();
        for viewer in viewers.into_iter().flatten() {
            let _ = viewer.transition(|s| {
                if !self.alive.load(Ordering::Acquire) || !s.events_enabled {
                    return Ok(());
                }
                match &result {
                    Ok(Some(item)) => s.events.push(item.clone(), s.info.scope),
                    Ok(None) => Ok(()),
                    Err(e) => Err(e.clone()),
                }
            });
            viewer.wake.pulse();
        }
    }
}
