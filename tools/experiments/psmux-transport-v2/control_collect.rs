// ASD original MIT. Bound/charge the original legacy PTY batch before copying.
// This preserves its upstream lossy UTF-8/ring semantics; it is NOT the v2
// screen baseline or a reliable byte-stream protocol.
use crate::snapshot_memory::Budget;
use crate::types::AppState;

pub struct Batch {
    pub values: Vec<(usize, String)>,
    _memory: Budget,
}
pub fn collect(app: &AppState) -> Batch {
    let mut batch = Batch {
        values: Vec::new(),
        _memory: Budget::new(),
    };
    let mut refused = false;
    for window in &app.windows {
        crate::tree::for_each_pane(&window.root, &mut |pane| {
            if refused {
                return;
            }
            // The producer keeps ownership during a native/parser burst. Deferring
            // this ring is safe; waiting on its mutex on Main is not required.
            let Ok(mut ring) = pane.output_ring.try_lock() else {
                return;
            };
            if ring.is_empty() {
                return;
            }
            // raw Vec plus worst-case lossy UTF-8 String. This conservative payment
            // is made before either allocation/drain and retained for the whole batch.
            let Some(bytes) = ring.len().checked_mul(4) else {
                refused = true;
                return;
            };
            if batch._memory.storage(bytes).is_err() {
                refused = true;
                return;
            }
            let mut raw = Vec::new();
            let mut data = String::new();
            if raw.try_reserve_exact(ring.len()).is_err()
                || data.try_reserve_exact(ring.len() * 3).is_err()
            {
                refused = true;
                return;
            }
            raw.extend(ring.drain(..));
            for chunk in raw.utf8_chunks() {
                data.push_str(chunk.valid());
                if !chunk.invalid().is_empty() {
                    data.push('\u{fffd}');
                }
            }
            if batch
                ._memory
                .push(&mut batch.values, (pane.id, data))
                .is_err()
            {
                refused = true
            }
        });
    }
    if refused {
        // Already-drained partial batches cannot become a pretend-complete stream.
        // Close only legacy CONTROL clients; the pane and v2 observers survive.
        for client in app.control_clients.values() {
            client.notification_tx.close()
        }
        batch.values.clear();
    }
    batch
}
