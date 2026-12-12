#!/usr/bin/env python3
"""Fingerprint-checked, test-only delay while the original pane parser is locked."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(source, destination):
    if source.is_symlink():
        raise ValueError('source root must not be a symlink')
    source = source.resolve()
    manifest = source.parent / 'source-manifest.json'
    if (destination.exists() or destination.is_symlink() or source.is_symlink()
            or manifest.is_symlink() or any(p.is_symlink() for p in source.rglob('*'))):
        raise ValueError('regular fingerprinted source and fresh destination required')
    before = json.loads(manifest.read_text())
    actual = {p.relative_to(source).as_posix(): sha(p) for p in source.rglob('*') if p.is_file()}
    if actual != before['source_files']:
        raise ValueError('source differs from manifest')
    root = destination / source.name
    shutil.copytree(source, root)
    main = root / 'src/main.rs'
    text = main.read_text()
    if text.count('mod types;') != 1:
        raise ValueError('module seam differs')
    main.write_text(text.replace('mod types;', 'mod types;\nmod asd_metadata_fixture;', 1))
    pane = root / 'src/pane.rs'
    text = pane.read_text()
    seam = '''            if let Ok(mut parser) = term_reader.lock() {
                parser.process(&bytes);'''
    if text.count(seam) != 1:
        raise ValueError('original parser lock/process seam differs')
    pane.write_text(text.replace(seam, seam + '\n                crate::asd_metadata_fixture::pause(&bytes, pane_id);', 1))
    server = root / 'src/server/mod.rs'
    text = server.read_text()
    seam = '                    let req = crate::input_request::normalize(req);'
    if text.count(seam) != 1:
        raise ValueError('original Main normalization seam differs')
    server.write_text(text.replace(seam, seam + '\n                    if matches!(&req, CtrlReq::ListPanes(_)) { crate::asd_metadata_fixture::listing_entered(); }', 1))
    (root / 'src/asd_metadata_fixture.rs').write_text('''// TEST ONLY. Original parser/process and lock; public one-byte trigger.
use std::sync::atomic::{AtomicBool, Ordering};
static FIRED: AtomicBool = AtomicBool::new(false);
pub fn listing_entered() {
    if FIRED.load(Ordering::Acquire) {
        if let Some(path) = std::env::var_os("ASD_TEST_LISTING_READY") {
            std::fs::write(path, b"ready").unwrap();
        }
    }
}
pub fn pause(bytes: &[u8], pane: usize) {
    if !bytes.contains(&0x1d) { return; }
    let Some(path) = std::env::var_os("ASD_TEST_METADATA_READY") else { return; };
    if FIRED.swap(true, Ordering::AcqRel) { return; }
    std::fs::write(path, pane.to_string()).unwrap();
    std::thread::sleep(std::time::Duration::from_millis(900));
    if let Some(path) = std::env::var_os("ASD_TEST_METADATA_RETURNED") {
        std::fs::write(path, b"returned").unwrap();
    }
}
''')
    files = {p.relative_to(root).as_posix(): sha(p) for p in root.rglob('*') if p.is_file()}
    record = {'fixture_only': True, 'base_manifest_sha256': sha(manifest),
              'original_parser_process_and_mutex': True, 'bounded_pause_ms': 900,
              'trigger': 'owned pane output byte 0x1d; explicit ready path required',
              'source_files': files, 'native_windows_executed': False}
    (destination / 'source-manifest.json').write_text(json.dumps(record, indent=2) + '\n')
    return root


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--destination', type=Path, required=True)
    args = parser.parse_args()
    print(prepare(args.source, args.destination))
