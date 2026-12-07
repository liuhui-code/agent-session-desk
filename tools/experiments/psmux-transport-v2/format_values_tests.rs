// ASD original MIT. No shell/Agent contents, original leases and FIFO only.
use super::*;
use std::sync::atomic::Ordering;
#[test]
fn completed_value_keeps_lease_through_queued_mutation_without_format_focus() {
    let before=global().used.load(Ordering::Acquire);
    let values=Values::new();let phase=Scope::enter_legacy(32).unwrap();
    values.retain(&phase).unwrap();drop(phase);
    assert!(!crate::control_command::source_owned());
    let request=values.wrap(CtrlReq::FocusPane(7)).unwrap();drop(values);
    assert!(global().used.load(Ordering::Acquire)>before);
    assert!(matches!(crate::control_command::peek(&request),CtrlReq::FocusPane(7)));
    let (request,keep)=unpack(request);
    assert!(matches!(request,CtrlReq::FocusPane(7)));
    assert!(!crate::control_command::source_owned() && !crate::control_command::main_owned());
    assert!(global().used.load(Ordering::Acquire)>before);
    drop(request);drop(keep);assert_eq!(global().used.load(Ordering::Acquire),before);
}
#[test]
fn held_values_keep_original_64_request_bound_until_actual_consumption() {
    let before=global().used.load(Ordering::Acquire);
    let values=Values::new();let phase=Scope::enter_legacy(8).unwrap();
    values.retain(&phase).unwrap();drop(phase);
    let pending:Vec<_>=(0..64).map(|n| values.wrap(CtrlReq::FocusPane(n)).unwrap()).collect();
    assert!(values.wrap(CtrlReq::FocusPane(65)).is_err());
    drop(pending);assert!(values.refused());
    assert!(values.0.borrow()[0].as_ref().unwrap().command().is_some());
    assert!(values.wrap(CtrlReq::FocusPane(66)).is_err(),"failed command resumed");
    drop(values);assert_eq!(global().used.load(Ordering::Acquire),before);
}
#[test]
fn late_mutation_is_not_cancelled_by_completed_expansion_deadline() {
    let values=Values::new();let phase=Scope::enter_legacy(8).unwrap();
    values.retain(&phase).unwrap();std::thread::sleep(std::time::Duration::from_millis(2050));
    assert!(phase.expired());drop(phase);
    let (request,keep)=unpack(values.wrap(CtrlReq::FocusPane(2)).unwrap());
    assert!(matches!(request,CtrlReq::FocusPane(2)));drop(keep);
}
#[test]
fn cancelled_expansion_never_admits_a_later_mutation() {
    let values=Values::new();let phase=Scope::enter_legacy(8).unwrap();
    values.retain(&phase).unwrap();phase.cancel();drop(phase);
    assert!(values.wrap(CtrlReq::FocusPane(2)).is_err());
}
#[test]
fn empty_holder_does_not_wrap_unrelated_input() {
    assert!(matches!(Values::new().wrap(CtrlReq::FocusPane(3)).unwrap(),CtrlReq::FocusPane(3)));
}
#[test]
fn allocation_refusal_never_produces_a_descriptor_or_resumes_the_command() {
    let before=global().used.load(Ordering::Acquire);
    let values=Values::new();let phase=Scope::enter_legacy(8).unwrap();
    values.retain(&phase).unwrap();drop(phase);
    let used=global().used.load(Ordering::Acquire);
    let pressure=global().take(crate::transport_memory::LIMIT-used).unwrap();
    assert!(values.wrap(CtrlReq::FocusPane(9)).is_err());assert!(values.refused());
    drop(pressure);assert_eq!(global().used.load(Ordering::Acquire),used);
    assert!(values.wrap(CtrlReq::FocusPane(10)).is_err());
    drop(values);assert_eq!(global().used.load(Ordering::Acquire),before);
}
