#!/usr/bin/env python3
"""Register the real partial service only in an isolated, fingerprinted test build."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--capture-delay-ms", type=int, default=0)
    parser.add_argument("--control-delay-ms", type=int, default=0)
    parser.add_argument("--publish-delay-ms", type=int, default=0)
    parser.add_argument("--finish-delay-ms", type=int, default=0)
    parser.add_argument("--watch-poll-delay-ms", type=int, default=0)
    parser.add_argument("--mode-query-delay-ms", type=int)
    parser.add_argument("--mode-handoff-delay-ms", type=int, default=0)
    parser.add_argument("--view-return-delay-ms", type=int, default=0)
    parser.add_argument("--native-write-delay-ms", type=int, default=0)
    parser.add_argument("--copy-prefix-bypass", action="store_true")
    parser.add_argument("--mouse-release-refused", action="store_true", help="test-only known refusal of a real release after written press")
    parser.add_argument("--mouse-no-report", action="store_true", help="test-only native fence with no report for hover/wheel")
    parser.add_argument("--mouse-release-pressure", action="store_true", help="test-only quota saturation from press fence through release fence")
    parser.add_argument("--clipboard-spy",action="store_true",help="test-only metadata counter replacing both native clipboard write implementations")
    parser.add_argument("--copy-effect-bypass",action="store_true",help="negative control; requires isolated clipboard spy")
    parser.add_argument("--copy-binding-bypass",action="store_true",help="negative control; requires isolated clipboard spy")
    parser.add_argument("--copy-interaction",action="store_true",help="test-only scoped copy keys/yank capability; requires --capabilities")
    parser.add_argument("--copy-pointer",action="store_true",help="test-only prepaid copy pointer; requires --copy-interaction")
    parser.add_argument("--copy-context-pressure",action="store_true",help="test-only pool saturation before copy context admission")
    parser.add_argument("--copy-binding-pressure",action="store_true",help="test-only pool saturation before configured copy action")
    parser.add_argument("--copy-release-pressure",action="store_true",help="test-only full native pool after drag view ACK")
    parser.add_argument("--copy-release-prepay-bypass",action="store_true",help="negative control for original release context")
    parser.add_argument("--wheel",action="store_true",help="test-only live-mode semantic wheel; requires --mouse")
    parser.add_argument("--view-resync", action="store_true")
    parser.add_argument("--line-delta", action="store_true")
    parser.add_argument("--view-notify", action="store_true", help="test-only invalidation capability; requires --capabilities")
    parser.add_argument("--mouse", action="store_true", help="test-only program mouse capability; requires --capabilities")
    parser.add_argument("--capabilities", action="store_true", help="test-only capability registration; normal runtime unchanged")
    args = parser.parse_args()
    if args.view_resync and not args.line_delta: parser.error("--view-resync requires --line-delta")
    if args.line_delta and not args.capabilities: parser.error("--line-delta requires --capabilities")
    if args.copy_binding_pressure and not args.copy_interaction:
        parser.error("--copy-binding-pressure requires --copy-interaction")
    if args.view_notify and not args.capabilities:
        parser.error("--view-notify requires --capabilities")
    if args.wheel and not(args.mouse and args.capabilities):parser.error("--wheel requires --mouse and --capabilities")
    if args.copy_pointer and not args.copy_interaction:
        parser.error("--copy-pointer requires --copy-interaction")
    if args.copy_release_pressure and not args.copy_pointer:
        parser.error("--copy-release-pressure requires --copy-pointer")
    if args.copy_release_prepay_bypass and not args.copy_release_pressure:
        parser.error("--copy-release-prepay-bypass requires --copy-release-pressure")
    if args.mouse_release_refused and not args.mouse:
        parser.error("--mouse-release-refused requires --mouse")
    if args.mouse_no_report and not args.mouse:
        parser.error("--mouse-no-report requires --mouse")
    if args.mouse_release_pressure and not args.mouse:
        parser.error("--mouse-release-pressure requires --mouse")
    if (args.copy_effect_bypass or args.copy_binding_bypass) and not (args.clipboard_spy and args.copy_interaction):
        parser.error("copy negative controls require --clipboard-spy and --copy-interaction")
    if args.copy_interaction and not args.capabilities:
        parser.error("--copy-interaction requires --capabilities")
    if args.mouse and not args.capabilities:
        parser.error("--mouse requires --capabilities")
    if not 0 <= args.capture_delay_ms <= 5000:
        parser.error("bounded capture delay required")
    if not 0 <= args.control_delay_ms <= 100:
        parser.error("bounded control delay required")
    if not 0 <= args.publish_delay_ms <= 4000:
        parser.error("bounded result handoff delay required")
    if not 0 <= args.finish_delay_ms <= 1000 or not 0 <= args.watch_poll_delay_ms <= 1000:
        parser.error("bounded failure handoff delay required")
    if args.mode_query_delay_ms is not None and not 0 <= args.mode_query_delay_ms <= 4000:
        parser.error("bounded mode query delay required")
    if not 0 <= args.mode_handoff_delay_ms <= 200 or not 0 <= args.view_return_delay_ms <= 4000:
        parser.error("bounded handoff/view return delay required")
    if args.mode_handoff_delay_ms and args.mode_query_delay_ms is None:
        parser.error("mode preparation fixture required for handoff delay")
    if not 0 <= args.native_write_delay_ms <= 4000:
        parser.error("bounded original native write delay required")
    source, destination = args.source.resolve(), args.destination.resolve()
    manifest = source.parent / "source-manifest.json"
    record = json.loads(manifest.read_text())
    if destination.exists() or destination.is_symlink():
        raise ValueError("fresh isolated destination required")
    for name, digest in record["source_files"].items():
        path = source / name
        if path.is_symlink() or sha(path) != digest:
            raise ValueError("prepared source fingerprint differs")
    root = destination / "psmux-alpha.1"
    shutil.copytree(source, root)
    path = root / "src/server/connection.rs"
    text = path.read_text()
    marker = 'let is_subscription = matches!(line.trim(),'
    if text.count(marker) != 1:
        raise ValueError("fixed authenticated entry seam differs")
    injection = '''// TEST REGISTRATION ONLY. Original AUTH has already succeeded.
if line.trim() == crate::transport_capability::START.trim() {
    crate::transport_endpoint::serve(r, tx, client_id);
    return;
}
'''
    if args.capabilities:
        injection += """// TEST ONLY capability discovery; no production registration.
if line.trim() == crate::transport_capability::QUERY {
    if let Ok(capability) = crate::transport_capability::Features(crate::transport_capability::BASE | 16 | 64 | 128 | """ + str((256 if args.mouse else 0)|(512 if args.copy_interaction else 0)|(1024 if args.copy_pointer else 0)|(2048 if args.wheel else 0)|(4096 if args.view_notify else 0)|(32 if args.line_delta else 0)|(8192 if args.view_resync else 0)) + """).line() {
        let _ = write_stream.write_all(capability.as_bytes());
        let _ = write_stream.flush();
    }
    return;
}
"""
    path.write_text(text.replace(marker, injection + marker, 1))
    if args.copy_pointer or args.wheel or args.view_notify or args.line_delta:
        endpoint = root / "src/transport_endpoint.rs"
        text = endpoint.read_text()
        marker = "Features(BASE | 16 | 64 | 128 | 256 | 512)"
        if text.count(marker) != 1:
            raise ValueError("fixed candidate feature seam differs")
        endpoint.write_text(text.replace(marker, "Features(BASE | 16 | 64 | 128 | 256 | 512"+(" | 1024" if args.copy_pointer else "")+(" | 2048" if args.wheel else "")+(" | 4096" if args.view_notify else "")+(" | 32" if args.line_delta else "")+(" | 8192" if args.view_resync else "")+")", 1))
    if args.copy_binding_pressure:
        path=root/"src/transport_copy_interaction.rs";text=path.read_text()
        marker="    let owner = if starting {"
        if text.count(marker)!=1:raise ValueError("fixed binding admission seam differs")
        injection="""    // TEST ONLY logical quota saturation, after prepaid Context and before action.
    let _asd_binding_pressure=if matches!(action,Action::Key|Action::Text) {
        let pool=crate::transport_memory::global();
        Some(pool.take(crate::transport_memory::LIMIT-pool.used.load(std::sync::atomic::Ordering::Acquire)).unwrap())
    }else{None};
"""
        path.write_text(text.replace(marker,injection+marker,1))
    if args.copy_context_pressure:
        path=root/"src/transport_copy_interaction.rs";text=path.read_text()
        marker="    let context = if "
        if text.count(marker)!=1:raise ValueError("fixed context admission seam differs")
        injection="""    // TEST ONLY: owned quota pressure, no native/host effect or new worker.
    let _asd_pressure=if matches!(action,Action::Key|Action::Text) {
        let pool=crate::transport_memory::global();
        Some(pool.take(crate::transport_memory::LIMIT-pool.used.load(std::sync::atomic::Ordering::Acquire)).unwrap())
    }else{None};
"""
        path.write_text(text.replace(marker,injection+marker,1))
    if args.copy_release_pressure:
        main = root / "src/main.rs"
        main.write_text(main.read_text().replace("mod types;", "mod transport_copy_pressure;\nmod types;", 1))
        (root / "src/transport_copy_pressure.rs").write_text(r'''// ASD MIT. TEST ONLY logical pool pressure; not RSS or fairness evidence.
use crate::transport_memory::{global,Lease,LIMIT};
use std::sync::{Mutex,atomic::{AtomicBool,Ordering}};
static READY:AtomicBool=AtomicBool::new(false);
static HOLD:Mutex<Option<Lease>>=Mutex::new(None);
fn record(phase:&str,used:usize){
 if let Some(path)=std::env::var_os("ASD_COPY_PRESSURE_RECEIPT") {
  use std::io::Write;
  let mut f=std::fs::OpenOptions::new().create(true).append(true).open(path).unwrap();
  assert!(f.metadata().unwrap().len()<256);writeln!(f,"{} {} {}",phase,used,LIMIT).unwrap();
 }
}
pub fn ready(){READY.store(true,Ordering::Release);}
pub fn ack(){
 if !READY.swap(false,Ordering::AcqRel){return}
 let pool=global();let mut hold=HOLD.lock().unwrap();assert!(hold.is_none());
 *hold=Some(pool.take(LIMIT-pool.used.load(Ordering::Acquire)).unwrap());
 assert_eq!(pool.used.load(Ordering::Acquire),LIMIT);record("armed",LIMIT);
}
pub fn admit(){
 let pool=global();let mut hold=HOLD.lock().unwrap();
 if let Some(lease)=hold.as_mut(){
  let extra=LIMIT-pool.used.load(Ordering::Acquire);
  if extra>0{assert!(lease.grow(extra));}
  assert_eq!(pool.used.load(Ordering::Acquire),LIMIT);record("release-admit",LIMIT);
 }
}
pub fn disarm(phase:&str){
 let mut hold=HOLD.lock().unwrap();
 if hold.is_some(){record(phase,global().used.load(Ordering::Acquire));*hold=None;}
}
''')
        path = root / "src/transport_copy_interaction.rs"
        text = path.read_text();marker = "    Ok(Ok(event))"
        if text.count(marker) != 1: raise ValueError("copy result seam differs")
        path.write_text(text.replace(marker, "    if matches!(action, Action::Pointer(1, ..)) { crate::transport_copy_pressure::ready(); }\n" + marker, 1))
        path = root / "src/transport_endpoint_runtime.rs"
        text = path.read_text();marker = "                    state.phase = Phase::Idle;"
        if text.count(marker) != 1: raise ValueError("view ACK seam differs")
        text = text.replace(marker, marker + "\n                    crate::transport_copy_pressure::ack();", 1)
        marker = "                    state.events.consumed(seq)?;"
        if text.count(marker) != 1: raise ValueError("event consume seam differs")
        path.write_text(text.replace(marker, marker + '\n                    crate::transport_copy_pressure::disarm("consumed");', 1))
        path = root / "src/transport_endpoint_state.rs"
        text = path.read_text();marker = "            self.copy_gesture.cancel();"
        if text.count(marker) != 1: raise ValueError("copy close seam differs")
        path.write_text(text.replace(marker, marker + '\n            crate::transport_copy_pressure::disarm("closed");', 1))
        path = root / "src/transport_input_main.rs"
        text = path.read_text();marker = "            match crate::transport_copy::apply("
        if text.count(marker) != 1: raise ValueError("copy admission seam differs")
        path.write_text(text.replace(marker, "            if r.input.copy.is_some_and(|v| matches!(v.action, crate::transport_copy_schema::Action::Pointer(2, ..))) { crate::transport_copy_pressure::admit(); }\n" + marker, 1))
        if args.copy_release_prepay_bypass:
            path = root / "src/transport_copy_effect.rs"
            text = path.read_text();marker = "run_owned(source, shared, request, Some(prepaid), None, work)"
            if text.count(marker) != 1: raise ValueError("prepaid release seam differs")
            path.write_text(text.replace(marker, "run_owned(source, shared, request, None, None, work)", 1))
    if args.mouse_release_refused:
        mouse = root / "src/transport_mouse_rpc.rs"
        text = mouse.read_text()
        marker = "let (start, actual_snapshot) = if event.action == Action::Release {"
        if text.count(marker) != 1:
            raise ValueError("fixed release handoff seam differs")
        mouse.write_text(text.replace(marker,'''// TEST ONLY known no-write refusal; preserve actual written press.
        if event.action==Action::Release {return Ok(Submission::Rejected("native-capacity"));}
'''+marker,1))
    if args.mouse_no_report:
        mouse = root / "src/transport_mouse_rpc.rs"
        text = mouse.read_text()
        marker = "let result = crate::native_mode::with_snapshot(actual_snapshot, || {"
        if text.count(marker) != 1:
            raise ValueError("fixed mouse native handoff seam differs")
        mouse.write_text(text.replace(marker,marker+'''
// TEST ONLY original native fence, zero queued reports for these categories.
        if matches!(event.action,Action::Hover|Action::WheelUp|Action::WheelDown) {return Ok::<_,std::io::Error>(());}
''',1))
    if args.mouse_release_pressure:
        main = root / "src/main.rs"
        main.write_text(main.read_text().replace("mod types;", "mod transport_mouse_pressure;\nmod types;",1))
        (root / "src/transport_mouse_pressure.rs").write_text(r'''// TEST ONLY finite token pressure; not physical memory or latency evidence.
use crate::transport_input::mouse::Action;
use crate::transport_memory::{global,Lease,LIMIT};
use std::sync::{Mutex,atomic::Ordering};
static HOLDS:Mutex<[Option<Lease>;2]>=Mutex::new([None,None]);
fn record(phase:&str,used:usize){
 if let Some(path)=std::env::var_os("ASD_MOUSE_PRESSURE_RECEIPT") {
  use std::io::Write;
  let mut file=std::fs::OpenOptions::new().create(true).append(true).open(path).unwrap();
  assert!(file.metadata().unwrap().len()<256);
  writeln!(file,"{} {} {}",phase,used,LIMIT).unwrap();
 }
}
pub fn admit(){
 let pool=global();let mut holds=HOLDS.lock().unwrap();
 assert!(holds[0].is_some()&&holds[1].is_none());
 let remaining=LIMIT-pool.used.load(Ordering::Acquire);
 holds[1]=Some(pool.take(remaining).expect("test release admission pressure"));
 assert_eq!(pool.used.load(Ordering::Acquire),LIMIT);
 record("release-admission",LIMIT);
}
pub fn retired(action:Option<Action>){
 let pool=global();let mut holds=HOLDS.lock().unwrap();
 match action {
  Some(Action::Press)=>{
   assert!(holds[0].is_none());
   let remaining=LIMIT-pool.used.load(Ordering::Acquire);
   holds[0]=Some(pool.take(remaining).expect("test press pressure"));
   assert_eq!(pool.used.load(Ordering::Acquire),LIMIT);record("press",LIMIT);
  },
  Some(Action::Release)=>{
   assert!(holds[0].is_some()&&holds[1].is_some());
   record("release-retired",pool.used.load(Ordering::Acquire));
   *holds=[None,None];
  }, _=>{},
 }
}
''')
        rpc = root / "src/transport_input_rpc.rs"
        text = rpc.read_text()
        marker = "impl Pending {"
        method = '''pub fn test_mouse_action(&self)->Option<crate::transport_input::mouse::Action>{
 if self.result.is_some_and(|(reason,_)|reason=="input_written") {self.gesture.map(|(_,action)|action)} else {None}
}
'''
        if text.count(marker) != 1:
            raise ValueError("fixed Pending seam differs")
        rpc.write_text(text.replace(marker,marker+"\n"+method,1))
        runtime = root / "src/transport_input_runtime.rs"
        text = runtime.read_text()
        for marker,injection in [
            ("if releasing && input.encoded > 4096 {", "if releasing {crate::transport_mouse_pressure::admit();}\n"),
            ("let p = slot.take().unwrap();", "let pressure_action=p.test_mouse_action();\n"),
            ("self.retired_bytes = total;", None),
        ]:
            if text.count(marker) != 1:
                raise ValueError("fixed pressure seam differs: "+marker)
            text=text.replace(marker, marker+"\ndrop(p);crate::transport_mouse_pressure::retired(pressure_action);" if injection is None else injection+marker,1)
        runtime.write_text(text)
    if args.capture_delay_ms:
        rpc = root / "src/transport_endpoint_rpc.rs"
        text = rpc.read_text()
        marker = "pub fn handle(app: &mut AppState, mut r: Box<Request>) -> bool {"
        if text.count(marker) != 1:
            raise ValueError("fixed capture seam differs")
        injection = ("\n// TEST ONLY: stall actual Main, never replace capture or socket service.\n"
                     "if !r.first && matches!(r.step, crate::transport_encode_work::Step::Capture) { std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.capture_delay_ms) + ")); }\n")
        rpc.write_text(text.replace(marker, marker + injection, 1))
    if args.control_delay_ms:
        io_source = root / "src/transport_endpoint_io.rs"
        text = io_source.read_text()
        marker = "        if result.is_err() {"
        if text.count(marker) != 1:
            raise ValueError("fixed output seam differs")
        injection = ("        // TEST ONLY: delay the original control writer after a full record.\n"
                     "        if kind == Kind::Control && result.is_ok() { std::thread::sleep("
                     "Duration::from_millis(" + str(args.control_delay_ms) + ")); }\n")
        io_source.write_text(text.replace(marker, injection + marker, 1))
    if args.publish_delay_ms:
        rpc = root / "src/transport_endpoint_rpc.rs"
        text = rpc.read_text()
        marker = "let _ = r.info.value.set(Ok(info));"
        if text.count(marker) != 1:
            raise ValueError("fixed metadata/result handoff seam differs")
        injection = ("\n// TEST ONLY: Cell alone must not retire the capture timer.\n"
                     "if !r.first { std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.publish_delay_ms) + ")); }\n")
        rpc.write_text(text.replace(marker, marker + injection, 1))
    if args.finish_delay_ms:
        runtime = root / "src/transport_endpoint_runtime.rs"
        text = runtime.read_text()
        marker = "shared.finish(result.err());"
        if text.count(marker) != 2:
            raise ValueError("fixed original reader/writer completion seams differ")
        injection = ("// TEST ONLY: pause before outer completion, not the native result.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.finish_delay_ms) + "));\n")
        runtime.write_text(text.replace(marker, injection + marker))
    if args.watch_poll_delay_ms:
        watcher = root / "src/transport_endpoint_watch.rs"
        text = watcher.read_text()
        marker = "let generation = shared.wake.generation();"
        if text.count(marker) != 1:
            raise ValueError("fixed supervisor scheduling seam differs")
        injection = ("\n// TEST ONLY: let original writer observe the real result first.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.watch_poll_delay_ms) + "));\n")
        watcher.write_text(text.replace(marker, marker + injection, 1))
    if args.mode_query_delay_ms is not None:
        planner = root / "src/transport_input_prepare.rs"
        text = planner.read_text()
        if text.count("cfg!(windows)") != 1:
            raise ValueError("fixed mode preparation gate differs")
        planner.write_text(text.replace("cfg!(windows)", "true", 1))
        pane = root / "src/pane.rs"
        text = pane.read_text()
        marker = "fn console_mode_query(pid:u32)->Option<u32> {"
        if text.count(marker) != 1:
            raise ValueError("fixed original mode query seam differs")
        injection = ("\n// TEST ONLY: original worker waits; actual API is unchanged.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.mode_query_delay_ms) + "));\n")
        pane.write_text(text.replace(marker, marker + injection, 1))
    if args.mode_handoff_delay_ms:
        path = root / "src/transport_input_main.rs"
        text = path.read_text()
        marker = "Ok(StartPhase::Query(ticket)) => {"
        if text.count(marker) != 1:
            raise ValueError("fixed preparing handoff seam differs")
        injection = ("\n// TEST ONLY: native query is ready before Main transfers the Box.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.mode_handoff_delay_ms) + "));\n")
        path.write_text(text.replace(marker, marker + injection, 1))
    if args.view_return_delay_ms:
        path = root / "src/transport_endpoint_runtime.rs"
        text = path.read_text()
        marker = "        self.offset = end;"
        if text.count(marker) != 1:
            raise ValueError("fixed original view record return seam differs")
        injection = ("        // TEST ONLY: last complete view bytes are visible; original call has not returned.\n"
                     "        if end == self.view.len() {std::thread::sleep(Duration::from_millis("
                     + str(args.view_return_delay_ms) + "));}\n")
        path.write_text(text.replace(marker, injection + marker, 1))
    if args.native_write_delay_ms:
        path = root / "src/pane.rs"
        text = path.read_text()
        marker = "                        if let Err(error) = inner.write_all(&buf) {"
        if text.count(marker) != 1:
            raise ValueError("fixed original native byte write seam differs")
        injection = ("                        // TEST ONLY: public one-byte fixture; original write still runs.\n"
                     "                        if buf.as_slice() == b\"Z\" {\n"
                     "                            if let Some(path) = std::env::var_os(\"ASD_TEST_NATIVE_WRITE_ENTERED\") { let _ = std::fs::write(path, b\"\"); }\n"
                     "                            std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.native_write_delay_ms) + "));\n                        }\n")
        path.write_text(text.replace(marker, injection + marker, 1))
        text = path.read_text()
        marker = '                        crate::pty_trace::mark("w", 0, &buf);'
        if text.count(marker) != 1:
            raise ValueError("fixed original native flush completion seam differs")
        injection = ("                        if buf.as_slice() == b\"Z\" {\n"
                     "                            if let Some(path) = std::env::var_os(\"ASD_TEST_NATIVE_WRITE_ENTERED\") { let _ = std::fs::write(std::path::PathBuf::from(path).with_extension(\"done\"), b\"\"); }\n"
                     "                        }\n")
        path.write_text(text.replace(marker, injection + marker, 1))
    if args.copy_prefix_bypass:
        path = root / "src/transport_input_runtime.rs"
        text = path.read_text()
        marker = "        if first.mutation\n"
        if text.count(marker) != 1:
            raise ValueError("fixed mutation prefix seam differs")
        injection = "            && !first.dispatch.as_ref().is_some_and(|r| r.changes_copy())\n"
        path.write_text(text.replace(marker, marker + injection, 1))
    if args.clipboard_spy:
        path=root/"src/clipboard.rs"
        text=path.read_text()
        import re
        matches=list(re.finditer(r"pub fn copy_to_system_clipboard\([^)]*\)\s*\{",text))
        if len(matches)!=2:
            raise ValueError("native clipboard spy seam differs")
        body="""pub fn copy_to_system_clipboard(_text: &str) {
 static COUNT:std::sync::atomic::AtomicU64=std::sync::atomic::AtomicU64::new(0);
 let n=COUNT.fetch_add(1,std::sync::atomic::Ordering::SeqCst)+1;
 assert!(n<=1024,"bounded clipboard spy exceeded");
 if let Some(path)=std::env::var_os("ASD_COPY_CLIPBOARD_RECEIPT") {
  std::fs::write(path,format!("{}\\n",n)).expect("owned metadata receipt");
 }
}"""
        for match in reversed(matches):
            end=match.end();depth=1
            while depth and end<len(text):
                depth += (text[end]=="{")-(text[end]=="}")
                end+=1
            if depth:raise ValueError("native clipboard body differs")
            text=text[:match.start()]+body+text[end:]
        path.write_text(text)
    if args.copy_effect_bypass:
        path=root/"src/copy_mode.rs";text=path.read_text()
        marker="    if let Some(result)=crate::transport_copy_effect::finish_yank(&text){return result;}\n"
        if text.count(marker)!=2:raise ValueError("copy effect negative seam differs")
        path.write_text(text.replace(marker,""))
    if args.copy_binding_bypass:
        path=root/"src/input.rs";text=path.read_text()
        marker="    if let Some(handled)=crate::transport_copy_interaction::binding(app,action){return handled}\n"
        if text.count(marker)!=1:raise ValueError("copy binding negative seam differs")
        path.write_text(text.replace(marker,""))
    files = {p.relative_to(root).as_posix(): sha(p)
             for p in sorted(root.rglob("*")) if p.is_file()}
    result = {"fixture_only": True, "wheel_advertised":args.wheel, "copy_pointer":args.copy_pointer,"copy_context_pressure":args.copy_context_pressure, "copy_release_pressure":args.copy_release_pressure, "copy_release_prepay_bypass":args.copy_release_prepay_bypass, "clipboard_spy":args.clipboard_spy,"copy_effect_bypass":args.copy_effect_bypass,"copy_binding_bypass":args.copy_binding_bypass,"copy_interaction":args.copy_interaction, "base_manifest_sha256": sha(manifest),
              "source_files": files, "original_authentication_retained": True,
              "mouse_release_refused": args.mouse_release_refused, "mouse_no_report": args.mouse_no_report, "mouse_release_pressure": args.mouse_release_pressure, "mouse_advertised": args.mouse, "capability_advertised": args.capabilities, "product_entry_registered": False,
              "test_entry_registered":True,
              "service_implementation_replaced": False,
              "capture_delay_ms": args.capture_delay_ms,
              "control_delay_ms": args.control_delay_ms}
    result["publish_delay_ms"] = args.publish_delay_ms
    result["finish_delay_ms"] = args.finish_delay_ms
    result["watch_poll_delay_ms"] = args.watch_poll_delay_ms
    result["mode_query_delay_ms"] = args.mode_query_delay_ms
    result["mode_handoff_delay_ms"] = args.mode_handoff_delay_ms
    result["view_return_delay_ms"] = args.view_return_delay_ms
    result["native_write_delay_ms"] = args.native_write_delay_ms
    result["copy_prefix_bypass"] = args.copy_prefix_bypass
    result["view_resync_advertised"] = args.view_resync
    result["line_delta_advertised"] = args.line_delta
    result["copy_binding_pressure"] = args.copy_binding_pressure
    result["view_notify_advertised"] = args.view_notify
    (destination / "source-manifest.json").write_text(json.dumps(result, indent=2) + "\n")
    print(root)


if __name__ == "__main__":
    main()
