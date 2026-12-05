#!/usr/bin/env python3
"""Exact fixed Pending polling order, inert outcomes; no socket, PTY or native API."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

PROBE = r'''
use std::cell::RefCell;
use std::rc::Rc;
mod transport_mouse_gestures {pub struct Gestures;}
type Error=&'static str;
struct Pending {seq:u64,calls:Rc<RefCell<Vec<u64>>>,error:Option<Error>}
impl Pending {fn finish_gesture(&mut self,_:&mut transport_mouse_gestures::Gestures)->Result<(),Error>{Ok(())} fn poll(&mut self)->Result<(),Error>{self.calls.borrow_mut().push(self.seq);self.error.map_or(Ok(()),Err)}}
struct Inputs {slots:[Option<Pending>;32]}
// POLL_IMPL
fn pending(seq:u64,calls:&Rc<RefCell<Vec<u64>>>,error:Option<Error>)->Pending {Pending{seq,calls:calls.clone(),error}}
#[test] fn wrapped_slots_cannot_replace_an_older_console_failure_with_a_later_query_failure(){
    let calls=Rc::new(RefCell::new(Vec::new()));
    let mut inputs=Inputs{slots:std::array::from_fn(|_|None)};
    inputs.slots[0]=Some(pending(32,&calls,Some("later-query")));
    inputs.slots[29]=Some(pending(30,&calls,Some("original-console")));
    inputs.slots[7]=Some(pending(29,&calls,None));
    inputs.slots[31]=Some(pending(31,&calls,None));
    assert_eq!(inputs.poll(&mut transport_mouse_gestures::Gestures),Err("original-console"));
    assert_eq!(*calls.borrow(),vec![29,30]);
}
#[test] fn all_live_slots_poll_in_sequence_with_holes_and_maximum_id(){
    let calls=Rc::new(RefCell::new(Vec::new()));
    let mut inputs=Inputs{slots:std::array::from_fn(|_|None)};
    inputs.slots[0]=Some(pending(u64::MAX,&calls,None));
    inputs.slots[31]=Some(pending(1,&calls,None));
    inputs.slots[9]=Some(pending(4,&calls,None));
    assert_eq!(inputs.poll(&mut transport_mouse_gestures::Gestures),Ok(()));assert_eq!(*calls.borrow(),vec![1,4,u64::MAX]);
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
    text = source_bytes.decode()
    start = text.index("    pub fn poll(")
    method = text[start:text.index("    pub fn deadline", start)]
    notice = "".join("// " + line + "\n" for line in (source / "LICENSE").read_text().splitlines())
    out.mkdir()
    (out / "main.rs").write_text(notice + PROBE.replace("// POLL_IMPL", "impl Inputs {\n" + method + "\n}"))
    (out / "sources.json").write_text(json.dumps({"input_runtime_sha256": hashlib.sha256(source_bytes).hexdigest(),
        "harness_sha256": hashlib.sha256((out / "main.rs").read_bytes()).hexdigest(),
        "scope": "exact polling method; inert Pending outcomes and gesture-finalization stub only, not native timing, Main, auth or OS evidence",
        "raw_user_data": False}, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", "--test", str(out / "main.rs"), "-o", str(out / "check")], check=True, timeout=60)
    subprocess.run([str(out / "check"), "--test-threads=1"], check=True, timeout=60)
    if path.read_bytes() != source_bytes:
        raise ValueError("source changed during probe")


if __name__ == "__main__":
    main()
