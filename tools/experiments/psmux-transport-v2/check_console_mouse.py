#!/usr/bin/env python3
"""Original mouse API bodies, inert Win32 substitutes; not Windows execution."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import re
import subprocess

HERE = Path(__file__).resolve().parent
TESTS = r'''
fn reset_mouse(replies:&[(i32,u32)]) {
    ATTACH.store(true,Ordering::Relaxed);REQUESTS.lock().unwrap().clear();
    *REPLIES.lock().unwrap()=replies.iter().copied().collect();
    *LAST_DRAG_INJECT.lock().unwrap()=None;
}
#[test] fn original_helpers_expose_exact_actual_counts_without_retry() {
    for sequence in [false,true] {
        let expected=if sequence {10} else {1};
        for (ok,count) in [(1,expected),(1,0),(1,expected-1),(0,0),(0,1),(1,expected+1)] {
            reset_mouse(&[(ok,count)]);
            let a=if sequence {observe_vt_sequence(41,b"\x1b[<64;5;9M")}else {observe_mouse_event(41,3,7,0x780000,4,false)};
            assert!(a.called);assert_eq!(a.records,count);assert_eq!(a.complete(expected),ok!=0 && count==expected);
            assert_eq!(REQUESTS.lock().unwrap().len(),1);assert_eq!(REQUESTS.lock().unwrap()[0].0,expected);
            assert!(REPLIES.lock().unwrap().is_empty());
        }
    }
}
#[test] fn legacy_boolean_remains_api_bool_even_for_zero_or_partial_count() {
    for sequence in [false,true] {for (ok,count) in [(1,0),(1,1),(0,0),(0,1)] {
        reset_mouse(&[(ok,count)]);
        let a=if sequence {send_vt_sequence(41,b"\x1b[<64;5;9M")}else {send_mouse_event(41,3,7,0x780000,4,false)};
        assert_eq!(a,ok!=0);assert_eq!(REQUESTS.lock().unwrap().len(),1);
    }}
}
#[test] fn ordered_observation_does_not_drop_a_native_motion_as_legacy_throttle_does() {
    reset_mouse(&[(1,1)]);*LAST_DRAG_INJECT.lock().unwrap()=Some(Instant::now()+Duration::from_secs(3600));
    assert!(!send_mouse_event(41,3,7,1,MOUSE_MOVED,false));assert!(REQUESTS.lock().unwrap().is_empty());
    assert!(observe_mouse_event(41,3,7,1,MOUSE_MOVED,false).complete(1));
    assert_eq!(REQUESTS.lock().unwrap().len(),1);
}
#[test] fn failed_preflight_never_claims_api_records() {
    reset_mouse(&[]);ATTACH.store(false,Ordering::Relaxed);
    for a in [observe_mouse_event(41,3,7,1,0,false),observe_vt_sequence(41,b"\x1b[<64;5;9M")] {
        assert!(!a.called);assert!(!a.complete(1));
    }
    assert!(REQUESTS.lock().unwrap().is_empty());
}
'''

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--destination', type=Path, required=True)
    parser.add_argument('--legacy-bool-completion', action='store_true', help='test-only negative control; weaken only the temporary completion policy')
    args = parser.parse_args()
    source, out = args.source.resolve(), args.destination.resolve()
    if out.exists():
        parser.error('fresh destination required')
    spec = importlib.util.spec_from_file_location('key_probe', HERE/'check_console_input.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    stubs = module.STUBS
    stubs = stubs.replace('fn queue_native_key(&mut self,_:crate::native_key::Job)->Result<(),crate::native_key::Admission>;', 'fn queue_native_key(&mut self,_:crate::native_key::Job)->Result<(),crate::native_key::Admission>; fn queue_native_mouse(&mut self,_:crate::native_mouse::Job)->Result<(),crate::native_key::Admission>;')
    stubs = stubs.replace('#[repr(C,align(4))] struct INPUT_RECORD([u8;20]);', '''
use std::ffi::c_void;
use std::time::{Duration,Instant};
static LAST_DRAG_INJECT:Mutex<Option<Instant>>=Mutex::new(None);
const DRAG_THROTTLE:Duration=Duration::from_millis(16);
const MOUSE_MOVED:u32=1;const MOUSE_EVENT:u16=2;
const ENABLE_MOUSE_INPUT:u32=16;const ENABLE_EXTENDED_FLAGS:u32=128;const ENABLE_QUICK_EDIT_MODE:u32=64;
#[repr(C)] struct COORD {x:i16,y:i16}
#[repr(C)] struct MOUSE_EVENT_RECORD {mouse_position:COORD,button_state:u32,control_key_state:u32,event_flags:u32}
#[repr(C)] struct INPUT_RECORD {event_type:u16,_padding:u16,event:MOUSE_EVENT_RECORD}
fn GetLastError()->u32{0}
fn GetConsoleMode(_: *mut c_void,out:*mut u32)->i32{unsafe{*out=0};1}
fn SetConsoleMode(_: *mut c_void,_:u32)->i32{1}
mod native_mouse_budget {pub const WORKSPACE:usize=2048;}
''')
    text = (source/'src/platform.rs').read_text()
    chunks=[]
    for start,end in [('    pub fn send_mouse_event(', '    /// Query whether the child process'),('    pub fn send_vt_sequence(child_pid:', '    /// Issue #473:')]:
        begin=text.index(start);chunk=text[begin:text.index(end,begin)]
        # Only external declarations are replaced; helper bodies stay original.
        chunk=re.sub(r'\s*#\[link\(name = "kernel32"\)\]\n\s*extern "system" \{[^}]*\}', '', chunk)
        chunks.append(chunk)
    license_text=''.join('// '+line+'\n' for line in (source/'LICENSE').read_text().splitlines())
    out.mkdir()
    mouse_path=source/'src/native_mouse.rs'
    if args.legacy_bool_completion:
        policy=mouse_path.read_text()
        old='expected != 0 && self.called && self.success && self.records == expected'
        assert policy.count(old)==1
        mouse_path=out/'native_mouse.rs'
        mouse_path.write_text(policy.replace(old,'expected != 0 && self.legacy()'))
        (out/'native_mouse_tests.rs').write_bytes((source/'src/native_mouse_tests.rs').read_bytes())
    code=license_text+stubs
    for name in ['native_key','native_mouse']:
        code+='#[path='+json.dumps(str(mouse_path if name=='native_mouse' else source/'src'/(name+'.rs')))+'] mod '+name+';\n'
    code+='\n'.join(chunks)+TESTS
    (out/'main.rs').write_text(code)
    (out/'sources.json').write_text(json.dumps({'source_sha256':{p:hashlib.sha256((source/p).read_bytes()).hexdigest() for p in ['LICENSE','src/platform.rs','src/native_mouse.rs','src/native_key.rs']},'test_only_legacy_bool_completion':args.legacy_bool_completion,'scope':'Original helpers, only external declarations replaced by inert Win32 substitutes; no OS execution, global-console fairness or PID lifetime proof'},indent=2)+'\n')
    subprocess.run(['rustc','--edition','2021','--test',str(out/'main.rs'),'-o',str(out/'check')],check=True,timeout=60)
    subprocess.run([str(out/'check'),'--test-threads=1'],check=True,timeout=60)

if __name__ == '__main__':
    main()
