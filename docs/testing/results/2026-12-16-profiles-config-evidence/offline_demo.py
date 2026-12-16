"""Exercise the real CLI against a fresh synthetic state, with no backend.

Arguments: CLI_BINARY SCRATCH_PARENT EXAMPLE_TOML OUTPUT_JSON.
Only a newly created temporary directory is modified; it is removed at exit.
"""
import hashlib
import json
import subprocess
import sys
import tempfile
from pathlib import Path


def sha(data):
    return hashlib.sha256(data).hexdigest()


if __name__ == "__main__":
    binary, scratch, sample, output = map(Path, sys.argv[1:5])
    records = []
    with tempfile.TemporaryDirectory(prefix="offline-profiles-", dir=scratch) as name:
        root = Path(name)
        state, runtime = root / "state", root / "runtime"
        prefix = [str(binary), "--backend", str(root / "absent-backend"),
                  "--runtime-dir", str(runtime), "--namespace", "asd-profiles-config-test",
                  "--state-dir", str(state), "profiles"]

        def call(*args, code=0):
            result = subprocess.run(prefix + list(args), capture_output=True, text=True, timeout=10)
            records.append({"args": list(args), "exit": result.returncode,
                            "stdout": result.stdout, "stderr": result.stderr})
            assert result.returncode == code, records[-1]
            return result.stdout

        path = Path(call("path").strip())
        assert path == state / "terminal-profiles.toml" and not state.exists()
        missing = json.loads(call("check"))
        assert missing["exists"] is False and missing["profiles"] == 0 and not state.exists()
        state.mkdir()
        source = state / "legacy-input.toml"
        original = sample.read_bytes()
        source.write_bytes(original)
        checked = json.loads(call("check", str(source)))
        assert checked["schema_version"] == 1 and checked["profiles"] == 4
        first = json.loads(call("import", str(source)))
        second = json.loads(call("import", str(source)))
        assert first["imported"] == 4 and first["created"] is True
        assert second["imported"] == 0 and second["skipped"] == 4 and second["created"] is False
        assert source.read_bytes() == path.read_bytes() == original
        assert json.loads(call("check"))["profiles"] == 4
        valid_sha = sha(path.read_bytes())
        future = b"schema_version=99\n# preserve future synthetic file\n"
        path.write_bytes(future)
        call("check", code=1)
        call("import", str(source), code=1)
        assert path.read_bytes() == future and source.read_bytes() == original
        assert not runtime.exists() and not (state / "metadata.sqlite3").exists()
        report = {"kind": "local real CLI; synthetic files; no Windows execution",
                  "sample_sha256": sha(original), "imported_sha256": valid_sha,
                  "future_preserved_sha256": sha(future), "backend_runtime_created": False,
                  "metadata_created": False, "calls": records}
    output.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n")
    print("offline CLI: path/check/import/repeat/future-file protection passed; temporary state removed")
