// ASD original MIT. Bounded CONTROL state; parser/format jobs are separate owners.
use crate::types::{AppState, ControlClient, ControlNotification};
use std::sync::atomic::{AtomicUsize, Ordering};
use std::time::{Duration, Instant};
static TURN: AtomicUsize = AtomicUsize::new(0);
pub const BYTES: usize = 2 * 1024 * 1024;
pub const SUBSCRIPTIONS: usize = 64;
pub const KEYS: usize = 256;
pub const FORMAT: usize = 4096;
pub const VALUE: usize = 8192;
pub const PANES: usize = 256;
pub fn subscribe(cc: &mut ControlClient, name: String, target: String, format: String) -> bool {
    if name.capacity() > KEYS
        || target.capacity() > 1024
        || format.capacity() > FORMAT
        || (!cc.subscriptions.contains_key(&name) && cc.subscriptions.len() >= SUBSCRIPTIONS)
    {
        cc.notification_tx.close();
        return false;
    }
    cc.subscription_values.remove(&name);
    cc.subscription_last_check.remove(&name);
    cc.subscriptions.insert(name, (target, format));
    true
}
pub fn window(cc: &mut ControlClient, id: usize, size: (u16, u16)) -> bool {
    if !cc.window_sizes.contains_key(&id) && cc.window_sizes.len() >= PANES {
        cc.notification_tx.close();
        return false;
    }
    cc.window_sizes.insert(id, size);
    true
}
pub fn pause_entry(cc: &mut ControlClient, id: usize, now: Instant) -> Option<&mut Instant> {
    if !cc.pane_last_output.contains_key(&id) && cc.pane_last_output.len() >= PANES {
        cc.notification_tx.close();
        return None;
    }
    Some(cc.pane_last_output.entry(id).or_insert(now))
}
pub fn cache(cc: &mut ControlClient, name: String, value: String) -> bool {
    if name.capacity() > KEYS || value.capacity() > VALUE || !cc.subscriptions.contains_key(&name) {
        cc.notification_tx.close();
        return false;
    }
    cc.subscription_values.insert(name, value);
    true
}
pub fn poll(app: &mut AppState) {
    poll_at(app, Instant::now());
}
pub(crate) fn poll_at(app: &mut AppState, now: Instant) {
    // At most four admitted clients, one due subscription per client/turn.
    // Retained maps and this single working value are prepaid by the original
    // CONTROL owner. No whole-map name/format/result/notification clone graphs.
    let started = Instant::now();
    let mut ids: [Option<u64>; 4] = {
        let mut ids = [None; 4];
        for (slot, id) in ids.iter_mut().zip(app.control_clients.keys()) {
            *slot = Some(*id);
        }
        ids
    };
    ids.rotate_left(TURN.fetch_add(1, Ordering::Relaxed) % 4);
    for (turn, id) in ids.into_iter().flatten().enumerate() {
        if turn != 0 && started.elapsed() >= Duration::from_millis(2) {
            break;
        }
        let next = app.control_clients.get_mut(&id).and_then(|cc| {
            if cc.notification_tx.closed() {
                return None;
            }
            let count = cc.subscriptions.len();
            if count == 0 {
                return None;
            }
            let offset = cc.notification_tx.subscription_offset(count);
            let (name, (_, format)) = cc
                .subscriptions
                .iter()
                .cycle()
                .skip(offset)
                .take(count)
                .find(|(name, _)| {
                    cc.subscription_last_check
                        .get(*name)
                        .is_none_or(|at| now.duration_since(*at) >= Duration::from_secs(1))
                })?;
            let pair = (name.clone(), format.clone());
            cc.subscription_last_check.insert(name.clone(), now);
            Some(pair)
        });
        let Some((name, format)) = next else {
            continue;
        };
        let budget = match crate::format_budget::Scope::enter() {
            Ok(scope) => scope,
            Err(_) => {
                if let Some(cc) = app.control_clients.get(&id) { cc.notification_tx.close(); }
                continue;
            }
        };
        let value = crate::format::expand_format(&format, app);
        let value = match budget.finish(value) {
            Ok(value) => value,
            // A busy pane is not a changed value or a broken subscription.
            // Keep the last observation and original bounded poll cadence.
            Err(error) if error.reason == "busy" => continue,
            Err(_) => {
                if let Some(cc) = app.control_clients.get(&id) { cc.notification_tx.close(); }
                continue;
            }
        };
        let Some(win) = app.windows.get(app.active_idx) else {
            continue;
        };
        let notif = ControlNotification::SubscriptionChanged {
            name,
            session_id: app.session_id,
            window_id: win.id,
            window_index: app.active_idx,
            pane_id: crate::tree::get_active_pane_id(&win.root, &win.active_path).unwrap_or(0),
            value,
        };
        if let ControlNotification::SubscriptionChanged { name, value, .. } = &notif {
            let Some(cc) = app.control_clients.get(&id) else {
                continue;
            };
            if value.capacity() > VALUE {
                cc.notification_tx.close();
                continue;
            }
            if cc.subscription_values.get(name) == Some(value) {
                continue;
            }
            if cc.notification_tx.try_send(&notif).is_err() {
                continue;
            }
        }
        if let ControlNotification::SubscriptionChanged { name, value, .. } = notif {
            if let Some(cc) = app.control_clients.get_mut(&id) {
                cache(cc, name, value);
            }
        }
    }
}
