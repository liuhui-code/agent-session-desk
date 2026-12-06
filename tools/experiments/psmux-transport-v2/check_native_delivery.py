#!/usr/bin/env python3
"""Test exact pane-writer source with controlled sinks and one owned Unix PTY."""
import argparse
import hashlib
import json
import re
from pathlib import Path
import shutil
import subprocess

HERE = Path(__file__).resolve().parent


def between(text, start, end):
    begin = text.index(start)
    return text[begin:text.index(end, begin)]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--target-dir", type=Path, required=True)
    args = parser.parse_args()
    source, out = args.source.resolve(), args.destination.resolve()
    if out.exists() or out.is_symlink():
        parser.error("fresh isolated destination required")
    pane = (source / "src/pane.rs").read_text()
    input_source = (source / "src/input.rs").read_text()
    declarations = between(pane, "struct QueuedPaneWriter {", "/// Records per `WriteConsoleInputW`")
    worker = between(pane, "pub fn spawn_pane_write_queue(", "/// Cached resolved shell path")
    coalesce = next(line for line in pane.splitlines() if "pub(crate) const WRITE_COALESCE_MAX:" in line)
    remainder = between(input_source, "pub(crate) fn write_paste_remainder(", "/// Send pasted text to the active pane")
    slice_limit = next(line for line in input_source.splitlines() if "pub(crate) const PASTE_SLICE:" in line)
    queue = "use std::sync::{Arc,atomic::{AtomicBool,Ordering}};\n" + declarations
    queue += coalesce + "\nfn console_paste_injector() -> PasteInjector { Arc::new(|_,_,_|PasteInjectResult{consumed:0,complete:false}) }\n" + worker
    queue += '\nfn console_key_injector(_: &crate::native_key::Job)->crate::native_key::Attempt {panic!("console source outside native queue probe")}\n'
    queue += '\nfn console_interrupt_router(_:u32)->crate::native_interrupt::Attempt {panic!("interrupt source outside native queue probe")}\n'
    queue += '\nfn console_mode_query(_:u32)->Option<u32> {panic!("mode query outside native queue probe")}\n'
    queue += '\nfn console_mouse_injector(_: &crate::native_mouse::Job)->crate::native_mouse::Attempt {panic!("mouse source outside native queue probe")}\n'
    modules = ("transport_mouse_gestures", "input_admission", "native_mouse_release", "native_mouse", "native_mouse_budget", "reply_flow", "reply_cell", "reply_payload", "view_slot", "reply_line", "transport_io_observation", "transport_memory", "native_paste_budget", "native_key", "native_interrupt", "native_mode",
               "delivery_ledger", "wire_record", "transport_identity", "native_payload", "input_observation", "transport_scope")
    lib = '#![allow(dead_code)]\n'
    lib += ''.join('#[path=' + json.dumps(str(source / "src" / (m + ".rs"))) + ']\nmod ' + m + ';\n' for m in modules)
    lib += 'mod pane;\nmod input;\n'
    # Queue tests leave event_source=None. Refuse any accidental source use,
    # rather than simulating a successful event subscription or publication.
    lib += """
mod event_source {
    pub struct Source;
    impl Source {
        pub fn new(_:crate::transport_scope::Scope,_:bool)->Result<std::sync::Arc<Self>,crate::wire_record::Error>{
            Err(crate::wire_record::Error::new("probe","event-not-exercised",0,0))
        }
        pub fn policy(&self,_:bool){panic!("event outside native-input probe");}
        pub fn retire(&self){panic!("event outside native-input probe");}
        pub fn unsubscribe(&self,_:crate::transport_identity::Epoch){panic!("event outside native-input probe");}
    }
}
"""
    lib += 'mod pty_trace {pub fn mark(_: &str,_:usize,_:&[u8]){}}\n'
    lib += 'mod debug_log {pub fn input_log(_: &str,_:&str){}}\n'
    lib += '#[cfg(test)]\nmod native_queue_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_epoch_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_payload_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_paste_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_key_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_interrupt_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_mode_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_mouse_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_mouse_release_contract_tests;\n'
    lib += '#[cfg(test)]\nmod native_mouse_release_scope_tests;\n'
    lib += '#[cfg(all(test,unix))]\nmod native_pty_delivery_tests;\n'
    out.mkdir()
    (out / "src").mkdir()
    cargo = '[package]\nname="asd-native-delivery"\nversion="0.0.0"\nedition="2021"\n'
    cargo += '[target.\'cfg(unix)\'.dependencies]\nportable_pty={package="portable-pty-psmux",path=' + json.dumps(str(source / "crates/portable-pty-psmux")) + '}\n'
    cargo += '[target.\'cfg(windows)\'.dependencies]\nwindows-sys={version="=0.61.2",features=["Win32_Foundation","Win32_Security_Cryptography"]}\n'
    (out / "Cargo.toml").write_text(cargo)
    (out / "src/lib.rs").write_text(lib)
    (out / "src/pane.rs").write_text(queue)
    (out / "src/input.rs").write_text(slice_limit + "\n" + remainder)
    shutil.copyfile(HERE / "native_queue_contract_tests.rs", out / "src/native_queue_contract_tests.rs")
    shutil.copyfile(HERE / "native_epoch_contract_tests.rs", out / "src/native_epoch_contract_tests.rs")
    shutil.copyfile(HERE / "native_payload_contract_tests.rs", out / "src/native_payload_contract_tests.rs")
    shutil.copyfile(HERE / "native_paste_contract_tests.rs", out / "src/native_paste_contract_tests.rs")
    shutil.copyfile(HERE / "native_key_contract_tests.rs", out / "src/native_key_contract_tests.rs")
    shutil.copyfile(HERE / "native_interrupt_contract_tests.rs", out / "src/native_interrupt_contract_tests.rs")
    shutil.copyfile(HERE / "native_mouse_release_scope_tests.rs", out / "src/native_mouse_release_scope_tests.rs")
    shutil.copyfile(HERE / "native_mouse_release_contract_tests.rs", out / "src/native_mouse_release_contract_tests.rs")
    shutil.copyfile(HERE / "native_mouse_contract_tests.rs", out / "src/native_mouse_contract_tests.rs")
    shutil.copyfile(HERE / "native_mode_contract_tests.rs", out / "src/native_mode_contract_tests.rs")
    shutil.copyfile(HERE / "native_pty_delivery_tests.rs", out / "src/native_pty_delivery_tests.rs")
    paths = [source / "src/pane.rs", source / "src/input.rs"]
    paths += [source / "src" / (m + ".rs") for m in modules]
    record = {"source_sha256": {str(p.relative_to(source)): hashlib.sha256(p.read_bytes()).hexdigest() for p in paths},
              "fixture_sha256": hashlib.sha256((HERE / "native_queue_contract_tests.rs").read_bytes()).hexdigest(),
              "pty_fixture_sha256": hashlib.sha256((HERE / "native_pty_delivery_tests.rs").read_bytes()).hexdigest(),
              "epoch_fixture_sha256": hashlib.sha256((HERE / "native_epoch_contract_tests.rs").read_bytes()).hexdigest(),
              "payload_fixture_sha256": hashlib.sha256((HERE / "native_payload_contract_tests.rs").read_bytes()).hexdigest(),
              "paste_fixture_sha256": hashlib.sha256((HERE / "native_paste_contract_tests.rs").read_bytes()).hexdigest(),
              "key_fixture_sha256": hashlib.sha256((HERE / "native_key_contract_tests.rs").read_bytes()).hexdigest(),
              "interrupt_fixture_sha256": hashlib.sha256((HERE / "native_interrupt_contract_tests.rs").read_bytes()).hexdigest(),
              "release_scope_fixture_sha256": hashlib.sha256((HERE / "native_mouse_release_scope_tests.rs").read_bytes()).hexdigest(),
              "release_fixture_sha256": hashlib.sha256((HERE / "native_mouse_release_contract_tests.rs").read_bytes()).hexdigest(),
              "mouse_fixture_sha256": hashlib.sha256((HERE / "native_mouse_contract_tests.rs").read_bytes()).hexdigest(),
              "mode_fixture_sha256": hashlib.sha256((HERE / "native_mode_contract_tests.rs").read_bytes()).hexdigest(),
              "scope": "exact queue/remainder; controlled Write/injector plus owned Unix shell PTY; no Windows API; event source explicitly not exercised", "raw_terminal_data": False}
    (out / "sources.json").write_text(json.dumps(record, indent=2) + "\n")
    subprocess.run(["cargo", "generate-lockfile", "--offline", "--manifest-path", str(out / "Cargo.toml")], check=True, timeout=60)
    def registry_versions(path):
        found = set()
        for package in path.read_text().split('[[package]]')[1:]:
            if 'source = "registry+' not in package:
                continue
            values = [re.search(r'^' + key + r' = "([^"]+)"$', package, re.M).group(1)
                      for key in ("name", "version", "checksum")]
            found.add(tuple(values))
        return found
    versions = registry_versions(out / "Cargo.lock")
    if not versions.issubset(registry_versions(source / "Cargo.lock")):
        raise ValueError("Harness resolved a dependency outside fixed backend lock")
    (out / "dependency-verification.json").write_text(json.dumps({"registry_dependencies": len(versions),
        "all_name_version_checksum_match_fixed_backend": True}, indent=2) + "\n")
    result = subprocess.run(["cargo", "test", "--offline", "--locked", "--manifest-path", str(out / "Cargo.toml"),
                             "--target-dir", str(args.target_dir), "--", "--test-threads=1"], timeout=120)
    raise SystemExit(result.returncode)


if __name__ == "__main__":
    main()
