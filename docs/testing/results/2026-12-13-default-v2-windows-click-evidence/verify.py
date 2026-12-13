"""Verify archived evidence and current scoped source; never execute the product."""
import gzip
import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
REPO = ROOT.parents[3]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def data(name):
    return gzip.decompress((ROOT / name).read_bytes())


def doc(name):
    return json.loads(data(name))


def main():
    index = json.loads((ROOT / "index.json").read_text())
    for row in index["files"]:
        compressed = (ROOT / row["path"]).read_bytes()
        public = gzip.decompress(compressed)
        assert sha(compressed) == row["gzip_sha256"]
        assert len(compressed) == row["gzip_bytes"]
        assert sha(public) == row["public_sha256"]
        assert len(public) == row["public_bytes"]
        assert b"liu xun yuan" not in public
        assert b"/Users/liuhui/" not in public
    for row in index["images"]:
        raw = (ROOT / row["path"]).read_bytes()
        assert sha(raw) == row["sha256"] and len(raw) == row["bytes"]

    checks = doc("local--checks.json.gz")
    assert len(checks) == 8 and all(row["exit"] == 0 for row in checks)
    for name in ("unit", "race"):
        row = next(row for row in checks if row["name"] == name)
        assert row["tests"] == {"pass": 2941, "fail": 0, "skip": 243}
    native = doc("windows--native--summary.json.gz")
    assert native[0]["top_level_pass"] == 7 and native[0]["skip"] == 0
    assert native[0]["pass_with_subtests"] == 13 and native[0]["exit"] == 0
    assert native[1]["top_level_pass"] == 1 and native[1]["exit"] == 0
    assert native[2]["exit"] == 1 and native[2]["fail_events"] == 21
    ui = doc("windows--native-ui2--summary.json.gz")
    assert (ui["exit"], ui["top_level_pass"], ui["pass_with_subtests"], ui["skip"]) == (0, 520, 1424, 9)
    phases = doc("local--desktop-phase-summary.json.gz")
    assert len(phases) == 10
    assert sum(row["clicks"] for row in phases) == 15
    assert sum(row["captures"] for row in phases) == 13
    assert phases[-1]["result"] == "failed"
    assert phases[-1]["error"] == "Normal manager exit unconfirmed"
    final = doc("windows--desktop10--result.json.gz")
    assert len(final["originals"]) == 2 and len(final["managers"]) == 2
    cleanup = doc("windows--cleanup-products.json.gz")
    assert cleanup["result"] == "completed"
    assert cleanup["remaining_images_count"] == 0
    assert cleanup["forced_product_ends"] == cleanup["forced_host_ends"] == 0
    assert cleanup["input_counts"] == {"A_ONCE": 1, "B_ONCE": 1, "REOPEN_ONCE": 1}
    assert len(cleanup["stops"]) == 2 and all(row["exit"] == 0 for row in cleanup["stops"])
    tasks = doc("local--tasks-cleanup.json.gz")
    assert len(tasks) == 19 and all(row["absent_after"] for row in tasks)
    idle = doc("prior-idle8h--summary.json.gz")
    assert idle["exit_code"] == idle["fail"] == idle["skip"] == 0
    assert idle["top_level_pass"] == 1 and idle["idle_duration"] == "8h"
    assert doc("prior-idle8h--remaining-images.json.gz") == []
    sources = doc("local--source-fingerprints.json.gz")["files"]
    assert len(sources) == 1088
    for name, expected in sources.items():
        assert sha((REPO / name).read_bytes()) == expected, name
    print("Archive/source checks passed; desktop stays partial/failed. No product tests executed.")


if __name__ == "__main__":
    main()
