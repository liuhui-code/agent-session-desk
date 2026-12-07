// ASD original MIT. Main-loop native binding/capture, no socket I/O or input.
use crate::reply_flow::Permit;
use crate::reply_payload::Sender;
use crate::transport_bind;
pub use crate::transport_encode_work::request;
use crate::transport_encode_work::Step;
use crate::transport_memory::{global, Lease};
use crate::transport_scope::{Scope, Seed};
use crate::transport_view::Metadata;
use crate::types::{AppState, CtrlReq};
use crate::wire_record::Error;
use std::sync::{
    atomic::{AtomicBool, AtomicU64, Ordering},
    mpsc, Arc, Mutex, OnceLock,
};
use std::time::Instant;

pub fn enter_request() -> Option<Permit> {
    crate::input_admission::ordinary()
}
fn error(reason: &'static str) -> Error {
    Error::new("endpoint-bind", reason, 0, 0)
}
pub struct Client {
    pub(crate) self_weak: std::sync::Weak<Self>,
    pub(crate) resize: Mutex<Option<Box<crate::native_resize_plan::Plan>>>,
    pub(crate) lines: Mutex<crate::transport_view::line::State>,
    pub(crate) acknowledged: AtomicU64,
    pub watch: Option<Arc<crate::transport_view_notify::Watch>>,
    pub(crate) id: u64,
    pub(crate) closed: AtomicBool,
    session: String,
    pub(crate) pane: u64,
    cols: u16,
    rows: u16,
    seed: Seed,
    scope: OnceLock<Scope>,
    pub features: crate::transport_capability::Features,
    pub(crate) encoder: Arc<crate::transport_encode_runtime::Encoder>,
    _permit: Permit,
    _memory: Lease,
}
impl Client {
    pub fn acknowledge(&self, seq: u64) {
        self.acknowledged.store(seq, Ordering::Release);
    }
    pub fn check_binding(&self) -> [u8; 16] {
        self.seed.binding.bytes()
    }
    pub fn resize_viewport(
        &self,
        app: &mut AppState,
        v: crate::transport_input::Viewport,
    ) -> Result<crate::transport_viewport::Applied, Error> {
        self.resize_viewport_until(app, v, Instant::now() + std::time::Duration::from_secs(3))
    }
    pub(crate) fn resize_viewport_until(&self, app: &mut AppState, v: crate::transport_input::Viewport,
        until: Instant) -> Result<crate::transport_viewport::Applied, Error> {
        crate::transport_viewport::apply(self, self.id, app, v, until)
    }
    pub fn check_input(&self, app: &AppState) -> Result<Scope, Error> {
        if self.closed.load(Ordering::Acquire) {
            return Err(error("closed"));
        }
        let scope = *self.scope.get().ok_or_else(|| error("not-bound"))?;
        crate::transport_native_scope::check(
            app,
            &self.session,
            self.pane,
            self.seed.binding,
            scope,
        )?;
        let p = app.windows.get(app.active_idx)
            .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
            .ok_or_else(|| error("target-missing"))?;
        if p.writer.resize_failed() { return Err(error("native-resize-uncertain")); }
        Ok(scope)
    }
    pub fn subscribe_events(
        &self,
        app: &mut AppState,
        shared: &Arc<crate::transport_endpoint_state::Shared>,
    ) -> Result<bool, Error> {
        if self.closed.load(Ordering::Acquire) {
            return Err(error("closed"));
        }
        let scope = *self.scope.get().ok_or_else(|| error("not-bound"))?;
        crate::transport_native_scope::check(
            app,
            &self.session,
            self.pane,
            self.seed.binding,
            scope,
        )?;
        shared.transition(|_| Ok(()))?;
        if app.set_clipboard == "off" {
            return Ok(false);
        }
        let p = app
            .windows
            .get_mut(app.active_idx)
            .and_then(|w| crate::tree::active_pane_mut(&mut w.root, &w.active_path))
            .ok_or_else(|| error("target-mismatch"))?;
        let source = p.writer.transport_event_source(scope, true)?;
        source.subscribe(shared)?;
        let observer: Arc<dyn vt100::ClipboardObserver> = source;
        p.live_parser()
            .lock()
            .map_err(|_| error("target-mismatch"))?
            .set_clipboard_observer(Some(observer));
        Ok(true)
    }
    pub fn new(
        id: u64,
        r: transport_bind::Request<'_>,
        permit: &mut Option<Permit>,
        encoder: Arc<crate::transport_encode_runtime::Encoder>,
    ) -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>() + r.session.len())
            .ok_or_else(|| error("resource-limit"))?;
        let seed = Seed::fresh()?; // OS entropy is on the connection worker.
        let watch = if r.features.0 & crate::transport_view_notify::FEATURE != 0 {
            Some(crate::transport_view_notify::Watch::new(r.pane)?)
        } else { None };
        let permit = permit.take().ok_or_else(|| error("closed"))?;
        Ok(Arc::new_cyclic(|weak| Self {
            self_weak: weak.clone(),
            resize: Mutex::new(None),
            lines: Mutex::new(Default::default()),
            acknowledged: AtomicU64::new(0),
            watch,
            id,
            closed: AtomicBool::new(false),
            session: r.session.to_owned(),
            pane: r.pane,
            cols: r.cols,
            rows: r.rows,
            seed,
            scope: OnceLock::new(),
            features: r.features,
            encoder,
            _permit: permit,
            _memory: memory,
        }))
    }
    pub fn bound_request(
        &self,
        id: u64,
        features: crate::transport_capability::Features,
        meta: Metadata,
    ) -> transport_bind::Request<'_> {
        transport_bind::Request {
            id,
            features,
            session: &self.session,
            pane: self.pane,
            cols: meta.cols,
            rows: meta.rows,
        }
    }
    pub fn close(self: &Arc<Self>, tx: &mpsc::Sender<CtrlReq>) {
        if !self.closed.swap(true, Ordering::AcqRel) {
            if let Some(watch) = &self.watch {
                watch.close();
            }
            self.encoder.cancel(self.id);
            crate::transport_main_deferred::cancel(self.id);
            self.resize.lock().unwrap().take();
            let _ = tx.send(CtrlReq::TransportEndpointClose(self.clone()));
        }
    }
    pub fn finish_close(&self, app: &mut AppState) {
        // An encoder may own this baseline. Main must never wait for it;
        // the original worker clears it after observing the closed flag.
        if let Ok(mut lines) = self.lines.try_lock() {
            lines.clear();
        }
        if let Some(watch) = &self.watch {
            let weak = Arc::downgrade(watch);
            for slot in &mut app.asd_view_watches {
                if slot.as_ref().is_some_and(|v| v.ptr_eq(&weak)) {
                    *slot = None;
                }
            }
        }
        if let Some(scope) = self.scope.get() {
            crate::event_rpc::unsubscribe(app, self.pane, scope.binding);
        }
        // A view close is not the legacy destroy-unattached operation.
        if app.session_name == self.session && app.reap_client(self.id) {
            if crate::native_resize_plan::Plan::core(app, |app| {
                if crate::resize_window::refresh_dynamic_window_sizes(app) {
                    crate::tree::resize_all_panes(app);
                }
            }).is_err() {
                app.status_message = Some(("Terminal geometry update unavailable".into(), Instant::now(), None));
            }
        }
    }
}
#[derive(Clone, Copy)]
pub struct Info {
    pub copy_stamp: Option<crate::transport_copy_authority::Stamp>,
    pub scope: Scope,
    pub meta: Metadata,
    pub epoch: u64,
    pub seq: u64,
}
pub struct Cell {
    value: OnceLock<Result<Info, Error>>,
    _memory: Lease,
}
impl Cell {
    pub(crate) fn new() -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            value: OnceLock::new(),
            _memory: memory,
        }))
    }
    pub fn get(&self) -> Result<Info, Error> {
        self.value
            .get()
            .cloned()
            .unwrap_or_else(|| Err(error("capture-missing")))
    }
}
pub struct Request {
    pub update: bool,
    pub(crate) client: Arc<Client>,
    pub(crate) first: bool,
    pub(crate) initialized: bool,
    pub(crate) epoch: u64,
    pub(crate) seq: u64,
    pub(crate) prior: Option<Metadata>,
    pub(crate) response: Sender,
    pub(crate) info: Arc<Cell>,
    pub(crate) until: Instant,
    pub(crate) _permit: Option<Permit>,
    pub(crate) _memory: Lease,
    pub(crate) _wake: crate::transport_endpoint_state::WakeOnDrop,
    pub(crate) step: Step,
}
fn capture(
    app: &mut AppState,
    r: &mut Request,
) -> Result<(crate::transport_capture::Captured, Info), Error> {
    if Instant::now() >= r.until {
        return Err(if r.client.resize.lock().unwrap().is_some() {
            Error::new("viewport", "native-uncertain", 0, 0)
        } else { error("capture-expired") });
    }
    let c = &r.client;
    // Never resize or capture a different active pane by accident. General
    // off-focus/copy-state projection is a separate endpoint prerequisite.
    if app.session_name != c.session
        || app
            .windows
            .get(app.active_idx)
            .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
            .map(|p| p.id as u64)
            != Some(c.pane)
    {
        return Err(error("target-mismatch"));
    }
    if r.first && !r.initialized {
        if c.scope.get().is_some() {
            return Err(error("already-bound"));
        }
        crate::transport_viewport::bind(c, c.id, app, c.cols, c.rows, r.until)?;
        r.initialized = true;
    }
    if !r.first {
        let scope = *c.scope.get().ok_or_else(|| error("not-bound"))?;
        crate::transport_native_scope::check(app, &c.session, c.pane, c.seed.binding, scope)?;
    }
    let captured = crate::transport_capture::capture(app, c.pane)?;
    if let Some(watch) = &c.watch {
        if r.first {
            crate::transport_view_notify::register(app, watch)?;
        }
    }
    let key = |m: Metadata| (m.cols, m.rows, m.alternate, m.copy, m.offset);
    let epoch = if r.prior.is_some_and(|m| key(m) != key(captured.meta)) {
        r.epoch
            .checked_add(1)
            .ok_or_else(|| error("sequence-exhausted"))?
    } else {
        r.epoch
    };
    let scope = if r.first {
        crate::transport_native_scope::establish(app, &c.session, c.pane, c.seed)?
    } else {
        *c.scope.get().ok_or_else(|| error("not-bound"))?
    };
    crate::transport_native_scope::check(app, &c.session, c.pane, c.seed.binding, scope)?;
    let info = Info {
        copy_stamp: app.asd_copy_authority.stamp(),
        scope,
        meta: captured.meta,
        epoch,
        seq: r.seq,
    };
    if r.first {
        c.scope.set(scope).map_err(|_| error("already-bound"))?;
    }
    Ok((captured, info))
}
pub fn handle(app: &mut AppState, mut r: Box<Request>) -> bool {
    if r.response.closed() || r.client.closed.load(Ordering::Acquire) {
        return false;
    }
    let changed = r.first && matches!(r.step, Step::Capture);
    let result = match std::mem::replace(&mut r.step, Step::Capture) {
        Step::Capture => match capture(app, &mut r) {
            Ok((captured, info)) => {
                match crate::transport_encode_work::enqueue(r, captured, info) {
                    Ok(()) => return changed,
                    Err((original, e)) => {
                        r = original;
                        Err(e)
                    }
                }
            }
            Err(e) if e.phase == "view-capture" && e.reason == "parser-busy"
                || e.phase == "viewport" && e.reason == "native-pending" => {
                match crate::transport_main_deferred::capture(r) {
                    Ok(()) => return false,
                    Err(original) => { r = original; Err(error("resource-limit")) }
                }
            }
            Err(e) => Err(e),
        },
        Step::Publish(captured, info, result) => (|| {
            if Instant::now() >= r.until {
                return Err(crate::transport_endpoint_state::error("producer-timeout"));
            }
            if r.client.check_input(app)? != info.scope
                || !app.client_registry.contains_key(&r.client.id)
            {
                return Err(error("target-mismatch"));
            }
            let shared = result?;
            if let Some(watch) = &r.client.watch {
                watch.captured(captured.observed, &captured.status, captured.prompt);
            }
            Ok((info, shared))
        })(),
        Step::Encode(..) => Err(error("producer-order")),
    };
    match result {
        Ok((info, shared)) => {
            let _ = r.info.value.set(Ok(info));
            let _ = r.response.send_shared(shared);
        }
        Err(e) => {
            let _ = r.info.value.set(Err(e));
            let _ = r.response.send("ASD-ENDPOINT-ERROR".into());
        }
    }
    changed && app.client_registry.contains_key(&r.client.id)
}
