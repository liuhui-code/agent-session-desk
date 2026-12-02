"""Validate a fresh package; native CLI checks never open the workbench."""
import argparse
from contextlib import closing
import hashlib
import json
import os
import sqlite3
import subprocess
import tempfile
from pathlib import Path, PurePosixPath


def sha(path):
    h = hashlib.sha256()
    with Path(path).open("rb") as f:
        for block in iter(lambda: f.read(32768), b""):
            h.update(block)
    return h.hexdigest()


def verify_manifest(root):
    root = Path(root)
    files = json.loads((root / "manifest.json").read_text(encoding="utf-8-sig"))["files"]
    if not files or len(files) > 2000:
        raise ValueError("Invalid payload count")
    actual = set()
    for path in [root] + list(root.rglob("*")):
        if path.is_symlink() or getattr(path.lstat(), "st_file_attributes", 0) & 0x400:
            raise ValueError("Package contains a link/reparse point")
        if path.is_file():
            actual.add(path.relative_to(root).as_posix())
    if actual != set(files) | {"manifest.json"}:
        raise ValueError("Package file set differs from manifest")
    folded = set()
    for name, expected in files.items():
        p = PurePosixPath(name)
        if (p.is_absolute() or ".." in p.parts or "\\" in name or ":" in name
                or name.lower() in folded or sha(root / name) != expected):
            raise ValueError("Package payload mismatch or unsafe path")
        folded.add(name.lower())
    return len(files)


def schema(path):
    with closing(sqlite3.connect(Path(path).resolve().as_uri() + "?mode=ro", uri=True)) as db:
        return db.execute("PRAGMA user_version").fetchone()[0]


def table_rows(path):
    with closing(sqlite3.connect(Path(path).resolve().as_uri() + "?mode=ro", uri=True)) as db:
        tables = [r[0] for r in db.execute("SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
        result = {}
        for table in tables:
            quoted = '"' + table.replace('"', '""') + '"'
            columns = list(db.execute("PRAGMA table_info(" + quoted + ")"))
            order = ",".join(str(i + 1) for i in range(len(columns)))
            result[table] = list(db.execute("SELECT * FROM " + quoted + " ORDER BY " + order))
        return result


def verify_native(args):
    if os.name != "nt":
        raise RuntimeError("Native portable checks require Windows")
    root, legacy = args.package.resolve(), args.legacy.resolve()
    count = verify_manifest(root)
    args.evidence.mkdir(parents=True, exist_ok=False)
    receipts = []

    def run(label, argv, success=True):
        result = subprocess.run([str(x) for x in argv], cwd=root, capture_output=True, timeout=45)
        (args.evidence / (label + ".stdout")).write_bytes(result.stdout)
        (args.evidence / (label + ".stderr")).write_bytes(result.stderr)
        receipts.append({"label": label, "exit_code": result.returncode})
        if (result.returncode == 0) != success:
            raise RuntimeError(label + " returned unexpected status")
        return result.stdout.decode("utf-8-sig")

    try:
        current = root / "asd.exe"
        version = run("version", [current, "version"]).strip()
        if args.tag.lstrip("v") not in version or args.revision[:7] not in version or "dirty" in version:
            raise RuntimeError("Packaged version/revision mismatch")
        if run("launcher-version", [root / "asd-launch.exe", "version"]).strip() != version:
            raise RuntimeError("Fixed launcher did not select the verified program")
        probe = json.loads(run("probe", [current, "update", "probe"]))
        if probe["dirty"] or probe["revision"] != args.revision or probe["compatibility"]["metadata"] != 12:
            raise RuntimeError("Native probe mismatch")
        old_probe = json.loads(run("alpha3-probe", [legacy / "asd.exe", "update", "probe"]))
        if old_probe["compatibility"]["metadata"] != 11:
            raise RuntimeError("Expected genuine Alpha 3 metadata v11")
        with tempfile.TemporaryDirectory(prefix="asd-release-state-") as scratch:
            state = Path(scratch) / "fixture data"
            state.mkdir()
            configs = {"ui.toml": b"schema_version = 7\n",
                       "keybindings.toml": b"schema_version = 1\n"}
            for name, data in configs.items():
                (state / name).write_bytes(data)
            common = ["--state-dir", state, "--runtime-dir", Path(scratch) / "owned runtime", "--namespace", "asd-release-migration-fixture"]
            old = [legacy / "asd.exe", *common]
            new = [current, *common]
            run("alpha3-history", [*old, "history"])
            created = json.loads(run("alpha3-start-fixture", [*old, "start", "--name", "migration-fixture", "--",
                                Path(os.environ["SystemRoot"]) / "System32" / "cmd.exe", "/d"]))
            run("alpha3-stop-fixture", [*old, "stop", created["session_id"]])
            if json.loads(run("alpha3-list-empty", [*old, "list", "--json"])):
                raise RuntimeError("Controlled legacy fixture still discoverable")
            database = state / "metadata.sqlite3"
            if schema(database) != 11:
                raise RuntimeError("Alpha 3 did not create native v11 metadata")
            original = table_rows(database)
            if len(original["sessions"]) != 1 or len(original["runs"]) != 1:
                raise RuntimeError("Expected one genuine legacy Session/Run")
            backup = Path(scratch) / "before-migration.sqlite3"
            run("alpha3-backup", [*old, "metadata", "backup", backup])
            run("alpha4-history", [*new, "history"])
            if schema(database) != 12 or schema(backup) != 11:
                raise RuntimeError("Migration/backup schema mismatch")
            migrated = table_rows(database)
            if table_rows(backup) != original or any(migrated.get(t) != rows for t, rows in original.items()):
                raise RuntimeError("Migration or backup changed legacy table records")
            before = sha(database)
            run("alpha3-rejects-v12", [*old, "history"], False)
            if sha(database) != before or any((state / n).read_bytes() != b for n, b in configs.items()):
                raise RuntimeError("Rejected old reader or migration changed protected fixture files")
            rejected = Path(scratch) / "must-not-exist.json"
            run("alpha3-rejects-new-program", [legacy / "asd.exe", "update", "package", "--program", current,
                                              "--tag", args.tag, "--output", rejected], False)
            if rejected.exists():
                raise RuntimeError("Cross-format contract was published")
        return {"revision": args.revision, "tag": args.tag, "version": version,
                "native_cli_only": True, "payload_files_verified": count,
                "metadata_migrated": [11, 12], "backup_retained_schema": 11,
                "legacy_fixture_stopped": True, "legacy_sessions": 1, "legacy_runs": 1,
                "legacy_tables_preserved": len(original),
                "fixture_config_bytes_unchanged": True, "workbench_started": False}
    finally:
        (args.evidence / "commands.json").write_text(json.dumps(receipts, indent=2) + "\n")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    for name in ["package", "legacy", "evidence"]:
        p.add_argument("--" + name, type=Path, required=True)
    p.add_argument("--revision", required=True)
    p.add_argument("--tag", required=True)
    args = p.parse_args()
    result = verify_native(args)
    (args.evidence / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result))
