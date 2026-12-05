// ASD original MIT. Test-only Shared shell and trait scaffold. The generator
// injects the actual production transition. No parser, socket, native Main or
// host API is exercised by this contract probe.
extern crate self as vt100;
pub trait ClipboardObserver: Send + Sync {
    fn clipboard(&self, selector: &[u8], data: &[u8]);
}
mod transport_endpoint_state {
    use crate::{
        event_slots::Slots,
        transport_memory::{global, Lease},
        transport_scope::Scope,
        wire_record::Error,
    };
    use std::sync::{
        atomic::{AtomicUsize, Ordering},
        Arc, Mutex,
    };
    fn error(reason: &'static str) -> Error {
        Error::new("endpoint", reason, 0, 0)
    }
    pub struct Info {
        pub scope: Scope,
    }
    pub struct State {
        pub closed: bool,
        pub failure: Option<Error>,
        pub info: Info,
        pub events: Slots,
        pub events_enabled: bool,
    }
    impl State {
        fn finish(&mut self, e: Option<Error>) {
            if !self.closed {
                self.closed = true;
                self.failure = e;
            }
        }
    }
    pub struct Wake(AtomicUsize);
    impl Wake {
        pub fn pulse(&self) {
            self.0.fetch_add(1, Ordering::Relaxed);
        }
    }
    pub struct Shared {
        pub state: Mutex<State>,
        pub wake: Wake,
        _memory: Arc<Lease>,
    }
    impl Shared {
        pub fn new(scope: Scope) -> Arc<Self> {
            Arc::new(Self {
                state: Mutex::new(State {
                    closed: false,
                    failure: None,
                    info: Info { scope },
                    events: Slots::new(),
                    events_enabled: false,
                }),
                wake: Wake(AtomicUsize::new(0)),
                _memory: Arc::new(global().take(std::mem::size_of::<Self>()).unwrap()),
            })
        }
        pub fn retain_allocation(&self) -> Arc<Lease> {
            self._memory.clone()
        }
        pub fn finish(&self, e: Option<Error>) {
            self.state.lock().unwrap().finish(e);
            self.wake.pulse();
        }
        /* INSERT_PRODUCTION_TRANSITION */
    }
}

#[cfg(test)]
mod source_contract {
    use super::*;
    use transport_endpoint_state::Shared;
    use transport_identity::Epoch;
    use transport_scope::Scope;
    fn setup() -> (
        Scope,
        std::sync::Arc<event_source::Source>,
        std::sync::Arc<Shared>,
    ) {
        let scope = Scope {
            binding: Epoch::fresh().unwrap(),
            backend: Epoch::fresh().unwrap(),
            pane: Epoch::fresh().unwrap(),
        };
        let source = event_source::Source::new(scope, true).unwrap();
        let shared = Shared::new(scope);
        source.subscribe(&shared).unwrap();
        (scope, source, shared)
    }
    #[test]
    fn full_future_admission_refuses_request_without_closing_binding() {
        let (_, source, shared) = setup();
        for _ in 0..64 {
            source.clipboard(b"c", b"QQ==");
        }
        assert!(source.reserve_yank(&shared, 7).is_err());
        assert!(
            !shared.state.lock().unwrap().closed,
            "pre-press capacity refusal terminated original binding"
        );
    }
    #[test]
    fn actual_source_reservation_publishes_only_original_binding_and_encodes_at_full_pool() {
        let (scope, source, shared) = setup();
        let other = Shared::new(Scope {
            binding: Epoch::fresh().unwrap(),
            ..scope
        });
        source.subscribe(&other).unwrap();
        let future = source.reserve_yank(&shared, 7).unwrap();
        assert!(future.matches(&shared, scope, 7));
        assert!(!future.matches(&other, scope, 7));
        for _ in 0..63 {
            source.clipboard(b"c", b"QQ==");
        }
        let pool = transport_memory::global();
        let pressure = pool
            .take(transport_memory::LIMIT - pool.used.load(std::sync::atomic::Ordering::Acquire))
            .unwrap();
        assert_eq!(future.publish(8, "public future 界").unwrap(), 64);
        let mut state = shared.state.lock().unwrap();
        for seq in 1..=63 {
            assert_eq!(state.events.next().unwrap().0, seq);
            state.events.last_admitted(seq).unwrap();
            state.events.written(seq).unwrap();
            state.events.received(seq).unwrap();
            state.events.consumed(seq).unwrap();
        }
        let (seq, item) = state.events.next().unwrap();
        assert_eq!(seq, 64);
        let frame = state.events.take_encoding_memory(seq).unwrap().unwrap();
        drop(state);
        let pressure2 = pool
            .take(transport_memory::LIMIT - pool.used.load(std::sync::atomic::Ordering::Acquire))
            .unwrap();
        let wire = event_payload::encode_prepaid(&item, seq, scope, frame).unwrap();
        assert!(wire.contains("\"request_id\":8") && wire.contains("\"source\":\"user_yank\""));
        let mut peer = other.state.lock().unwrap();
        let mut count = 0;
        while peer.events.next().is_some() {
            count += 1;
        }
        assert_eq!(count, 63);
        drop(pressure2);
        drop(pressure);
    }
    #[test]
    fn dropping_source_future_under_original_state_mutex_never_reenters_it() {
        let (_, source, shared) = setup();
        let future = source.reserve_yank(&shared, 7).unwrap();
        let mut state = shared.state.lock().unwrap();
        drop(future);
        // The actual queue observes the cancellation without invoking the source.
        let permit = state.events.reserve_future(9, 4096).unwrap();
        drop(permit);
        assert!(!state.closed);
    }
    #[test]
    fn policy_revocation_and_empty_release_never_publish_or_close_a_valid_binding() {
        let (_, source, shared) = setup();
        let future = source.reserve_yank(&shared, 7).unwrap();
        source.policy(false);
        assert!(future.publish(8, "public").is_err());
        assert!(!shared.state.lock().unwrap().closed);
        assert!(shared.state.lock().unwrap().events.next().is_none());
        source.policy(true);
        let future = source.reserve_yank(&shared, 9).unwrap();
        assert_eq!(future.publish(10, "").unwrap(), 0);
        assert!(shared.state.lock().unwrap().events.next().is_none());
    }
}
