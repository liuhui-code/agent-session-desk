// ASD original MIT. Main-loop native binding/capture, no socket I/O or input.
use crate::reply_flow::Permit;
use crate::reply_payload::{self, Allowance, Receiver, Sender};
use crate::transport_bind;
use crate::transport_memory::{global, Lease};
use crate::transport_scope::{Scope, Seed};
use crate::transport_view::Metadata;
use crate::types::{AppState, CtrlReq};
use crate::wire_record::Error;
use std::sync::{
    atomic::{AtomicBool, AtomicU64, Ordering},
    mpsc, Arc, Mutex, OnceLock,
};
use std::time::{Duration, Instant};

pub fn enter_request() -> Option<Permit> {
    crate::input_admission::ordinary()
}
fn error(reason: &'static str) -> Error {
    Error::new("endpoint-bind", reason, 0, 0)
}
pub struct Client {
    lines: Mutex<crate::transport_view::line::State>,
    acknowledged: AtomicU64,
    pub watch: Option<Arc<crate::transport_view_notify::Watch>>,
    id: u64,
    closed: AtomicBool,
    session: String,
    pane: u64,
    cols: u16,
    rows: u16,
    seed: Seed,
    scope: OnceLock<Scope>,
    pub features: crate::transport_capability::Features,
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
        crate::transport_viewport::apply(self, self.id, app, v)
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
    ) -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>() + r.session.len())
            .ok_or_else(|| error("resource-limit"))?;
        let seed = Seed::fresh()?; // OS entropy is on the connection worker.
        Ok(Arc::new(Self {
            lines: Mutex::new(Default::default()),
            acknowledged: AtomicU64::new(0),
            watch: if r.features.0 & crate::transport_view_notify::FEATURE != 0 {
                Some(crate::transport_view_notify::Watch::new(r.pane)?)
            } else {
                None
            },
            id,
            closed: AtomicBool::new(false),
            session: r.session.to_owned(),
            pane: r.pane,
            cols: r.cols,
            rows: r.rows,
            seed,
            scope: OnceLock::new(),
            features: r.features,
            _permit: permit.take().ok_or_else(|| error("closed"))?,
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
            let _ = tx.send(CtrlReq::TransportEndpointClose(self.clone()));
        }
    }
    pub fn finish_close(&self, app: &mut AppState) {
        self.lines.lock().unwrap().clear();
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
        if app.session_name == self.session
            && app.reap_client(self.id)
            && crate::resize_window::refresh_dynamic_window_sizes(app)
        {
            crate::tree::resize_all_panes(app);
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
    fn new() -> Result<Arc<Self>, Error> {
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
    client: Arc<Client>,
    first: bool,
    epoch: u64,
    seq: u64,
    prior: Option<Metadata>,
    response: Sender,
    info: Arc<Cell>,
    until: Instant,
    _permit: Permit,
    _memory: Lease,
    _wake: crate::transport_endpoint_state::WakeOnDrop,
}
pub fn request(
    client: &Arc<Client>,
    first: bool,
    epoch: u64,
    seq: u64,
    prior: Option<Metadata>,
    allowance: Allowance,
    wake: Option<Arc<crate::transport_endpoint_state::Notify>>,
) -> Result<(Request, Receiver, Arc<Cell>), Error> {
    if client.closed.load(Ordering::Acquire) || epoch == 0 || seq == 0 {
        return Err(error("closed"));
    }
    let permit = enter_request().ok_or_else(|| error("resource-limit"))?;
    let memory = global()
        .take(
            std::mem::size_of::<Request>()
                + if client.features.0 & 32 != 0 {
                    3 * std::mem::size_of::<crate::transport_view::line::Index>() + 2048
                } else {
                    0
                },
        )
        .ok_or_else(|| error("resource-limit"))?;
    let info = Cell::new()?;
    let (response, receiver) = reply_payload::channel(allowance, None)
        .ok_or_else(|| error("resource-limit"))?;
    Ok((
        Request {
            update: false,
            client: client.clone(),
            first,
            epoch,
            seq,
            prior,
            response,
            info: info.clone(),
            until: Instant::now() + Duration::from_secs(3),
            _permit: permit,
            _memory: memory,
            _wake: crate::transport_endpoint_state::WakeOnDrop(wake),
        },
        receiver,
        info,
    ))
}
pub fn handle(app: &mut AppState, r: Request) -> bool {
    if r.response.closed() || r.client.closed.load(Ordering::Acquire) {
        return false;
    }
    let result = (|| {
        if Instant::now() >= r.until {
            return Err(error("capture-expired"));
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
        if r.first {
            if c.scope.get().is_some() {
                return Err(error("already-bound"));
            }
            app.register_client_with_pid(c.id, false, None);
            app.client_sizes.insert(c.id, (c.cols, c.rows));
            app.latest_client_id = Some(c.id);
            app.latest_size_client_id = Some(c.id);
            app.client_area = ratatui::layout::Rect::new(0, 0, c.cols, c.rows);
            if let Some(info) = app.client_registry.get_mut(&c.id) {
                info.width = c.cols;
                info.height = c.rows;
                info.last_activity = Instant::now();
            }
            crate::resize_window::refresh_dynamic_window_sizes(app);
            crate::tree::resize_all_panes(app);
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
        let view = captured.view(
            scope.binding.bytes(),
            scope.backend.bytes(),
            scope.pane.bytes(),
            epoch,
            r.seq,
        );
        let shared = if c.features.0 & 32 != 0 {
            let (full, index) = crate::transport_view::indexed(&view)?;
            c.lines.lock().unwrap().choose(
                &view,
                full,
                index,
                c.acknowledged.load(Ordering::Acquire),
                r.update,
            )?
        } else {
            crate::transport_view::encode(&view)?
                .into_shared()
                .map_err(|_| error("resource-limit"))?
        };
        if c.closed.load(Ordering::Acquire) {
            return Err(error("closed"));
        }
        let info = Info {
            copy_stamp: app.asd_copy_authority.stamp(),
            scope,
            meta: captured.meta,
            epoch,
            seq: r.seq,
        };
        if let Some(watch) = &c.watch {
            watch.captured(captured.observed, &captured.status, captured.prompt);
        }
        if r.first {
            c.scope.set(scope).map_err(|_| error("already-bound"))?;
        }
        Ok((info, shared))
    })();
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
    r.first && app.client_registry.contains_key(&r.client.id)
}
