"""Run fixed pure paste/route code on this host, never Windows APIs or sessions."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess

EXPECTED = "34590d90d373831716a9b6d37b8f04dc25587f022f5fd2823ec8948b53602ecd"
p = argparse.ArgumentParser()
p.add_argument("--input-rs", type=Path, required=True)
p.add_argument("--output", type=Path, required=True)
a = p.parse_args()
raw = a.input_rs.read_bytes()
if hashlib.sha256(raw).hexdigest() != EXPECTED:
    raise SystemExit("Fixed published input.rs hash mismatch")
a.output.mkdir()
spec = importlib.util.spec_from_file_location("fixed_extract", Path(__file__).with_name("extract_and_probe.py"))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
text = raw.decode("utf-8")
chunks = ["// Extracted psmux functions: MIT; third_party/psmux/LICENSE.\n#![allow(dead_code)]\n",
          "const PASTE_SLICE: usize = 64*1024;\nconst PASTE_PIPE_BRACKET_MIN_BUILD: u32 = 22523;\n",
          "#[derive(Debug,PartialEq,Eq)] enum PasteRoute { Pipe, Inject }\n"]
provenance = {"input_sha256": EXPECTED, "windows_api_executed": False, "functions": []}
for name in ["choose_paste_route", "write_paste_parts"]:
    body, line = module.extract(text, name)
    chunks.append(body)
    provenance["functions"].append({"function": name, "line": line,
                                   "sha256": hashlib.sha256(body.encode()).hexdigest()})
chunks.append(r'''
#[test] fn paste_mode_and_normalization() {
 for bracket in [false,true] { for normalize in [false,true] {
  let mut out = Vec::new();
  let (open,close):(&[u8],&[u8]) = if bracket {(b"\x1b[200~",b"\x1b[201~")} else {(b"",b"")};
  let input="中文\r\nline\nnext\tend".as_bytes();
  assert!(write_paste_parts(&mut out,open,input,close,normalize));
  let mut want=open.to_vec();
  want.extend_from_slice(if normalize {"中文\rline\rnext\tend".as_bytes()} else {input});
  want.extend_from_slice(close);
  assert_eq!(out,want); // Exactly one bracket pair, no appended Enter.
 }}
}
#[test] fn paste_routes() {
 for bracket in [false,true] { for build in [None,Some(19045),Some(26100)] {
 for vt in [false,true] {for forced in [None,Some(false),Some(true)] {for supplied in [false,true] {
  let got=choose_paste_route(bracket,build,vt,forced,supplied);
  let inject=bracket&&vt&&forced!=Some(false)&&(forced==Some(true)||(!supplied&&build==Some(19045)));
  assert_eq!(got,if inject {PasteRoute::Inject} else {PasteRoute::Pipe});
 }}}}}
}
#[test] fn large_crlf_crosses_slice_without_duplicate_or_missing_bytes() {
 let input="x".repeat(PASTE_SLICE-1)+"\r\n中文";
 let mut out=Vec::new();
 assert!(write_paste_parts(&mut out,b"\x1b[200~",input.as_bytes(),b"\x1b[201~",true));
 assert_eq!(out,[b"\x1b[200~".as_slice(),"x".repeat(PASTE_SLICE-1).as_bytes(),"\r中文".as_bytes(),b"\x1b[201~".as_slice()].concat());
}
''')
source = a.output / "probe.rs"
source.write_text("\n".join(chunks))
(a.output / "provenance.json").write_text(json.dumps(provenance, indent=2)+"\n")
exe = a.output / "probe"
build = subprocess.run(["rustc", "--edition=2021", "--test", str(source), "-o", str(exe)], capture_output=True, text=True)
(a.output / "build.txt").write_text(build.stdout+build.stderr)
if build.returncode:
    raise SystemExit(build.returncode)
result = subprocess.run([str(exe), "--nocapture"], capture_output=True, text=True)
(a.output / "result.txt").write_text(result.stdout+result.stderr)
print(result.stdout)
raise SystemExit(result.returncode)
