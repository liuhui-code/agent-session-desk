#!/usr/bin/env python3
"""Test-only native getter delay on one original PID; never a runtime profile."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(source, destination):
    source = source.resolve()
    manifest = source.parent / 'source-manifest.json'
    if (destination.exists() or destination.is_symlink() or manifest.is_symlink()
            or source.is_symlink() or any(p.is_symlink() for p in source.rglob('*'))):
        raise ValueError('fresh destination and regular source required')
    base = json.loads(manifest.read_text())
    files = {p.relative_to(source).as_posix(): sha(p) for p in source.rglob('*') if p.is_file()}
    if files != base['source_files']:
        raise ValueError('fingerprinted source differs')
    root = destination / 'psmux-alpha.1'
    shutil.copytree(source, root)
    path = root / 'src/main.rs'
    text = path.read_text()
    if text.count('mod types;') != 1:
        raise ValueError('fixed module seam differs')
    path.write_text(text.replace('mod types;', 'mod types;\nmod asd_getter_fixture;', 1))
    path = root / 'src/platform.rs'
    old = 'pub fn get_foreground_cwd(_pid: u32) -> Option<String> { None }'
    text = path.read_text()
    if text.count(old) != 1:
        raise ValueError('non-Windows native getter seam differs')
    path.write_text(text.replace(old, 'pub fn get_foreground_cwd(pid: u32) -> Option<String> { crate::asd_getter_fixture::wait(pid); None }', 1))
    old_pid = 'pub fn get_child_pid(_child: &dyn portable_pty::Child) -> Option<u32> { None }'
    text = path.read_text()
    if text.count(old_pid) != 1:
        raise ValueError('non-Windows PID observation seam differs')
    path.write_text(text.replace(old_pid, 'pub fn get_child_pid(child: &dyn portable_pty::Child) -> Option<u32> { child.process_id() }', 1))
    (root / 'src/asd_getter_fixture.rs').write_text('''// TEST ONLY: public numeric PID/phase, no terminal/auth data or API replacement.
use std::sync::atomic::{AtomicBool, Ordering};
static FIRED: AtomicBool = AtomicBool::new(false);
pub fn wait(pid: u32) {
 let Some(arm) = std::env::var_os("ASD_TEST_GETTER_ARM") else { return; };
 let Some(text) = std::fs::read_to_string(arm).ok() else { return; };
 let mut values = text.split_whitespace();
 if values.next().and_then(|v| v.parse::<u32>().ok()) != Some(pid) { return; }
 let delay = values.next().and_then(|v| v.parse::<u64>().ok()).unwrap_or(700).min(3500);
 if FIRED.swap(true, Ordering::AcqRel) { return; }
 if let Some(path) = std::env::var_os("ASD_TEST_GETTER_ENTERED") { std::fs::write(path, b"entered").unwrap(); }
 std::thread::sleep(std::time::Duration::from_millis(delay));
}
''')
    after = {p.relative_to(root).as_posix(): sha(p) for p in root.rglob('*') if p.is_file()}
    record = {'fixture_only': True, 'base_manifest_sha256': sha(manifest),
              'original_getter_called': True, 'non_windows_delay_only': True, 'test_only_cached_child_pid': True,
              'bounded_delay_ms': 3500, 'selected_by': 'owned numeric PID arm file',
              'source_files': after}
    (destination / 'source-manifest.json').write_text(json.dumps(record, indent=2) + '\n')
    return root


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--source', type=Path, required=True)
    p.add_argument('--destination', type=Path, required=True)
    a = p.parse_args()
    print(prepare(a.source, a.destination))
