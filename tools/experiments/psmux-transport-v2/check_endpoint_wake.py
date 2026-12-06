#!/usr/bin/env python3
"""Check the actual state/wake lease lifetime, not native RPC or server behavior."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True, help="prepared psmux source")
    parser.add_argument("--destination", type=Path, required=True)
    args = parser.parse_args()
    source, out = args.source.resolve() / "src", args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh owned destination required")
    out.mkdir(parents=True)
    names = ["transport_io_observation", "transport_memory", "wire_record", "transport_endpoint_state",
             "transport_identity", "transport_scope", "capture_text", "event_payload", "event_slots"]
    hashes = {name: sha(source / (name + ".rs")) for name in names}
    code = "#![allow(dead_code)]\n"
    for name in names:
        code += "#[path=" + json.dumps(str(source / (name + ".rs"))) + "]\nmod " + name + ";\n"
    # Placeholder layout dependencies only. Test invokes real Shared/Notify and
    # the real global pool. No authentication, capture, RPC or PTY is simulated.
    code += """

// Explicit layout-only dependencies: these probes do not execute input.
mod delivery_ledger {pub trait CompletionWake:Send+Sync {fn wake(&self);}}
mod transport_copy_gesture {
    pub struct Gestures;
    impl Gestures {pub fn new()->Self{Self} pub fn cancel(&mut self){}}
}
mod transport_mouse_gestures {
    pub struct Gestures;
    impl Gestures {pub fn new(_: [u8;16])->Self{Self} pub fn close(&mut self){}}
}
mod transport_input_runtime {
    pub struct Inputs;
    impl Inputs {
        pub fn new()->Result<Self,crate::wire_record::Error>{Ok(Self)}
        pub fn poll(&mut self,_:&mut crate::transport_mouse_gestures::Gestures)->Result<(),crate::wire_record::Error>{Ok(())}
        pub fn deadline(&self)->Option<(std::time::Instant,&'static str)>{None}
    }
}
mod event_rpc {
    pub struct Pending { pub ready: Option<bool>, pub until: std::time::Instant }
    impl Pending {pub fn poll(&mut self)->Result<(),crate::wire_record::Error> { Ok(()) }}
}
mod reply_payload {
    pub struct Receiver;
    pub struct Reply;
    impl Reply {
        pub fn failed(&self)->bool { false }
        pub fn starts_with(&self,_:char)->bool {true}
    }
    impl Receiver {
        pub fn try_recv(&self)->Result<Reply,std::sync::mpsc::TryRecvError> {
            Err(std::sync::mpsc::TryRecvError::Empty)
        }
    }
}
mod transport_endpoint_rpc {
    #[derive(Clone,Copy)] pub struct Info {pub scope:crate::transport_scope::Scope}
    impl Info {pub fn new()->Self {
        use crate::transport_identity::Epoch;
        Self {scope:crate::transport_scope::Scope{binding:Epoch::fresh().unwrap(),backend:Epoch::fresh().unwrap(),pane:Epoch::fresh().unwrap()}}
    }}
    pub struct Cell;
    impl Cell {pub fn get(&self)->Result<Info,crate::wire_record::Error> {
        Err(crate::wire_record::Error::new("probe","unused-rpc",0,0))
    }}
    pub struct Request;
}
use std::sync::atomic::Ordering;
fn main() {
    let pool=transport_memory::global();
    let before=pool.used.load(Ordering::Acquire);
    let state=transport_endpoint_state::Shared::new(transport_endpoint_rpc::Info::new(),1).unwrap();
    let late=state.wake.clone();
    drop(state);
    let held=pool.used.load(Ordering::Acquire)-before;
    assert!(held>0,"late completion wake outlived its budget owner");
    drop(late);
    assert_eq!(pool.used.load(Ordering::Acquire),before);
    let state=transport_endpoint_state::Shared::new(transport_endpoint_rpc::Info::new(),1).unwrap();
    let weak=std::sync::Arc::downgrade(&state);
    let allocation=state.retain_allocation();
    drop(state);
    assert!(weak.upgrade().is_none());
    let weak_held=pool.used.load(Ordering::Acquire)-before;
    assert!(weak_held>0,"weak audience outlived its allocation charge");
    drop(weak);
    drop(allocation);
    assert_eq!(pool.used.load(Ordering::Acquire),before);
    println!("late wake retained {} charged bytes; final owner returned lease",held);
    println!("weak audience allocation retained {} charged bytes; final weak/lease returned baseline",weak_held);
}
"""
    harness = out / "probe.rs"
    harness.write_text(code)
    (out / "sources.json").write_text(json.dumps({"modules": hashes,
        "harness_sha256": sha(harness), "scope": "actual wake/pool/event slot layout; placeholder RPC/input/gesture layouts only; input not exercised"}, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", str(harness), "-o", str(out / "probe")], check=True)
    subprocess.run([str(out / "probe")], check=True, timeout=10)
    if any(sha(source / (name + ".rs")) != digest for name, digest in hashes.items()):
        raise ValueError("source changed during probe")


if __name__ == "__main__":
    main()
