// ASD original MIT. Public synthetic fields only; no AppState or OS process.
use super::*;
use crate::types::CtrlReq;
#[test]
fn only_read_only_formats_admit_a_local_owner() {
    let owner = Owner::new(); let (tx, _) = mpsc::channel();
    assert!(owner.admit(&CtrlReq::ExpandChecked { format: "public".into(), untimed: true, client: None, response: tx }));
    assert!(!crate::control_command::source_owned());
    assert!(owner.admit(&CtrlReq::SendPaste("p".repeat(65536))));
    assert!(owner.admit(&CtrlReq::Input(crate::input_operation::Input::Paste("p".repeat(65536)))));
    assert!(!crate::control_command::source_owned(), "paste acquired a format owner");
    let (tx, _) = mpsc::channel();
    assert!(owner.admit(&CtrlReq::DisplayMessage(tx, "public".into(), None, false, None, None)));
    assert!(crate::control_command::source_owned());
    drop(owner); assert!(!crate::control_command::source_owned());
}
#[test]
fn pending_legacy_sources_have_an_independent_eight_slot_limit() {
    let sources: Vec<_> = (0..8).map(|_| crate::command_client::Client::legacy().unwrap()).collect();
    assert!(crate::command_client::Client::legacy().is_none());
    let clone = sources[0].clone(); drop(sources);
    let rest: Vec<_> = (0..7).map(|_| crate::command_client::Client::legacy().unwrap()).collect();
    assert!(crate::command_client::Client::legacy().is_none(), "clone retired a pending source early");
    drop(clone); assert!(crate::command_client::Client::legacy().is_some()); drop(rest);
}
#[test]
fn late_main_request_retains_source_lease_and_original_deadline() {
    use crate::control_command::{self, Scope};
    use crate::transport_memory::global;
    use std::sync::atomic::Ordering;
    let before = global().used.load(Ordering::Acquire);
    let source = Scope::enter_legacy(32).unwrap();
    let (tx, rx) = mpsc::channel();
    control_command::send(&tx, CtrlReq::FocusPane(1)).unwrap();
    drop(source); assert!(!control_command::source_owned());
    assert!(global().used.load(Ordering::Acquire) > before);
    let (_, guard) = control_command::unpack(rx.recv().unwrap()).unwrap();
    assert!(control_command::legacy_owned());
    let guard = guard.unwrap().detach();
    let witness = guard.witness();
    assert!(witness.deadline().saturating_duration_since(std::time::Instant::now()) <= Duration::from_secs(2));
    assert!(witness.valid()); drop(witness); drop(guard);
    assert_eq!(global().used.load(Ordering::Acquire), before);
}
#[test]
fn caller_timeout_cancels_late_work_and_never_returns_an_empty_success() {
    let owner = Owner::new(); let (tx, _) = mpsc::channel();
    assert!(owner.admit(&CtrlReq::DisplayMessage(tx,"public".into(),None,false,None,None)));
    let (_tx, rx) = mpsc::channel();
    assert_eq!(owner.receive_for(rx, Duration::ZERO), "ERROR: terminal format request timed out");
    let scope = owner.scope.borrow(); assert!(scope.as_ref().unwrap().failed_format());
    let (tx, _) = mpsc::channel();
    assert!(crate::control_command::send(&tx, CtrlReq::FocusPane(1)).is_err());
}
#[test]
fn only_the_original_failure_flag_converts_a_sentinel() {
    let owner = Owner::new(); let (tx, _) = mpsc::channel();
    assert!(owner.admit(&CtrlReq::DisplayMessage(tx,"public".into(),None,false,None,None)));
    let value = "\u{0001}ERR\u{0001}literal";
    let (tx, rx) = mpsc::channel(); tx.send(value.into()).unwrap();
    assert_eq!(owner.receive(rx), value);
    owner.scope.borrow().as_ref().unwrap().cancel();
    let (tx, rx) = mpsc::channel(); tx.send(value.into()).unwrap();
    assert_eq!(owner.receive(rx), "ERROR: literal");
}
#[test]
fn excess_source_is_refused_before_dispatch_and_not_reported_as_eof() {
    let owner = Owner::new(); let (tx, _) = mpsc::channel();
    assert!(!owner.admit(&CtrlReq::DisplayMessage(tx,"x".repeat(65537),None,false,None,None)));
    let (tx, rx) = mpsc::channel(); drop(tx);
    assert_eq!(owner.receive(rx), "ERROR: terminal format resource limit");
}
#[test]
fn real_control_owner_is_not_replaced_by_a_legacy_client() {
    let (client, _) = crate::control_queue::channel(None).unwrap();
    let scope = Scope::enter(&client,32).unwrap();
    let owner = Owner::new(); let (tx, _) = mpsc::channel();
    assert!(owner.admit(&CtrlReq::DisplayMessage(tx,"public".into(),None,false,None,None)));
    assert!(owner.scope.borrow().is_none()); drop(owner); drop(scope);
    assert!(!crate::control_command::source_owned());
}
#[test]
fn checked_phase_releases_current_but_keeps_result_for_later_mutation() {
    let owner=Owner::new();let phase=owner.begin_checked(16).unwrap().unwrap();
    assert!(crate::control_command::source_owned());
    owner.finish_checked(&phase,true).unwrap();drop(phase);
    assert!(!crate::control_command::source_owned());assert!(!owner.active());
    let request=owner.preserve(CtrlReq::FocusPane(4)).unwrap();
    assert!(matches!(request,CtrlReq::FormatValues(_)));
    let (request,keep)=crate::format_values::unpack(request);
    assert!(matches!(request,CtrlReq::FocusPane(4)));drop(keep);
}
#[test]
fn checked_phase_never_replaces_a_real_control_owner() {
    let (client,_)=crate::control_queue::channel(None).unwrap();let _phase=Scope::enter(&client,16).unwrap();
    let owner=Owner::new();assert!(owner.begin_checked(16).unwrap().is_none());
    assert!(matches!(owner.preserve(CtrlReq::FocusPane(4)).unwrap(),CtrlReq::FocusPane(4)));
}
#[test]
fn failed_checked_phase_does_not_retain_a_successful_value() {
    let owner=Owner::new();let phase=owner.begin_checked(16).unwrap().unwrap();
    owner.finish_checked(&phase,false).unwrap();assert!(phase.failed_format());drop(phase);
    assert!(!crate::control_command::source_owned());
    assert!(matches!(owner.preserve(CtrlReq::FocusPane(4)).unwrap(),CtrlReq::FocusPane(4)));
}
#[test]
fn refused_value_handoff_cannot_restart_via_another_format_or_unwrapped_send() {
    use std::sync::atomic::Ordering;
    let owner=Owner::new();let phase=owner.begin_checked(16).unwrap().unwrap();
    owner.finish_checked(&phase,true).unwrap();drop(phase);
    let pressure=crate::transport_memory::global().take(crate::transport_memory::LIMIT
        -crate::transport_memory::global().used.load(Ordering::Acquire)).unwrap();
    assert!(owner.preserve(CtrlReq::FocusPane(1)).is_err());drop(pressure);
    let (tx,_)=mpsc::channel();
    assert!(!owner.admit(&CtrlReq::DisplayMessage(tx,"#(must-not-run)".into(),None,false,None,None)));
    assert!(owner.begin_checked(16).is_err());
    assert!(!crate::control_command::source_owned());
    assert!(!owner.admit(&CtrlReq::FocusPane(2)));
    assert!(owner.preserve(CtrlReq::FocusPane(3)).is_err());
}
