// ASD original MIT. Main mutation handler; retained request owns every retry.
use super::*;
pub fn handle(app: &mut AppState, mut r: Box<Request>) {
    if r.input.viewport.is_none() && app.windows.get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
        .is_some_and(|p| p.id as u64 == r.client.pane && p.writer.resize_ticket().is_some()) {
        if Instant::now() >= r.until {
            deliver(&r.response, &r.shared, Submission::Rejected("expired"));
        } else if let Err(original) = crate::transport_main_deferred::input(r) {
            if let Some(shared) = original.shared.upgrade() { shared.finish(Some(error("resource-limit"))); }
        }
        return;
    }
    if !r.input.copy.is_some_and(|v| v.action.pointer()) {
        if let Some(shared) = r.shared.upgrade() {
            if shared.transition(|s| { s.copy_gesture.cancel(); Ok(()) }).is_err() { return; }
        }
    }
    if r.input.viewport.is_some() || r.input.copy.is_some() {
        let result = (|| {
            let shared = r.shared.upgrade().ok_or_else(|| error("closed"))?;
            shared.transition(|_| Ok(()))?;
            if Instant::now() >= r.until {
                if r.input.viewport.is_some() && r.client.resize.lock().unwrap().is_some() {
                    return Err(Error::new("viewport", "native-uncertain", 0, 0));
                }
                return Ok(Submission::Rejected("expired"));
            }
            if shared.transition(|s| Ok(s.gestures.is_open()))? {
                return Ok(Submission::Rejected("mode-refused"));
            }
            if let Some(viewport) = r.input.viewport {
                return r
                    .client
                    .resize_viewport_until(app, viewport, r.until)
                    .map(|value| Submission::Applied(StateApplied::Viewport(value)));
            }
            match crate::transport_copy::apply(
                &r.client,
                app,
                r.input.copy.ok_or_else(|| error("operation"))?,
                &r.input.text,
                &shared,
                r.input.request,
                r.copy_release.take(),
            )? {
                Ok(value) => Ok(Submission::Applied(StateApplied::Copy(value))),
                Err(reason) => Ok(Submission::Rejected(reason)),
            }
        })();
        if result.as_ref().is_err_and(|e| e.phase == "viewport" && e.reason == "native-pending") {
            match crate::transport_main_deferred::input(r) {
                Ok(()) => return,
                Err(original) => { r = original; }
            }
            if let Some(shared) = r.shared.upgrade() { shared.finish(Some(error("resource-limit"))); }
            return;
        }
        match result {
            Ok(value) => {
                deliver(&r.response, &r.shared, value);
            }
            Err(e) => {
                if let Some(shared) = r.shared.upgrade() {
                    shared.finish(Some(e));
                }
            }
        }
        return;
    }
    let phase = prepare(app, &mut r);
    let response = r.response.clone();
    let owner = r.shared.clone();
    let result = match phase {
        Ok(StartPhase::Query(ticket)) => {
            deliver(&response, &owner, Submission::Preparing(r, ticket));
            return;
        }
        Ok(StartPhase::ReleaseQuery) => {
            deliver(&response, &owner, Submission::PreparingRelease(r));
            return;
        }
        Ok(StartPhase::Rejected(reason)) => Ok(Submission::Rejected(reason)),
        Ok(StartPhase::Ready(snapshot)) => perform(app, &mut r, snapshot),
        Err(e) => Err(e),
    };
    match result {
        Ok(value) => {
            deliver(&response, &owner, value);
        }
        Err(e) => {
            if let Some(shared) = r.shared.upgrade() {
                shared.finish(Some(e));
            }
        }
    }
}
