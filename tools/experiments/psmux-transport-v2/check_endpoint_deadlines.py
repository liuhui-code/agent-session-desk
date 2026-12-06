#!/usr/bin/env python3
"""Run actual deadline/state/IO modules with explicit RPC layout stand-ins."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--probe", choices=("deadlines", "failure"), default="deadlines")
    args = parser.parse_args()
    source, out = args.source.resolve() / "src", args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh owned destination required")
    out.mkdir(parents=True)
    names = ["transport_worker_memory", "transport_io_observation", "transport_memory", "wire_record", "transport_endpoint_state",
             "transport_endpoint_watch", "transport_endpoint_io", "transport_identity",
             "transport_scope", "capture_text", "event_payload", "event_slots", "transport_ingress"]
    hashes = {name: sha(source / (name + ".rs")) for name in names}
    rpc = source / "transport_endpoint_rpc.rs"
    rpc_sha = sha(rpc)
    # Include the real OnceLock Cell implementation; only the unrelated native
    # Client/Request/Info and reply layouts are placeholders. No AUTH/VT simulated.
    cell = rpc.read_text().split("pub struct Cell {", 1)[1].split("pub struct Request {", 1)[0]
    code = "#![allow(dead_code)]\n"
    for name in names:
        code += "#[path=" + json.dumps(str(source / (name + ".rs"))) + "]\nmod " + name + ";\n"
    code += '''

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
    pub fn dispatch(_: &mut crate::transport_endpoint_state::State)->Option<crate::types::CtrlReq>{None}
    pub fn dispatchable(_: &crate::transport_endpoint_state::State)->bool{false}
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
    pub struct Reply;
    impl Reply {
        pub fn failed(&self)->bool { false }
        pub fn starts_with(&self,_:char)->bool { true }
    }
    pub struct Receiver(std::sync::mpsc::Receiver<Reply>,std::sync::mpsc::Sender<Reply>);
    impl Receiver {
        pub fn try_recv(&self)->Result<Reply,std::sync::mpsc::TryRecvError> {self.0.try_recv()}
    }
    pub fn receiver(ready:bool)->Receiver {
        let (tx,rx)=std::sync::mpsc::channel();
        if ready {tx.send(Reply).unwrap();} Receiver(rx,tx)
    }
}
mod types { pub struct CtrlReq; }
mod transport_capability { pub const ACK:&str="ASD-TRANSPORT 2 2097152 65536\\n"; }
mod transport_endpoint_rpc {
    use crate::transport_memory::{global,Lease};
    use crate::wire_record::Error;
    use std::sync::{Arc,OnceLock,mpsc,atomic::{AtomicUsize,Ordering}};
    fn error(r:&'static str)->Error { Error::new("endpoint-bind",r,0,0) }
    #[derive(Clone,Copy)] pub struct Info {pub scope:crate::transport_scope::Scope}
    impl Info {pub fn new()->Self {
        use crate::transport_identity::Epoch;
        Self {scope:crate::transport_scope::Scope{binding:Epoch::fresh().unwrap(),backend:Epoch::fresh().unwrap(),pane:Epoch::fresh().unwrap()}}
    }}
    pub struct Request;
    pub struct Client(pub AtomicUsize);
    impl Client { pub fn close(&self,_:&mpsc::Sender<crate::types::CtrlReq>) {
        self.0.fetch_add(1,Ordering::AcqRel);
    } }
    pub struct Cell {
'''
    code += cell + '''
    pub fn test_cell(value:Option<Result<Info,Error>>)->Arc<Cell> {
        let c=Cell::new().unwrap();
        if let Some(v)=value { let _=c.value.set(v); }
        c
    }
}
'''
    probe = Path(__file__).with_name({"deadlines": "endpoint_deadline_probe.rs",
                                    "failure": "endpoint_failure_probe.rs"}[args.probe])
    code += probe.read_text()
    harness = out / "probe.rs"
    harness.write_text(code)
    record = {"modules": hashes, "rpc_sha256": rpc_sha,
              "probe_sha256": sha(probe), "harness_sha256": sha(harness),
              "scope": "actual deadline/state/IO/Cell/event slot layout, stand-in RPC/input/gesture layouts; input not exercised; no AUTH/VT"}
    (out / "sources.json").write_text(json.dumps(record, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", str(harness), "-o", str(out / "probe")], check=True)
    subprocess.run([str(out / "probe")], check=True, timeout=15)
    if sha(rpc) != rpc_sha or any(sha(source / (n + ".rs")) != h for n, h in hashes.items()):
        raise ValueError("source changed during probe")


if __name__ == "__main__":
    main()
