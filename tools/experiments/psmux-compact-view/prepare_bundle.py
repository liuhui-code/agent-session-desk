#!/usr/bin/env python3
"""Assemble an offline CROSS-BUILD draft, never a native-accepted release."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import shutil
import stat
import zipfile

BASELINE = "ba23495ecc97ea7710f6f2bbc40ad472e0b61a0c772c66d23f03f5542f274b0a"
RUNTIME = {
    "psmux.exe": "623714c155dd4096f0dc4baad11141344d46277d5301cc34d8dd1dad92a04b72",
    "conpty.dll": "e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492",
    "OpenConsole.exe": "b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def put(path, data):
    path.write_text(json.dumps(data, indent=2) + "\n", encoding="utf-8")


def package(a):
    if sha(a.baseline) != BASELINE:
        raise ValueError("Fixed pristine Alpha 6 ZIP required")
    for info in [a.program_info, a.launcher_info]:
        text = info.read_text(encoding="utf-8")
        if ("vcs.revision=" + a.revision not in text or "vcs.modified=false" not in text
                or "GOOS=windows" not in text or "GOARCH=amd64" not in text):
            raise ValueError("Clean matching Windows build info required")
    if "compactruntime" not in a.program_info.read_text():
        raise ValueError("Explicit compact-runtime contract build required")
    for name, digest in RUNTIME.items():
        if sha(a.runtime / name) != digest:
            raise ValueError("Pinned three-file runtime mismatch")
    a.output.mkdir()
    stage = a.output / "package"
    stage.mkdir()
    with zipfile.ZipFile(a.baseline) as z:
        seen, total = set(), 0
        for i in z.infolist():
            p = PurePosixPath(i.filename)
            if (p.is_absolute() or ".." in p.parts or "\\" in i.filename
                    or ":" in i.filename or stat.S_ISLNK(i.external_attr >> 16)
                    or i.filename.casefold() in seen):
                raise ValueError("Unsafe baseline member")
            seen.add(i.filename.casefold())
            total += i.file_size
            if i.file_size > 64 << 20 or total > 512 << 20:
                raise ValueError("Baseline exceeds bound")
        z.extractall(stage)
    # No reused native contract or release manifest can authenticate new bytes.
    for name in ["asd-update.json", "manifest.json"]:
        (stage / name).unlink(missing_ok=True)
    for src, name in [(a.program, "asd.exe"), (a.launcher, "asd-launch.exe"),
                      (a.program_info, "build-info.txt"),
                      (a.launcher_info, "launcher-build-info.txt")]:
        shutil.copyfile(src, stage / name)
    for name in RUNTIME:
        shutil.copyfile(a.runtime / name, stage / "terminal-runtime" / name)
    # Archive only source-manifest members, excluding target/cache and secrets.
    source = json.loads((a.source / "source-manifest.json").read_text())
    with zipfile.ZipFile(a.output / "psmux-source.zip", "w", zipfile.ZIP_DEFLATED) as z:
        for name, digest in sorted(source["source_files"].items()):
            p = PurePosixPath(name)
            if p.is_absolute() or ".." in p.parts or "\\" in name:
                raise ValueError("Unsafe candidate source member")
            f = a.source / "psmux-alpha.1" / name
            if f.is_symlink() or sha(f) != digest:
                raise ValueError("Candidate source changed")
            z.write(f, "psmux-alpha.1/" + name)
    put(stage / "alpha.json", {
        "schema_version": 1, "version": "compact-view-local-candidate",
        "entrypoint": "asd.exe", "ui_source_commit": a.revision,
        "namespace": "asd-compact-isolated-candidate",
        "files": {name: sha(stage / name) for name in ["asd.exe", "asd-launch.exe"]},
    })
    put(stage / "CANDIDATE.json", {
        "kind": "cross-build-preparation-only", "native_windows_executed": False,
        "release_accepted": False, "source_revision": a.revision,
        "runtime": RUNTIME, "base_zip_sha256": BASELINE,
        "candidate_source_sha256": sha(a.output / "psmux-source.zip"),
        "updater_contract": "absent; do not reuse Alpha 6 native contract",
    })
    (stage / "CANDIDATE-README.txt").write_text(
        "ISOLATED CROSS-BUILD DRAFT. NOT NATIVE VERIFIED OR A RELEASE.\n"
        "Do not copy over an installation or reuse its updater contract.\n"
        "Retain original runtime and data; native gates remain required.\n", encoding="utf-8")
    files = {p.relative_to(stage).as_posix(): {"sha256": sha(p), "bytes": p.stat().st_size}
             for p in sorted(stage.rglob("*")) if p.is_file()}
    put(a.output / "draft-manifest.json", {"source_revision": a.revision,
        "native_windows_executed": False, "files": files})
    with zipfile.ZipFile(a.output / "compact-local-candidate.zip", "w", zipfile.ZIP_DEFLATED) as z:
        for name in files:
            z.write(stage / name, name)
    zip_path = a.output / "compact-local-candidate.zip"
    put(a.output / "summary.json", {"bytes": zip_path.stat().st_size,
        "sha256": sha(zip_path), "files": len(files), "revision": a.revision,
        "native_windows_executed": False, "release_accepted": False})


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ["baseline", "program", "launcher", "program-info", "launcher-info",
                 "runtime", "source", "output"]:
        p.add_argument("--" + name, type=Path, required=True)
    p.add_argument("--revision", required=True)
    a = p.parse_args()
    package(a)
    print("Prepared draft only; Windows execution and native release gates NOT RUN")


if __name__ == "__main__":
    main()
