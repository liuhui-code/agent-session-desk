// Independently implemented for ASD; MIT. No iTerm2 source is reused.
use std::collections::HashMap;
use std::sync::{Arc, LazyLock, Mutex};

pub const CAPABILITIES: &str = "ASD-VIEW-CAPABILITIES 1 compact-v1 2097152";
pub const ACK: &str = "ASD-VIEW compact-v1 2097152";
pub const MAX_WIRE: usize = 2 * 1024 * 1024;
static MODES: LazyLock<Mutex<HashMap<u64, (bool, bool)>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));

// Lives exactly as long as the persistent writer, including setup failures.
pub struct Registration(u64);
impl Drop for Registration {
    fn drop(&mut self) {
        if let Ok(mut modes) = MODES.lock() {
            modes.remove(&self.0);
        }
    }
}
pub fn register(id: u64, compact: bool) -> Registration {
    if let Ok(mut modes) = MODES.lock() {
        modes.insert(id, (compact, !compact));
    }
    Registration(id)
}
pub fn is_compact(id: u64) -> bool {
    MODES
        .lock()
        .ok()
        .and_then(|m| m.get(&id).map(|v| v.0))
        .unwrap_or(false)
}
pub fn has_compact() -> bool {
    MODES
        .lock()
        .map(|m| m.values().any(|v| v.0))
        .unwrap_or(false)
}
pub fn has_legacy() -> bool {
    MODES
        .lock()
        .map(|m| m.values().any(|v| !v.0))
        .unwrap_or(true)
}

// Compact pushes start only after the initial explicit dump-state. This keeps
// a pending old geometry from racing the constructor's client-size command.
pub fn can_push(id: u64) -> bool {
    MODES
        .lock()
        .ok()
        .and_then(|m| m.get(&id).map(|v| v.1))
        .unwrap_or(false)
}
pub fn first_frame_ready(id: u64) {
    if let Ok(mut modes) = MODES.lock() {
        if let Some(state) = modes.get_mut(&id) {
            state.1 = true;
        }
    }
}

// Layouts are independently generated with/without legacy content. Only common
// metadata is reused. No full legacy JSON is parsed or stripped to make compact.
pub struct Frames {
    legacy: Option<Arc<str>>,
    compact: Option<Arc<str>>,
}
impl Frames {
    pub fn new(
        metadata: &str,
        primary_layout: &str,
        legacy_layout: Option<&str>,
        compact: bool,
    ) -> Self {
        if !compact {
            return Self {
                legacy: Some(Arc::from(metadata)),
                compact: None,
            };
        }
        let compact_frame = Self::compact(metadata);
        let legacy = legacy_layout.map(|layout| {
            let prefix = "{\"layout\":";
            let suffix = &metadata[prefix.len() + primary_layout.len()..];
            Arc::from(format!("{prefix}{layout}{suffix}"))
        });
        Self {
            legacy,
            compact: Some(compact_frame),
        }
    }
    fn compact(metadata: &str) -> Arc<str> {
        let mut frame = metadata.to_owned();
        if frame.pop() != Some('}') {
            return Arc::from("ASD-VIEW-ERROR invalid-frame");
        }
        frame.push_str(",\"asd_view\":\"compact-v1\"}");
        let wire_bytes = frame.len() + 1; // Writer appends one LF.
        if wire_bytes > MAX_WIRE {
            return Arc::from(format!(
                "ASD-VIEW-ERROR frame-limit {wire_bytes} {MAX_WIRE}"
            ));
        }
        Arc::from(frame)
    }
    // A connection that arrived during generation waits for its own dump-state;
    // it is never given another representation's frame as a fallback.
    pub fn for_client(&self, compact: bool) -> Option<Arc<str>> {
        if compact {
            self.compact.clone()
        } else {
            self.legacy.clone()
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn independently_generated_layouts_keep_metadata_and_share_frames() {
        let primary = "{\"content\":[],\"rows_v2\":[1],\"copy_mode\":true}";
        let legacy = "{\"content\":[2],\"rows_v2\":[1],\"copy_mode\":true}";
        let metadata = format!("{{\"layout\":{primary},\"session_name\":\"owned\"}}");
        let frames = Frames::new(&metadata, primary, Some(legacy), true);
        let compact = frames.for_client(true).unwrap();
        let again = frames.for_client(true).unwrap();
        assert!(Arc::ptr_eq(&compact, &again));
        assert!(compact.contains(primary));
        assert!(compact.contains("\"asd_view\":\"compact-v1\""));
        let full = frames.for_client(false).unwrap();
        assert_eq!(
            &*full,
            format!("{{\"layout\":{legacy},\"session_name\":\"owned\"}}")
        );
    }
    #[test]
    fn legacy_is_byte_identical_and_cannot_be_sent_as_compact() {
        let frames = Frames::new("{\"layout\":{}}", "{}", None, false);
        assert_eq!(&*frames.for_client(false).unwrap(), "{\"layout\":{}}");
        assert!(frames.for_client(true).is_none());
    }
    #[test]
    fn compact_wire_budget_includes_lf_and_rejects_instead_of_truncating() {
        let base = "{\"layout\":{},\"pad\":\"";
        let tag = ",\"asd_view\":\"compact-v1\"}";
        let payload = format!(
            "{}{}\"}}",
            base,
            "x".repeat(MAX_WIRE - base.len() - 1 - tag.len() - 1)
        );
        let accepted = Frames::new(&payload, "{}", None, true)
            .for_client(true)
            .unwrap();
        assert_eq!(accepted.len() + 1, MAX_WIRE);
        let larger = payload.replacen("\"pad\":\"", "\"pad\":\"x", 1);
        let rejected = Frames::new(&larger, "{}", None, true)
            .for_client(true)
            .unwrap();
        assert_eq!(
            &*rejected,
            format!("ASD-VIEW-ERROR frame-limit {} {}", MAX_WIRE + 1, MAX_WIRE)
        );
        assert!(rejected.len() < 128);
        assert!(Frames::new(&payload, "{}", None, true)
            .for_client(false)
            .is_none());
    }
    #[test]
    fn registration_is_connection_scoped_and_reaped_on_drop() {
        let legacy = register(991, false);
        let compact = register(992, true);
        assert!(!is_compact(991));
        assert!(is_compact(992));
        assert!(can_push(991));
        assert!(!can_push(992));
        first_frame_ready(992);
        assert!(can_push(992));
        assert!(has_legacy());
        assert!(has_compact());
        drop(compact);
        assert!(!has_compact());
        drop(legacy);
    }
}
