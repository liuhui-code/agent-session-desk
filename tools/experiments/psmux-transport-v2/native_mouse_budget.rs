// ASD original MIT. Prepay both existing mouse routes before either can run.
use crate::native_payload::{Hold, State};
use crate::transport_memory::{global, Lease};
use std::sync::Arc;
pub const PART_BYTES: usize = 128;
pub const WORKSPACE: usize = 2048;
pub struct Reservation {
    holds: [Option<Hold>; 2],
    next: usize,
    _workspace: Arc<Lease>,
}
impl Reservation {
    pub fn new(state: &Arc<State>, metadata: usize) -> Option<Self> {
        let workspace = Arc::new(global().take(WORKSPACE + std::mem::size_of::<Lease>() + 2*std::mem::size_of::<usize>())?);
        let mut a = Hold::new(state, PART_BYTES, metadata)?;
        let mut b = Hold::new(state, PART_BYTES, metadata)?;
        a.retain_workspace(workspace.clone()); b.retain_workspace(workspace.clone());
        Some(Self { holds: [Some(a), Some(b)], next: 0, _workspace: workspace })
    }
    pub fn take(&mut self) -> Option<Hold> {
        let hold = self.holds.get_mut(self.next)?.take()?;
        self.next += 1; Some(hold)
    }
}
