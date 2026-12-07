// ASD original MIT. Whole-operation admission, not a larger native chunk.
use crate::native_payload::{Hold, State, MAX_CHUNK};
use crate::transport_memory::{global, Lease};
use std::sync::Arc;

// Fixed source: PASTE_SLICE=64KiB; Windows injector has 2048 u16 units,
// 2048 usize offsets and 2048 INPUT_RECORDs. Its arrays are destroyed before
// pipe fallback. Main pipe scratch and inject route are mutually exclusive.
pub const WORKSPACE: usize = MAX_CHUNK;

fn workspace() -> Option<Arc<Lease>> {
    Some(Arc::new(global().take(
        WORKSPACE + std::mem::size_of::<Lease>() + 2 * std::mem::size_of::<usize>(),
    )?))
}
// Direct legacy/native callers also own injector arrays and pipe fallback
// scratch, even when no Main paste guard or delivery tracker was installed.
pub fn adopt<T>(state: &Arc<State>, value: T, capacity: usize) -> Result<Box<crate::native_payload::Tracked<T>>, T> {
    let hold = (|| {
        let workspace = workspace()?;
        let mut hold = Hold::new(state, capacity, std::mem::size_of::<crate::native_payload::Tracked<T>>())?;
        hold.retain_workspace(workspace);
        Some(hold)
    })();
    match hold {
        Some(hold) => crate::native_payload::Tracked::reserved_value(hold, value, capacity),
        None => Err(value),
    }
}

pub struct Reservation {
    holds: [Option<Hold>; 2],
    next: usize,
    // Retain through Main scratch destruction, even if a fast worker has
    // already finished the first part. Each native hold retains this too.
    _workspace: Arc<Lease>,
}
impl Reservation {
    pub fn new(state: &Arc<State>, text: usize, metadata: usize) -> Option<Self> {
        if text == 0 || text > MAX_CHUNK {
            return None;
        }
        let workspace = workspace()?;
        let total = text.checked_add(12)?;
        let mut first = Hold::new(state, total.min(MAX_CHUNK), metadata)?;
        first.retain_workspace(workspace.clone());
        let mut second = if total > MAX_CHUNK {
            Some(Hold::new(state, total - MAX_CHUNK, metadata)?)
        } else {
            None
        };
        if let Some(hold) = &mut second {
            hold.retain_workspace(workspace.clone());
        }
        Some(Self {
            holds: [Some(first), second],
            next: 0,
            _workspace: workspace,
        })
    }
    pub fn take(&mut self) -> Option<Hold> {
        let value = self.holds.get_mut(self.next)?.take()?;
        self.next += 1;
        Some(value)
    }
}

#[cfg(test)]
#[path = "native_paste_budget_tests.rs"]
mod tests;
