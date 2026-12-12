// ASD original MIT. Recurring observations share the existing format workers.
use crate::control_command::Hold;
use crate::format_task_topology::Stamp;
use crate::reply_flow::{Gate, Permit};
use crate::transport_memory::{global, Lease};
use crate::types::{AppState, ControlClient, ControlNotification, CtrlReq};
use std::collections::HashMap;
use std::sync::{Arc, LazyLock, mpsc, atomic::{AtomicBool, Ordering}};

static BACKGROUND: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(2));
pub struct Ticket { cancelled: AtomicBool, _slot: Permit, _memory: Lease }
impl Ticket {
    fn new() -> Option<Arc<Self>> {
        Some(Arc::new(Self { cancelled: AtomicBool::new(false), _slot: BACKGROUND.enter()?, _memory: global().take(1024)? }))
    }
    pub fn cancelled(&self) -> bool { self.cancelled.load(Ordering::Acquire) }
    fn cancel(&self) { self.cancelled.store(true, Ordering::Release); }
}
// One compact weak identity, not a duplicate 256-pane topology per cache key.
pub struct Context { session: usize, window: usize, index: usize, pane: Stamp }
impl Context {
    pub(crate) fn capture(app: &AppState) -> Option<Self> {
        let window = app.windows.get(app.active_idx)?;
        let pane = window.floating_focus.and_then(|i| window.floating.get(i).map(|p| &p.pane))
            .or_else(|| crate::tree::active_pane(&window.root, &window.active_path))?;
        Some(Self { session: app.session_id, window: window.id, index: app.active_idx, pane: Stamp::new(pane) })
    }
    pub(crate) fn valid(&self, app: &AppState) -> bool {
        Self::capture(app).is_some_and(|now| self.session == now.session && self.window == now.window
            && self.index == now.index && self.pane.key() == now.pane.key()
            && app.windows.get(now.index).and_then(|w| {
                w.floating_focus.and_then(|i| w.floating.get(i).map(|p| &p.pane))
                    .or_else(|| crate::tree::active_pane(&w.root, &w.active_path))
            }).is_some_and(|pane| self.pane.matches(pane)))
    }
}
#[derive(Default)]
pub struct Client {
    generation: u64, pending: Option<Pending>, contexts: HashMap<String, Context>,
}
struct Pending {
    name: String, generation: u64, context: Option<Context>,
    result: mpsc::Receiver<crate::format_expansion::Reply>,
    ticket: Arc<Ticket>, _owner: Hold,
}
impl Drop for Pending { fn drop(&mut self) { self.ticket.cancel(); } }
pub fn invalidate(cc: &mut ControlClient, name: &str) -> bool {
    cc.subscription_state.pending.take(); // Cancels; real worker retains quota until retirement.
    cc.subscription_state.contexts.remove(name);
    let Some(next) = cc.subscription_state.generation.checked_add(1) else { cc.notification_tx.close(); return false; };
    cc.subscription_state.generation = next;
    true
}
pub fn unsubscribe(cc: &mut ControlClient, name: &str) {
    invalidate(cc, name);
    cc.subscriptions.remove(name);
    cc.subscription_values.remove(name);
    cc.subscription_last_check.remove(name);
}
pub fn pending(cc: &ControlClient) -> bool { cc.subscription_state.pending.is_some() }
pub fn start(app: &mut AppState, id: u64, name: String, format: String) {
    let Some(context) = Context::capture(app) else { return; };
    let Some(cc) = app.control_clients.get(&id) else { return; };
    if pending(cc) { return; }
    let Some(ticket) = Ticket::new() else { return; };
    let generation = cc.subscription_state.generation;
    let Some((guard, owner)) = crate::control_command::observation(&cc.notification_tx, ticket.clone()) else { return; };
    let (send, result) = mpsc::channel();
    // Capture exactly once on Main; all evaluation/RPC/timeout uses the original
    // format job machinery. Background admission reserves two foreground slots.
    crate::format_task::submit(CtrlReq::ExpandChecked { response: send, format, untimed: false, client: None }, app, guard);
    let pending = Pending { name, generation, context: Some(context), result, ticket, _owner: owner };
    if let Some(cc) = app.control_clients.get_mut(&id) { cc.subscription_state.pending = Some(pending); }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn cancellation_does_not_refund_a_still_owned_background_job() {
        let first = Ticket::new().unwrap();
        let worker = first.clone();
        let second = Ticket::new().unwrap();
        assert!(Ticket::new().is_none());
        first.cancel();
        drop(first);
        assert!(worker.cancelled());
        assert!(Ticket::new().is_none(), "cancel refunded a live native call");
        drop(worker);
        assert!(Ticket::new().is_some());
        drop(second);
    }
}
pub fn finish(app: &mut AppState, id: u64) {
    let Some(cc) = app.control_clients.get_mut(&id) else { return; };
    let Some(mut pending) = cc.subscription_state.pending.take() else { return; };
    if cc.notification_tx.closed() || pending.generation != cc.subscription_state.generation
        || !cc.subscriptions.contains_key(&pending.name) || !pending.context.as_ref().is_some_and(|c| c.valid(app)) { return; }
    let value = match pending.result.try_recv() {
        Ok(Ok(value)) => value,
        Err(mpsc::TryRecvError::Empty) => {
            app.control_clients.get_mut(&id).unwrap().subscription_state.pending = Some(pending); return;
        }
        Ok(Err(error)) if matches!(error.reason, "busy" | "job-timeout" | "closed" | "target-changed") => return,
        _ => { app.control_clients[&id].notification_tx.close(); return; }
    };
    let unchanged_context = app.control_clients[&id].subscription_state.contexts.get(&pending.name).is_some_and(|c| c.valid(app));
    let cc = app.control_clients.get_mut(&id).unwrap();
    if value.capacity() > crate::control_dynamic::VALUE { cc.notification_tx.close(); return; }
    if cc.subscription_values.get(&pending.name) == Some(&value)
        && unchanged_context { return; }
    let context = pending.context.take().unwrap();
    let notif = ControlNotification::SubscriptionChanged { name: std::mem::take(&mut pending.name),
        session_id: context.session, window_id: context.window, window_index: context.index, pane_id: context.pane.id, value };
    if cc.notification_tx.try_send(&notif).is_err() { return; }
    if let ControlNotification::SubscriptionChanged { name, value, .. } = notif {
        // The source Hold still owns the transferred result allocation while it
        // moves into the prepaid retained state. Only an accepted send commits.
        cc.subscription_state.contexts.insert(name.clone(), context);
        crate::control_dynamic::cache(cc, name, value);
    }
}
