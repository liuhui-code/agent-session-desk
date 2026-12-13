// ASD original MIT. One replaceable invalidation descriptor per connection.
// No rows, terminal text, timers, worker threads or unbounded registry.
use crate::transport_copy_authority::Stamp;
use crate::transport_endpoint_state::{error, Phase, Shared};
use crate::transport_memory::{global, Lease};
use crate::types::AppState;
use crate::wire_record::Error;
use std::sync::atomic::{AtomicU64, Ordering};
use std::sync::{Arc, Mutex, Weak};
use std::time::Instant;

pub const FEATURE: u16 = 4096;
const MAX_STATUS: usize = 65536;
static CHANGES: AtomicU64 = AtomicU64::new(0);
static CAPTURES: AtomicU64 = AtomicU64::new(0);
static NOTICES: AtomicU64 = AtomicU64::new(0);
static BYTES: AtomicU64 = AtomicU64::new(0);
pub fn stats() -> (u64, u64, u64, u64) {
    (
        CHANGES.load(Ordering::Relaxed),
        CAPTURES.load(Ordering::Relaxed),
        NOTICES.load(Ordering::Relaxed),
        BYTES.load(Ordering::Relaxed),
    )
}
pub struct Key {
    program: Option<[u64;9]>,
    parser: Weak<Mutex<vt100::Parser>>,
    revision: u64,
    cols: u16,
    rows: u16,
    shape: u8,
    copy: bool,
    offset: u64,
    stamp: Option<Stamp>,
    squelch: Option<(Instant, bool)>,
}
impl Key {
    // Capture calls this with the revision obtained under the SAME parser
    // lock as Snapshot. Sampling after encoding could lose concurrent output.
    pub fn captured(
        parser: &Arc<Mutex<vt100::Parser>>,
        revision: u64,
        meta: crate::transport_view::Metadata,
        stamp: Option<Stamp>,
        squelch: Option<Instant>,
    ) -> Self {
        Self {
            program:None,
            parser: Arc::downgrade(parser),
            revision,
            cols: meta.cols,
            rows: meta.rows,
            shape: meta.cursor_shape,
            copy: meta.copy,
            offset: meta.offset,
            stamp,
            squelch: squelch.map(|at| (at, Instant::now() >= at)),
        }
    }
    pub fn with_program(mut self,mut p:Option<[u64;9]>,copy:bool)->Self {if let Some(v)=p.as_mut(){v[8]=0;if copy {v[0]=0;}}self.program=p;self}
    fn same(&self, b: &Self) -> bool {
        if self.program!=b.program {return false;}
        self.revision != u64::MAX
            && self.revision == b.revision
            && self.parser.ptr_eq(&b.parser)
            && self.parser.strong_count() != 0
            && (
                self.cols,
                self.rows,
                self.shape,
                self.copy,
                self.offset,
                self.stamp,
                self.squelch,
            ) == (
                b.cols, b.rows, b.shape, b.copy, b.offset, b.stamp, b.squelch,
            )
            && self.stamp.is_some()
    }
}
fn sample(app: &AppState, pane: u64) -> Result<Option<Key>, ()> {
    let Some(p) = app
        .windows
        .get(app.active_idx)
        .and_then(|w| crate::tree::active_pane(&w.root, &w.active_path))
    else {
        return Ok(None);
    };
    if p.id as u64 != pane {
        return Ok(None);
    }
    let parser = match p.term.try_lock() {
        Ok(parser) => parser,
        Err(std::sync::TryLockError::WouldBlock) => return Err(()),
        Err(std::sync::TryLockError::Poisoned(_)) => return Ok(None),
    };
    let copy = app.mode.in_copy() || p.copy_state.is_some();
    let program=Some(parser.program_observation().ok_or(())?);
    Ok(Some(Key {
        program:None,
        parser: Arc::downgrade(&p.term),
        revision: parser.view_revision(),
        cols: p.last_cols,
        rows: p.last_rows,
        shape: p.cursor_shape.load(Ordering::Acquire),
        copy,
        offset: if app.mode.in_copy() {
            app.copy_scroll_offset as u64
        } else {
            parser.screen().scrollback() as u64
        },
        stamp: app.asd_copy_authority.stamp(),
        squelch: p.squelch_until.map(|at| (at, Instant::now() >= at)),
    }.with_program(program,copy)))
}
struct State {
    key: Option<Key>,
    status: Box<[u8; MAX_STATUS]>,
    status_len: usize,
    prompt: Option<(usize, usize)>,
    dirty: bool,
    announced: bool,
    closed: bool,
    wake: Weak<Shared>,
}
pub struct Watch {
    pane: u64,
    state: Mutex<State>,
    _memory: Lease,
}
impl Watch {
    pub fn new(pane: u64) -> Result<Arc<Self>, Error> {
        // Includes the one AppState weak slot and Arc control-block overhead.
        let memory = global()
            .take(std::mem::size_of::<Self>() + 4 * std::mem::size_of::<usize>() + MAX_STATUS)
            .ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            pane,
            state: Mutex::new(State {
                key: None,
                status: Box::new([0; MAX_STATUS]),
                status_len: 0,
                prompt: None,
                dirty: false,
                announced: false,
                closed: false,
                wake: Weak::new(),
            }),
            _memory: memory,
        }))
    }
    pub fn attach(&self, shared: &Arc<Shared>) {
        self.state.lock().unwrap().wake = Arc::downgrade(shared);
    }
    pub fn captured(&self, key: Key, status: &str, prompt: Option<(usize, usize)>) {
        CAPTURES.fetch_add(1, Ordering::Relaxed);
        let mut s = self.state.lock().unwrap();
        s.key = Some(key);
        s.status[..status.len()].copy_from_slice(status.as_bytes());
        s.status_len = status.len();
        s.prompt = prompt;
        s.dirty = false;
        s.announced = false;
    }
    pub fn close(&self) {
        let mut s = self.state.lock().unwrap();
        s.closed = true;
        s.key = None;
        s.wake = Weak::new();
    }
    fn changed(&self, key: Option<Key>, parts: crate::transport_capture_meta::StatusParts<'_>) {
        let wake = {
            let mut s = self.state.lock().unwrap();
            if s.closed {
                return;
            }
            let len = parts.len();
            let prompt = if len <= MAX_STATUS {
                parts.cursor()
            } else {
                None
            };
            let status_same = len <= MAX_STATUS
                && s.status_len == len
                && s.prompt == prompt
                && s.status[..parts.label.len()] == *parts.label.as_bytes()
                && s.status[parts.label.len()..len] == *parts.input.as_bytes();
            if status_same
                && s.key
                    .as_ref()
                    .zip(key.as_ref())
                    .is_some_and(|(a, b)| a.same(b))
            {
                return;
            }
            s.key = key;
            if len <= MAX_STATUS && !status_same {
                s.status[..parts.label.len()].copy_from_slice(parts.label.as_bytes());
                s.status[parts.label.len()..len].copy_from_slice(parts.input.as_bytes());
                s.prompt = prompt;
            }
            s.status_len = len;
            s.dirty = true;
            CHANGES.fetch_add(1, Ordering::Relaxed);
            if s.announced {
                return;
            }
            s.wake.upgrade()
        };
        if let Some(shared) = wake {
            shared.wake.pulse();
        }
    }
    fn take(&self) -> bool {
        let mut s = self.state.lock().unwrap();
        if s.closed || !s.dirty || s.announced {
            return false;
        }
        s.announced = true;
        true
    }
}
pub fn register(app: &mut AppState, watch: &Arc<Watch>) -> Result<(), Error> {
    let slot = app
        .asd_view_watches
        .iter_mut()
        .find(|v| v.as_ref().and_then(Weak::upgrade).is_none())
        .ok_or_else(|| error("view-watch-limit"))?;
    *slot = Some(Arc::downgrade(watch));
    Ok(())
}
// Called by the existing Main dirty cycle, even when no legacy receiver exists.
// Frozen copy observes its visible parser, never the live parser behind it.
pub fn publish(app: &AppState) {
    for slot in &app.asd_view_watches {
        if let Some(watch) = slot.as_ref().and_then(Weak::upgrade) {
            // Busy is not missing identity, an invalid baseline or a new frame.
            // Main calls publish every turn; defer this replaceable observation
            // without holding Main or synthesizing a capture request.
            if let Ok(key) = sample(app, watch.pane) {
                watch.changed(key, crate::transport_capture_meta::status_parts(app));
            }
        }
    }
}
pub fn write(
    output: &mut crate::transport_endpoint_io::Output,
    shared: &Arc<Shared>,
    watch: Option<&Arc<Watch>>,
    binding: &str,
) -> Result<(), Error> {
    let Some(watch) = watch else {
        return Ok(());
    };
    let info = shared.transition(|s| {
        Ok(if matches!(s.phase, Phase::Idle) && watch.take() {
            Some(s.info)
        } else {
            None
        })
    })?;
    if let Some(info) = info {
        let notice = format!("{{\"schema\":1,\"type\":\"view_changed\",\"binding\":\"{}\",\"view_epoch\":{},\"seq\":{}}}",binding,info.epoch,info.seq);
        output.control(notice.as_bytes())?;
        BYTES.fetch_add(
            (notice.len() + crate::wire_record::HEADER_BYTES) as u64,
            Ordering::Relaxed,
        );
        NOTICES.fetch_add(1, Ordering::Relaxed);
    }
    Ok(())
}
