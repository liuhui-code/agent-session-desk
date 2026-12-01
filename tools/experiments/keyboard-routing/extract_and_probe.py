"""Probe exact, pure functions from the published source; no Windows APIs."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import zipfile

ARCHIVE_SHA = "536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767"
INPUT = "psmux-alpha.1/src/input.rs"
PLATFORM = "psmux-alpha.1/src/platform.rs"
SERVER = "psmux-alpha.1/src/server/mod.rs"
FUNCTIONS = {
    INPUT: ["parse_modified_special_key", "encode_fkey", "ctrl_char_send_keys_byte",
            "win32_input_key_seq", "named_key_record", "write_named_key_as_record", "write_pane_input"],
    PLATFORM: ["is_shell_exe", "is_system_exe", "broadcast_can_reach_foreground"],
}


def sha(data):
    return hashlib.sha256(data).hexdigest()


def extract(text, name, module=False):
    declaration = ("mod " + name + r" \{") if module else ("fn " + name + r"\(")
    match = re.search(r"(?m)^[ \t]*(?:pub(?:\(crate\))? )?" + declaration, text)
    if match is None:
        raise ValueError("Missing fixed source function: " + name)
    start = text.index("{", match.start())
    depth = 0
    for pos in range(start, len(text)):
        depth += (text[pos] == "{") - (text[pos] == "}")
        if depth == 0:
            body = text[match.start():pos + 1]
            return body, text[:match.start()].count("\n") + 1
    raise ValueError("Unterminated fixed source function")


def run(archive, output):
    raw = archive.read_bytes()
    if sha(raw) != ARCHIVE_SHA:
        raise ValueError("Published source archive differs; no probe generated")
    output.mkdir()  # Never overwrite a previous result.
    provenance = {"archive_sha256": sha(raw), "windows_api_executed": False,
                  "windows_cfg": "pure encoding branches only; host executable", "functions": []}
    chunks = ["// Psmux functions: MIT, preserved from the published source archive.\n"
              "// See third_party/psmux/LICENSE; functions below are extracted unchanged.\n"
              "#![allow(dead_code)]\n"]
    with zipfile.ZipFile(archive) as source:
        server = source.read(SERVER)
        text = server.decode("utf-8")
        literals = {}
        for name, arm in [("BTab", '"BTAB" | "BACKTAB"'), ("Tab", '"TAB"')]:
            pattern = re.escape(arm) + r' => send_text_to_active\(&mut app, ("[^"\n]+")\)\?,'
            match = re.search(pattern, text)
            if match is None:
                raise ValueError("Missing fixed SendKeys arm: " + name)
            literals[name] = {"literal": match[1], "line": text[:match.start()].count("\n") + 1}
            chunks.append("const SENDKEYS_" + name.upper() + ": &str = " + match[1] + ";")
        provenance["dispatch"] = {"member": SERVER, "sha256": sha(server), "arms": literals}
        for member, names in FUNCTIONS.items():
            data = source.read(member)
            text = data.decode("utf-8")
            if member == INPUT:
                for name in ["LEFT_CTRL_PRESSED", "SHIFT_PRESSED", "LEFT_ALT_PRESSED", "ENHANCED_KEY"]:
                    chunks.append(re.search(r"(?m)^pub\(crate\) const " + name + r"[^\n]+", text).group())
            for name in names:
                body, line = extract(text, name)
                chunks.append(body)
                provenance["functions"].append({"member": member, "member_sha256": sha(data),
                                                "function": name, "line": line,
                                                "function_sha256": sha(body.encode())})
            if member == PLATFORM:
                body, line = extract(text, "proc_tree", module=True)
                chunks.append(body)
                provenance["process_tree"] = {"member": member, "line": line, "sha256": sha(body.encode())}
    support = Path(__file__).with_name("probe_environment.rs.txt").read_text()
    probe = "\n\n".join(chunks) + "\n" + support + "\n" + Path(__file__).with_name("probe_tests.rs.txt").read_text()
    (output / "probe.rs").write_text(probe)
    provenance["probe_sha256"] = sha(probe.encode())
    provenance["rustc"] = subprocess.check_output(["rustc", "--version"], text=True).strip()
    command = ["rustc", "--edition=2021", "-Aexplicit_builtin_cfgs_in_flags", "--cfg", "windows",
               "--test", str(output / "probe.rs"), "-o", str(output / "probe")]
    build = subprocess.run(command, capture_output=True, text=True)
    (output / "build.txt").write_text(build.stdout + build.stderr)
    provenance["build_exit"] = build.returncode
    if build.returncode == 0:
        result = subprocess.run([str(output / "probe"), "--nocapture", "--test-threads=1"], capture_output=True, text=True)
        (output / "result.txt").write_text(result.stdout + result.stderr)
        provenance["test_exit"] = result.returncode
        encodings = {name: {"vt_hex": vt, "vti_hex": record} for name, vt, record in
                     re.findall(r"KEY_ENCODING ([\w-]+) ([0-9a-f]+) ([0-9a-f]+)", result.stdout)}
        if result.returncode == 0 and set(encodings) != {"BTab", "Tab", "C-c"}:
            raise ValueError("Incomplete fixed-codec fixture output")
        fixture = {"archive_sha256": sha(raw), "synthetic_scan_code": 15, "encodings": encodings}
        (output / "encodings.json").write_text(json.dumps(fixture, indent=2) + "\n")
    (output / "provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")
    return provenance


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--check-fixture", type=Path)
    args = parser.parse_args()
    receipt = run(args.archive, args.output)
    if args.check_fixture is not None and receipt.get("test_exit") == 0:
        if json.loads(args.check_fixture.read_text()) != json.loads((args.output / "encodings.json").read_text()):
            raise ValueError("Checked-in codec fixture differs from this exact-source run")
        receipt["fixture_verified"] = True
        (args.output / "provenance.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps({k: v for k, v in receipt.items() if k != "functions"}, indent=2))
    raise SystemExit(0 if receipt.get("test_exit") == 0 else 1)
