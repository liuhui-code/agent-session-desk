"""Execute the published psmux timeout predicate only; no socket/Windows API."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import zipfile

ARCHIVE_SHA = "536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767"
MEMBER = "psmux-alpha.1/src/server/connection.rs"


def run(archive, output):
    sha = lambda b: hashlib.sha256(b).hexdigest()
    if sha(archive.read_bytes()) != ARCHIVE_SHA:
        raise ValueError("Published archive hash mismatch")
    with zipfile.ZipFile(archive) as source:
        raw = source.read(MEMBER)
    text = raw.decode()
    match = re.search(r"(?m)^fn is_read_retry\([^\n]+\{\n.*?^\}", text, re.S)
    if match is None:
        raise ValueError("Fixed predicate not found")
    function = match.group()
    tests = r'''
#[test] fn expected_idle_errors_retry() {
    for kind in [io::ErrorKind::WouldBlock,io::ErrorKind::TimedOut,io::ErrorKind::Interrupted] {
        assert!(is_read_retry(&io::Error::from(kind)));
    }
    for code in [997,10004,10060] { assert!(is_read_retry(&io::Error::from_raw_os_error(code))); }
}
#[test] fn real_errors_do_not_retry() {
    for kind in [io::ErrorKind::ConnectionReset,io::ErrorKind::BrokenPipe,io::ErrorKind::InvalidData] {
        assert!(!is_read_retry(&io::Error::from(kind)));
    }
    assert!(!is_read_retry(&io::Error::from_raw_os_error(10054)));
}
'''
    output.mkdir()
    probe = "// MIT psmux source; see third_party/psmux/LICENSE.\nuse std::io;\n" + function + tests
    (output / "probe.rs").write_text(probe)
    build = subprocess.run(["rustc", "--edition=2021", "--test", str(output / "probe.rs"), "-o", str(output / "probe")], capture_output=True, text=True)
    (output / "build.txt").write_text(build.stdout + build.stderr)
    result = subprocess.run([str(output / "probe"), "--nocapture"], capture_output=True, text=True) if build.returncode == 0 else build
    (output / "result.txt").write_text(result.stdout + result.stderr)
    receipt = {"archive_sha256": ARCHIVE_SHA, "member": MEMBER, "member_sha256": sha(raw),
               "function_sha256": sha(function.encode()), "line": text[:match.start()].count("\n") + 1,
               "probe_sha256": sha(probe.encode()), "build_exit": build.returncode,
               "test_exit": result.returncode, "native_api_executed": False,
               "rustc": subprocess.check_output(["rustc", "--version"], text=True).strip()}
    (output / "provenance.json").write_text(json.dumps(receipt, indent=2) + "\n")
    return result.returncode


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    raise SystemExit(run(args.archive, args.output))
