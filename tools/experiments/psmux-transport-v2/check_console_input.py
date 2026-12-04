#!/usr/bin/env python3
"""Exact fixed Windows helper functions, compiled with inert API substitutes."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


STUBS = r'''
#![allow(dead_code,non_snake_case,unused_unsafe)]
use std::sync::{Mutex,atomic::{AtomicBool,Ordering}};
use std::collections::VecDeque;
mod portable_pty {
    static LOCK:std::sync::Mutex<()>=std::sync::Mutex::new(());
    pub fn console_state_lock()->std::sync::MutexGuard<'static,()>{LOCK.lock().unwrap()}
}
mod pane {
    pub trait PaneInputSink {fn queue_native_key(&mut self,_:crate::native_key::Job)->Result<(),crate::native_key::Admission>;}
}
mod delivery_ledger {pub struct Reporter;}
static ATTACH:AtomicBool=AtomicBool::new(true);
static REPLIES:Mutex<VecDeque<(i32,u32)>>=Mutex::new(VecDeque::new());
static REQUESTS:Mutex<Vec<(u32,Vec<i32>)>>=Mutex::new(Vec::new());
#[repr(C,align(4))] struct INPUT_RECORD([u8;20]);
const GENERIC_READ:u32=1;const GENERIC_WRITE:u32=2;
const FILE_SHARE_READ:u32=1;const FILE_SHARE_WRITE:u32=2;
const OPEN_EXISTING:u32=3;const INVALID_HANDLE:isize=-1;
fn GetConsoleWindow()->isize{0}
fn free_and_attach(_:u32,_:&str)->bool{ATTACH.load(Ordering::Relaxed)}
fn reattach_parent_console(){}
fn FreeConsole(){}
fn CloseHandle(_:isize){}
fn debug_log(_:&str){}
fn char_to_vk(c:char)->u16{c as u16}
fn vk_to_scan(_:u16)->u16{0}
fn CreateFileW(_:*const u16,_:u32,_:u32,_:*const (),_:u32,_:u32,_:*const ())->isize{1}
unsafe fn WriteConsoleInputW(_:isize,p:*const INPUT_RECORD,n:u32,out:*mut u32)->i32{
    let result=REPLIES.lock().unwrap().pop_front().expect("unexpected API retry");
    let down=(0..n).map(|i|std::ptr::read_unaligned((p as *const u8).add(i as usize*20+4) as *const i32)).collect();
    REQUESTS.lock().unwrap().push((n,down));*out=result.1;result.0
}
'''
TESTS = r'''
fn reset(replies:&[(i32,u32)]){
    ATTACH.store(true,Ordering::Relaxed);REQUESTS.lock().unwrap().clear();
    *REPLIES.lock().unwrap()=replies.iter().copied().collect();
}
#[test] fn actual_helpers_continue_only_the_unwritten_up_record(){
    for enter in [false,true]{
        reset(&[(1,1),(1,1)]);
        let result=if enter{observe_modified_enter(9,true,false,true)}else{observe_modified_key(9,'c',true,false,true)};
        assert_eq!(result.classify(),native_key::Decision::Complete);
        assert_eq!(*REQUESTS.lock().unwrap(),vec![(2,vec![1,0]),(1,vec![0])]);
        assert!(REPLIES.lock().unwrap().is_empty());
    }
}
#[test] fn actual_helpers_bound_zero_failure_and_preflight_without_claiming_completion(){
    for enter in [false,true]{
        for (replies,expected) in [
            (vec![(1,2)],native_key::Decision::Complete),
            (vec![(1,0)],native_key::Decision::Empty),
            (vec![(0,0)],native_key::Decision::Uncertain),
            (vec![(0,1)],native_key::Decision::Uncertain),
            (vec![(1,1),(1,0)],native_key::Decision::Uncertain),
            (vec![(1,1),(0,1)],native_key::Decision::Uncertain),
        ] {
            reset(&replies);
            let r=if enter{observe_modified_enter(9,true,false,true)}else{observe_modified_key(9,'c',true,false,true)};
            assert_eq!(r.classify(),expected);assert!(REPLIES.lock().unwrap().is_empty());
        }
        reset(&[]);ATTACH.store(false,Ordering::Relaxed);
        let r=if enter{observe_modified_enter(9,true,false,true)}else{observe_modified_key(9,'c',true,false,true)};
        assert_eq!(r.classify(),native_key::Decision::Empty);assert!(REQUESTS.lock().unwrap().is_empty());
    }
}
#[test] fn legacy_wrapper_keeps_original_single_call_boolean(){
    for enter in [false,true]{for (ok,count) in [(1,0),(1,1),(1,2),(0,0),(0,1)]{
        reset(&[(ok,count)]);
        let result=if enter{send_modified_enter_event(9,true,false,true)}else{send_modified_key_event(9,'c',true,false,true)};
        assert_eq!(result,ok!=0 && count>=1);assert_eq!(REQUESTS.lock().unwrap().len(),1);
    }}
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
    platform = (source / "src/platform.rs").read_text()
    fragments = []
    for start, end in [
        ("    pub fn send_modified_key_event(", "    /// Convenience: inject Alt+key event."),
        ("    pub fn send_modified_enter_event(", "\n}\n\n#[cfg(not(windows))]"),
    ]:
        begin = platform.index(start)
        fragment = platform[begin:platform.index(end, begin)]
        declaration = '''            #[link(name = "user32")]
            extern "system" {
                fn MapVirtualKeyW(code: u32, map_type: u32) -> u32;
            }'''
        if declaration in fragment:
            fragment = fragment.replace(declaration, '            fn MapVirtualKeyW(_:u32,_:u32)->u32{0}', 1)
        fragments.append(fragment)
    license_text = "".join("// " + line + "\n" for line in (source / "LICENSE").read_text().splitlines())
    out.mkdir()
    root = license_text + STUBS
    root += '#[path=' + json.dumps(str(source / "src/native_key.rs")) + '] mod native_key;\n'
    root += "\n".join(fragments) + TESTS
    (out / "main.rs").write_text(root)
    inputs = {name: hashlib.sha256((source / name).read_bytes()).hexdigest()
              for name in ["LICENSE", "src/platform.rs", "src/native_key.rs", "src/native_key_tests.rs"]}
    (out / "sources.json").write_text(json.dumps({"source_sha256": inputs,
        "scope": "exact platform wrappers plus policy; inert Win32, logical map and receipt stubs; no OS console, binding or queue proof",
        "raw_user_data": False}, indent=2) + "\n")
    subprocess.run(["rustc", "--edition", "2021", "--test", str(out / "main.rs"), "-o", str(out / "check")], check=True, timeout=60)
    subprocess.run([str(out / "check"), "--test-threads=1"], check=True, timeout=60)


if __name__ == "__main__":
    main()
