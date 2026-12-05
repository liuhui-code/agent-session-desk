// ASD original MIT. Actual Shared transaction; RPC layouts are placeholders.
use std::sync::{
    atomic::{AtomicBool, Ordering},
    mpsc,
};
use std::time::Duration;
use transport_endpoint_rpc::Info;
use transport_endpoint_state::{error, Shared};

fn first_state_failure_precedes_waiting_eof() {
    let state = Shared::new(Info::new(), 1).unwrap();
    let (entered, observing) = mpsc::channel();
    let (finish_started, finishing) = mpsc::channel();
    let (release, resume) = mpsc::channel();
    std::thread::scope(|scope| {
        let state_ref = &state;
        let observer = scope.spawn(move || {
            state_ref.transition::<()>(|_| {
                entered.send(()).unwrap();
                resume.recv_timeout(Duration::from_secs(1)).unwrap();
                Err(error("original-state-refusal"))
            })
        });
        observing.recv_timeout(Duration::from_secs(1)).unwrap();
        let closer = scope.spawn(|| {
            finish_started.send(()).unwrap();
            state.finish(None);
            state.finish(Some(error("later-cleanup-error")));
        });
        finishing.recv_timeout(Duration::from_secs(1)).unwrap();
        release.send(()).unwrap();
        let result = observer.join().unwrap().unwrap_err();
        assert_eq!(result.reason, "original-state-refusal");
        closer.join().unwrap();
    });
    let attempted = AtomicBool::new(false);
    let late = state
        .transition(|_| {
            attempted.store(true, Ordering::Release);
            Ok(7)
        })
        .unwrap_err();
    assert_eq!(late.reason, "original-state-refusal");
    assert!(
        !attempted.load(Ordering::Acquire),
        "late work ran after terminal state"
    );
    let current = state.state.lock().unwrap();
    assert!(current.closed);
    assert_eq!(
        current.failure.as_ref().unwrap().reason,
        "original-state-refusal"
    );
}
fn normal_eof_is_terminal_without_inventing_failure() {
    let state = Shared::new(Info::new(), 1).unwrap();
    state.finish(None);
    let executed = AtomicBool::new(false);
    assert!(state
        .transition::<()>(|_| {
            executed.store(true, Ordering::Release);
            Err(error("late-result"))
        })
        .is_err());
    state.finish(Some(error("later-read-error")));
    assert!(!executed.load(Ordering::Acquire));
    let current = state.state.lock().unwrap();
    assert!(current.closed && current.failure.is_none());
}
fn ordinary_refusal_is_a_value_not_a_binding_failure() {
    let state = Shared::new(Info::new(), 1).unwrap();
    let request: Result<(), _> = state
        .transition(|_| Ok(Err(error("unsupported-request"))))
        .unwrap();
    assert!(request.is_err());
    assert!(!state.state.lock().unwrap().closed);
    assert_eq!(state.transition(|_| Ok(9)).unwrap(), 9);
}
fn main() {
    let pool = transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    first_state_failure_precedes_waiting_eof();
    normal_eof_is_terminal_without_inventing_failure();
    ordinary_refusal_is_a_value_not_a_binding_failure();
    assert_eq!(pool.used.load(Ordering::Acquire), before);
    println!("atomic state refusal / EOF / late work / nonterminal value contracts passed; pool baseline returned");
}
