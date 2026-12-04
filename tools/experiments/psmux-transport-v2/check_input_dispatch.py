#!/usr/bin/env python3
"""Exact descriptor selection with inert owners; no Main, native or wire evidence."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

PROBE = r'''
#![allow(dead_code)]
mod types {
    #[derive(Debug,PartialEq)] pub enum CtrlReq {
        TransportInput(Box<crate::Request>), TransportEndpoint(Box<crate::Request>),
        TransportEventSubscribe(Box<crate::Request>),
    }
}
#[derive(Debug,PartialEq)] pub struct Request(u64);
struct Pending {request:u64,dispatch:Option<Box<Request>>}
struct Inputs {barrier:Option<()>,input:Option<Pending>}
impl Inputs {
    fn next_dispatch(&self)->Option<u64>{self.input.as_ref().filter(|p|p.dispatch.is_some()).map(|p|p.request)}
    fn take_dispatch(&mut self,id:u64)->Option<Box<Request>> {
        self.input.as_mut().filter(|p|p.request==id)?.dispatch.take()
    }
}
pub struct State {inputs:Inputs,pending:Option<Pending>,subscription:Option<Pending>,view_until:Option<()>}
// DISPATCH_IMPL
fn p(id:u64)->Pending{Pending{request:id,dispatch:Some(Box::new(Request(id)))}}
fn state()->State{State{inputs:Inputs{barrier:None,input:None},pending:None,subscription:None,view_until:Some(())}}
#[test] fn input_can_pass_a_busy_view_exactly_once(){
    let mut s=state();s.inputs.input=Some(p(4));
    assert!(dispatchable(&s));assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportInput(Box::new(Request(4)))));
    assert!(!dispatchable(&s));assert_eq!(dispatch(&mut s),None);
}
#[test] fn subscription_can_pass_a_busy_view_but_not_older_input(){
    let mut s=state();s.subscription=Some(p(5));s.inputs.input=Some(p(4));
    assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportInput(Box::new(Request(4)))));
    assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportEventSubscribe(Box::new(Request(5)))));
    assert!(!dispatchable(&s));
}
#[test] fn capture_waits_for_previous_owner_and_later_input_does_not_bypass(){
    let mut s=state();s.pending=Some(p(3));s.inputs.input=Some(p(4));s.subscription=Some(p(5));
    assert!(!dispatchable(&s));assert_eq!(dispatch(&mut s),None);
    assert!(s.pending.as_ref().unwrap().dispatch.is_some());
    assert!(s.inputs.input.as_ref().unwrap().dispatch.is_some());
    s.view_until=None;
    assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportEndpoint(Box::new(Request(3)))));
    assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportInput(Box::new(Request(4)))));
    assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportEventSubscribe(Box::new(Request(5)))));
    assert!(!dispatchable(&s));
}
#[test] fn incomplete_input_barrier_retains_every_descriptor(){
    let mut s=state();s.view_until=None;s.inputs.barrier=Some(());
    s.inputs.input=Some(p(3));s.pending=Some(p(4));s.subscription=Some(p(5));
    assert!(!dispatchable(&s));assert_eq!(dispatch(&mut s),None);
    s.inputs.barrier=None;assert!(dispatchable(&s));
    assert_eq!(dispatch(&mut s),Some(types::CtrlReq::TransportInput(Box::new(Request(3)))));
}
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    args = parser.parse_args()
    source, out = args.source.resolve(), args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh destination required")
    path = source / "src/transport_input_runtime.rs"
    source_bytes = path.read_bytes()
    code = source_bytes.decode()
    method = code[code.index("fn next_dispatch(s: &State)"):]
    out.mkdir()
    (out / "main.rs").write_text(PROBE.replace("// DISPATCH_IMPL", method))
    (out / "sources.json").write_text(json.dumps({"input_runtime_sha256": hashlib.sha256(source_bytes).hexdigest(),
        "harness_sha256": hashlib.sha256((out / "main.rs").read_bytes()).hexdigest(),
        "scope": "exact selection/take helpers; inert descriptor layouts only, not native timing, Main, auth or OS",
        "raw_user_data": False}, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", "--test", str(out / "main.rs"), "-o", str(out / "check")], check=True, timeout=60)
    subprocess.run([str(out / "check"), "--test-threads=1"], check=True, timeout=60)
    if path.read_bytes() != source_bytes:
        raise ValueError("source changed during probe")


if __name__ == "__main__":
    main()
