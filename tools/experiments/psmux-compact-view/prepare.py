#!/usr/bin/env python3
"""Verify fixed source, prepare a fresh isolated candidate, record provenance."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import zipfile

BASE_SHA256 = "536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767"
HERE = Path(__file__).resolve().parent


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(archive, destination):
    if sha(archive) != BASE_SHA256:
        raise ValueError("Fixed Alpha source archive mismatch")
    if destination.exists() or destination.is_symlink():
        raise ValueError("Fresh destination required")
    with zipfile.ZipFile(archive) as z:
        members = z.infolist()
        if len(members) > 300 or sum(i.file_size for i in members) > 32 << 20:
            raise ValueError("Source archive exceeds bound")
        seen = set()
        for i in members:
            p = PurePosixPath(i.filename)
            if (p.is_absolute() or not p.parts or p.parts[0] != "psmux-alpha.1"
                    or ".." in p.parts or "\\" in i.filename or ":" in i.filename
                    or stat.S_ISLNK(i.external_attr >> 16) or i.filename in seen):
                raise ValueError("Unsafe source archive member")
            seen.add(i.filename)
        destination.mkdir(parents=True)
        z.extractall(destination)
    root = destination / "psmux-alpha.1"
    before = {p.relative_to(root).as_posix(): sha(p)
              for p in sorted(root.rglob("*")) if p.is_file()}
    patch = HERE / "candidate.patch"
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(patch)], cwd=root,
                       check=True, capture_output=True)
    module = HERE / "compact_view.rs"
    if len(module.read_text().splitlines()) > 500:
        raise ValueError("Independent module exceeds 500 lines")
    shutil.copyfile(module, root / "src/compact_view.rs")
    after = {p.relative_to(root).as_posix(): sha(p)
             for p in sorted(root.rglob("*")) if p.is_file()}
    changes = [{"path": name, "before": before.get(name), "after": digest}
               for name, digest in after.items() if before.get(name) != digest]
    manifest = {"base_source_sha256": BASE_SHA256,
                "patch_sha256": sha(patch), "changes": changes,
                "dependencies_unchanged": before["Cargo.lock"] == after["Cargo.lock"],
                "source_files": after, "native_windows_executed": False}
    (destination / "source-manifest.json").write_text(
        json.dumps(manifest, indent=2) + "\n", encoding="utf-8")
    return root


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--archive", type=Path, required=True)
    p.add_argument("--destination", type=Path, required=True)
    a = p.parse_args()
    try:
        root = prepare(a.archive, a.destination)
    except (OSError, ValueError, subprocess.CalledProcessError, zipfile.BadZipFile):
        p.exit(1, "Candidate preparation failed; source/destination evidence retained\n")
    print(root)


if __name__ == "__main__":
    main()
