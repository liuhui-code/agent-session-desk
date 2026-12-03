// ASD original implementation, MIT. No upstream terminal implementation copied.
use crate::transport_memory::SharedText;
use serde::Deserialize;
use std::borrow::Cow;
use std::collections::VecDeque;
use std::sync::atomic::{AtomicU64, AtomicUsize, Ordering};
use std::sync::{Arc, LazyLock, Mutex, Weak};

const MAX_ENTRIES: usize = 4;
const MAX_BYTES: usize = 8 * 1024 * 1024;
static HITS: AtomicU64 = AtomicU64::new(0);
static BUILDS: AtomicU64 = AtomicU64::new(0);
static SUPPRESSED: AtomicU64 = AtomicU64::new(0);
static CLIENTS: AtomicUsize = AtomicUsize::new(0);
static ROWS: LazyLock<Mutex<Rows>> = LazyLock::new(|| Mutex::new(Rows::default()));

#[derive(Clone)]
pub struct Key {
    parser: Weak<Mutex<vt100::Parser>>,
    revision: u64,
    rows: u16,
    cols: u16,
}
impl Key {
    pub fn new(parser: &Arc<Mutex<vt100::Parser>>, revision: u64, rows: u16, cols: u16) -> Self {
        Self {
            parser: Arc::downgrade(parser),
            revision,
            rows,
            cols,
        }
    }
    fn matches(&self, other: &Self) -> bool {
        self.revision != u64::MAX
            && self.revision == other.revision
            && self.rows == other.rows
            && self.cols == other.cols
            && self.parser.ptr_eq(&other.parser)
            && self.parser.strong_count() != 0
    }
}
#[derive(Default)]
struct Rows {
    entries: VecDeque<(Key, SharedText)>,
    bytes: usize,
}
impl Rows {
    fn get(&self, key: &Key) -> Option<SharedText> {
        self.entries
            .iter()
            .find(|(k, _)| k.matches(key))
            .map(|(_, s)| Arc::clone(s))
    }
    fn put(&mut self, key: Key, text: &str) {
        if text.len() > MAX_BYTES / MAX_ENTRIES || key.revision == u64::MAX {
            return;
        }
        self.entries.retain(|(k, s)| {
            let keep = !k.parser.ptr_eq(&key.parser) && k.parser.strong_count() != 0;
            if !keep {
                self.bytes -= s.len();
            }
            keep
        });
        while self.entries.len() >= MAX_ENTRIES || self.bytes + text.len() > MAX_BYTES {
            if let Some((_, text)) = self.entries.pop_front() {
                self.bytes -= text.len();
            } else {
                break;
            }
        }
        if let Some(text) = crate::transport_memory::copy(text) {
            self.bytes += text.len();
            self.entries.push_back((key, text));
        }
    }
}
pub fn rows(key: &Key) -> Option<SharedText> {
    let value = ROWS.lock().ok().and_then(|cache| cache.get(key));
    if value.is_some() {
        HITS.fetch_add(1, Ordering::Relaxed);
    } else {
        BUILDS.fetch_add(1, Ordering::Relaxed);
    }
    value
}
pub fn remember(key: Key, text: &str) {
    if let Ok(mut rows) = ROWS.lock() {
        if CLIENTS.load(Ordering::Acquire) != 0 {
            rows.put(key, text);
        }
    }
}

pub fn attached() {
    CLIENTS.fetch_add(1, Ordering::AcqRel);
}
pub fn detached() {
    if CLIENTS.fetch_update(Ordering::AcqRel, Ordering::Acquire, |n| n.checked_sub(1)) == Ok(1) {
        if let Ok(mut rows) = ROWS.lock() {
            if CLIENTS.load(Ordering::Acquire) == 0 {
                *rows = Rows::default();
            }
        }
    }
}

// Exactly the root fields consumed by ASD, in addition to the full layout.
// In-memory equality is deliberate: never trust a content hash as authority.
#[derive(Deserialize)]
struct Observed<'a> {
    #[serde(borrow)]
    session_name: Cow<'a, str>,
    #[serde(borrow)]
    status_message: Option<Cow<'a, str>>,
    status_label: Option<i64>,
    status_cursor: Option<i64>,
    #[serde(borrow)]
    clipboard_osc52: Option<Cow<'a, str>>,
}
pub fn signature(metadata: &str, layout: &str) -> Option<SharedText> {
    let observed: Observed<'_> = serde_json::from_str(metadata).ok()?;
    if observed
        .clipboard_osc52
        .as_ref()
        .is_some_and(|v| !v.is_empty())
    {
        return None;
    }
    let status = serde_json::to_string(&(
        observed.session_name,
        observed.status_message,
        observed.status_label,
        observed.status_cursor,
    ))
    .ok()?;
    crate::transport_memory::join(&[layout, "\0", &status])
}
#[derive(Default)]
pub struct PushFilter {
    last: Option<SharedText>,
}
impl PushFilter {
    pub fn accept(&mut self, signature: Option<&SharedText>) -> bool {
        let Some(signature) = signature else {
            return true;
        };
        if self.last.as_ref().is_some_and(|old| old == signature) {
            SUPPRESSED.fetch_add(1, Ordering::Relaxed);
            return false;
        }
        self.last = Some(Arc::clone(signature));
        true
    }
}

// Read-only, bounded structural diagnostics; no text, hashes or endpoints.
pub fn stats() -> String {
    let bytes = ROWS.lock().map(|r| r.bytes).unwrap_or(0);
    format!(
        "ASD-VIEW-WORK 1 rows-builds={} rows-hits={} push-suppressed={} cached-bytes={} view-clients={}",
        BUILDS.load(Ordering::Relaxed),
        HITS.load(Ordering::Relaxed),
        SUPPRESSED.load(Ordering::Relaxed),
        bytes,
        CLIENTS.load(Ordering::Acquire)
    )
}

#[cfg(test)]
#[path = "view_work_tests.rs"]
mod tests;
