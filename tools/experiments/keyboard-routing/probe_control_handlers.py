"""Execute fixed handler arms on the host; no backend or Windows API."""
import argparse
import json
from pathlib import Path
import subprocess
import zipfile

from extract_and_probe import ARCHIVE_SHA, INPUT, SERVER, extract, sha


def run(archive, output):
    raw = archive.read_bytes()
    if sha(raw) != ARCHIVE_SHA:
        raise ValueError("Published archive differs")
    output.mkdir()  # Preserve earlier attempts, including harness failures.
    parts = []
    with zipfile.ZipFile(archive) as z:
        source = {name: z.read(name) for name in [INPUT, SERVER]}

    def section(member, start, end):
        text = source[member].decode()
        a = text.index(start)
        b = text.index(end, a + len(start))
        body = text[a:b]
        parts.append({"member": member, "member_sha256": sha(source[member]),
                      "line": text[:a].count("\n") + 1, "part_sha256": sha(body.encode())})
        return body

    def function(name):
        body, line = extract(source[INPUT].decode(), name)
        parts.append({"member": INPUT, "member_sha256": sha(source[INPUT]),
                      "function": name, "line": line, "part_sha256": sha(body.encode())})
        return body

    plural_space = section(SERVER, '                                "C-Space" |',
                           '                                s if s.starts_with("C-") =>')
    plural_ctrl = section(SERVER, '                                s if s.starts_with("C-") =>',
                          '                                s if s.starts_with("M-") =>')
    plural_alt = section(SERVER, '                                s if s.starts_with("M-") =>',
                         '                                _ =>')
    single_shift = section(INPUT, '            s if (s.starts_with("C-S-") || s.starts_with("c-s-"))',
                           '            // Ctrl+Shift+<punctuation/digit>')
    single_space = section(INPUT, '            "C-Space" |',
                           '            s if s.starts_with("C-") &&')
    copy_cancel = section(INPUT, '            "C-c" | "c-c" => {\n                exit_copy_mode(app);',
                          '            "C-g" |')
    meta_escape = section(INPUT, '            s if is_meta_escape_name(s) =>',
                          '            "up" =>')
    ctrl_map = function("ctrl_char_send_keys_byte")
    cursor = function("csi_cursor_to_ss3")
    meta_name = function("is_meta_escape_name")
    code = '''// Fixed psmux MIT excerpts; see third_party/psmux/LICENSE.
// Non-Windows host: cfg(windows) blocks are NOT executed or type checked.
// Surrounding state/writers are API doubles. No complete server loop.
#![allow(dead_code)]
use std::io::Write;
fn send_text_to_active(app:&mut Vec<u8>,s:&str)->std::io::Result<()>{app.extend(s.as_bytes());Ok(())}
struct Pane {writer:Vec<u8>}
fn write_key_seq(p:&mut Pane,s:&[u8]){p.writer.extend(s);}
fn exit_copy_mode(app:&mut bool){*app=false;}
'''
    code += ctrl_map + "\n" + cursor + "\n" + meta_name
    code += '\nmod input{pub use super::ctrl_char_send_keys_byte;}\n'
    code += 'fn plural_result(k:&str)->std::io::Result<Vec<u8>>{let mut app=vec![];for key in [k]{let key_upper=key.to_uppercase();match key_upper.as_str(){'
    code += plural_space + plural_ctrl + plural_alt + '_=>{}}}Ok(app)}\n'
    code += 'fn plural(k:&str)->Vec<u8>{plural_result(k).unwrap()}\n'
    code += 'fn single(k:&str)->Vec<u8>{let mut storage=Pane{writer:vec![]};let p=&mut storage;match k{'
    code += single_shift + single_space + meta_escape + '_=>{}}std::mem::take(&mut p.writer)}\n'
    code += 'fn copy_key(k:&str,app:&mut bool){match k{' + copy_cancel + '_=>{}}}\n'
    code += r'''
#[test]fn shifted_letter_selects_original_letter(){
 assert_eq!(plural("C-S-c"),b"\x13");assert_eq!(single("C-S-c"),b"\x03");
 assert_eq!(single("C-S-a"),b"\x01");assert_eq!(single("C-S-z"),b"\x1a");
 println!("plural C-S-c=13; single C-S-c=03; native Windows branch unexecuted");
}
#[test]fn space_selects_nul(){
 assert_eq!(plural("C-Space"),b"\x13");assert_eq!(single("C-Space"),b"\0");
 println!("plural C-Space=13; single C-Space=00; record-reader gate unexecuted");
}
#[test]fn alt_shift_does_not_select_s(){
 assert_eq!(plural("M-S-b"),b"\x1bS");assert_eq!(plural("M-B"),b"\x1bB");
}
#[test]fn ctrl_c_and_punctuation(){
 assert_eq!(plural("C-c"),b"\x03");assert_eq!(plural("C-/"),b"\x1f");
 assert_eq!(plural("C-\\"),b"\x1c");assert_eq!(plural("C-?"),b"\x7f");
}
#[test]fn current_cursor_mode_changes_encoding(){
 assert_eq!(csi_cursor_to_ss3(b"\x1b[A",false),None);
 assert_eq!(csi_cursor_to_ss3(b"\x1b[A",true),Some(*b"\x1bOA"));
 assert_eq!(csi_cursor_to_ss3(b"\x1b[A",false),None);
 assert_eq!(csi_cursor_to_ss3(b"\x1b[1;5D",true),None);
}
#[test]fn copy_cancel_arm_does_not_send_to_pane(){
 let mut active=true;copy_key("c-c",&mut active);assert!(!active);
}
#[test]fn alt_escape_uses_two_escapes_not_a_letter(){
 assert_eq!(plural("M-Escape"),b"\x1bE");assert_eq!(single("M-Escape"),b"\x1b\x1b");
}
'''
    (output / "probe.rs.txt").write_text(code)
    # Use .rs for rustc without treating the archived .txt as a crate name.
    cmd = ["rustc", "--crate-name", "fixed_control_probe", "--edition=2021", "--test",
           str(output / "probe.rs.txt"), "-o", str(output / "probe")]
    build = subprocess.run(cmd, capture_output=True, text=True)
    (output / "build.txt").write_text(build.stdout + build.stderr)
    result = None
    if build.returncode == 0:
        result = subprocess.run([str(output / "probe"), "--nocapture", "--test-threads=1"],
                                capture_output=True, text=True)
        (output / "result.txt").write_text(result.stdout + result.stderr)
    receipt = {"archive_sha256": ARCHIVE_SHA, "parts": parts, "probe_sha256": sha(code.encode()),
               "build_exit": build.returncode, "test_exit": None if result is None else result.returncode,
               "rustc": subprocess.check_output(["rustc", "--version"], text=True).strip(),
               "windows_api_executed": False,
               "scope": "Exact selected arms/functions; non-Windows host cfg, API doubles, not a server/ConPTY"}
    (output / "provenance.json").write_text(json.dumps(receipt, indent=2) + "\n")
    if build.returncode != 0 or result is None or result.returncode != 0:
        raise RuntimeError("Probe failed; inspect preserved build/result")
    print(json.dumps(receipt, indent=2))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    run(args.archive, args.output)
