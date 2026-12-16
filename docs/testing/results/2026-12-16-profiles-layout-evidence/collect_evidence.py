"""Archive only synthetic View frames, repository fingerprints and test logs.

Run after the tool sessions have returned exit codes, not while tests run.
Arguments: BEFORE_DIR AFTER_DIR CHECKS_DIR TARGETED_JSONL.
"""
import gzip
import hashlib
import json
import subprocess
import sys
from pathlib import Path


def sha(data):
    return hashlib.sha256(data).hexdigest()


def write_json(path, data):
    path.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n")


def run_summary(data):
    rows = [json.loads(line) for line in data.splitlines()]
    tests = [r for r in rows if "Test" in r]
    def count(action, top=False):
        return sum(r.get("Action") == action and (not top or "/" not in r["Test"]) for r in tests)
    return {
        "pass_top": count("pass", True), "pass_including_subtests": count("pass"),
        "skip_top": count("skip", True), "skip_including_subtests": count("skip"),
        "failed_tests": [r["Test"] for r in tests if r.get("Action") == "fail"],
        "package_pass": sum(r.get("Action") == "pass" and "Test" not in r for r in rows),
        "failed_packages": [r["Package"] for r in rows if r.get("Action") == "fail" and "Test" not in r],
    }


if __name__ == "__main__":
    before, after, checks, targeted = map(Path, sys.argv[1:5])
    out = Path(__file__).parent
    baseline = subprocess.check_output(["git", "rev-parse", "33f52aaa"]).decode().strip()
    fixture = (before / "fixture.json").read_bytes()
    assert fixture == (after / "fixture.json").read_bytes()
    (out / "fixture.json").write_bytes(fixture)
    frames = {}
    for stage, root in [("before", before), ("after", after)]:
        records = [{"file": p.name, "frame": json.loads(p.read_text())}
                   for p in sorted(root.glob("*.json")) if p.name != "fixture.json"]
        assert len(records) == 64
        payload = "".join(json.dumps(r, ensure_ascii=False) + "\n" for r in records).encode()
        (out / f"frames-{stage}.jsonl.gz").write_bytes(gzip.compress(payload, mtime=0))
        frames[stage] = {"count": len(records), "fixture_sha256": sha(fixture), "raw_sha256": sha(payload)}
    paths = ["internal/ui/design_tokens.go", "internal/ui/styles.go", "internal/ui/theme.go"]
    paths += sorted(str(p) for p in Path("internal/ui").glob("profiles*.go")) + ["go.mod", "go.sum"]
    fingerprints = []
    for name in paths:
        old = subprocess.run(["git", "show", f"{baseline}:{name}"], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
        fingerprints.append({"path": name, "baseline_sha256": sha(old.stdout) if old.returncode == 0 else None,
                             "final_sha256": sha(Path(name).read_bytes())})
    start = json.loads((checks / "final-source-start.json").read_text())
    assert start == {p["path"]: p["final_sha256"] for p in fingerprints}, "source changed during final checks"
    write_json(out / "source-fingerprints.json", {"baseline_commit": baseline, "files": fingerprints})
    sources = {
        "go-test-complete": checks / "go-test-complete.jsonl",
        "go-race-complete": checks / "go-race-complete.jsonl",
        "profiles-green": targeted,
        "red-search-cursor": before / "red.jsonl",
        "red-validation-focus": Path("/tmp/asd-profiles-feedback-red.jsonl"),
        "red-theme-input": checks / "theme-red.jsonl",
        "red-inactive-areas": checks / "inactive-red.jsonl",
        "chrome-oracle-first": checks / "chrome-oracle-first.jsonl",
        "oracle-failure-go-test": checks / "go-test-final.jsonl",
        "oracle-failure-go-race": checks / "go-race-final.jsonl",
    }
    runs = {}
    for name, path in sources.items():
        data = path.read_bytes()
        summary = run_summary(data)
        if name in ("go-test-complete", "go-race-complete", "profiles-green"):
            assert not summary["failed_tests"] and not summary["failed_packages"]
        (out / (name + ".jsonl.gz")).write_bytes(gzip.compress(data, mtime=0))
        runs[name] = dict(summary, raw_sha256=sha(data))
    binary = checks / "ui-windows-complete.test.exe"
    artifacts = [{"file": p.name, "bytes": p.stat().st_size, "sha256": sha(p.read_bytes())}
                 for p in sorted(out.iterdir()) if p.is_file() and p.name != "index.json"]
    write_json(out / "index.json", {
        "baseline_commit": baseline, "go_version": "1.27.4", "frames": frames, "runs": runs,
        "windows": {"execution": False, "cross_build": binary.name,
                    "bytes": binary.stat().st_size, "sha256": sha(binary.read_bytes())},
        "checks": {"vet": "exit 0", "mod_verify": "all modules verified", "source_limits": "exit 0",
                   "catalog_generated": "exit 0; 339 designed/not_run", "diff_check": "exit 0"},
        "rendering": "actual Model.View; ANSI cell projection; macOS Quick Look; no Windows desktop",
        "artifacts": artifacts,
    })
    print(json.dumps({k: v for k, v in runs.items() if k in ("profiles-green", "go-test-complete", "go-race-complete")}, ensure_ascii=False))
