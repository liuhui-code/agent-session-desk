#!/usr/bin/env python3
"""Create an isolated, fingerprinted input fault fixture; never a runtime profile."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def replace(path, before, after):
    text = path.read_text()
    if text.count(before) != 1:
        raise ValueError("fixed input fault seam differs")
    path.write_text(text.replace(before, after, 1))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    args = parser.parse_args()
    source, destination = args.source.resolve(), args.destination.resolve()
    manifest = source.parent / "source-manifest.json"
    base = json.loads(manifest.read_text())
    if destination.exists() or destination.is_symlink():
        raise ValueError("fresh fixture destination required")
    for name, digest in base["source_files"].items():
        path = source / name
        if path.is_symlink() or sha(path) != digest:
            raise ValueError("prepared source fingerprint differs")
    destination.mkdir(parents=True)
    root = destination / "psmux-alpha.1"
    shutil.copytree(source, root)
    fixture = Path(__file__).with_name("input_fault_fixture.rs")
    shutil.copyfile(fixture, root / "src/asd_input_fixture.rs")
    replace(root / "src/main.rs", "mod types;", "mod types;\nmod asd_input_fixture;")
    replace(root / "src/pane.rs", "self.tx.send(input).map_err(|_| {",
            "crate::asd_input_fixture::send(&self.tx, input).map_err(|_| {")
    replace(root / "src/pane.rs", "if buf.is_empty() {",
            "if crate::asd_input_fixture::arm(buf) { return Ok(buf.len()); }\n        if buf.is_empty() {")
    input_source = root / "src/input.rs"
    for name, parameter in [("send_text_to_active", "text: &str"),
                            ("send_key_to_active", "k: &str"),
                            ("send_paste_to_active", "text: &str"),
                            ("send_bytes_to_active", "bytes: &[u8]")]:
        before = "pub fn " + name + "(app: &mut AppState, " + parameter + ") -> io::Result<()> {"
        replace(input_source, before, before + "\n    crate::asd_input_fixture::handler()?;")
    files = {p.relative_to(root).as_posix(): sha(p) for p in sorted(root.rglob("*")) if p.is_file()}
    record = {"fixture_only": True, "base_manifest_sha256": sha(manifest),
              "fixture_sha256": sha(fixture), "source_files": files,
              "native_writer_replaced": False, "raw_user_data": False}
    (destination / "source-manifest.json").write_text(json.dumps(record, indent=2) + "\n")
    print(root)


if __name__ == "__main__":
    main()
