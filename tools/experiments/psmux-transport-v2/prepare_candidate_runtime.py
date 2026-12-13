#!/usr/bin/env python3
"""Register the fixed ADR-0097 runtime candidate, without test fault hooks.

This is a separately selected acceptance artifact, never a default release.
It retains OS clipboard/native calls and verifies every input source hash.
"""
import argparse
import hashlib
import json
from pathlib import Path
import shutil

FEATURES = 32767


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(source, destination):
    source, destination = source.resolve(), destination.resolve()
    record = json.loads((source.parent / 'source-manifest.json').read_text())
    if destination.exists() or destination.is_symlink():
        raise ValueError('fresh isolated destination required')
    actual = {p.relative_to(source).as_posix(): sha(p) for p in source.rglob('*') if p.is_file()}
    if actual != record['source_files'] or any(p.is_symlink() for p in source.rglob('*')):
        raise ValueError('fixed prepared source differs')
    root = destination / 'psmux-alpha.1'
    shutil.copytree(source, root)
    path = root / 'src/server/connection.rs'
    text = path.read_text()
    marker = 'let is_subscription = matches!(line.trim(),'
    if text.count(marker) != 1:
        raise ValueError('authenticated selector seam differs')
    injection = '''// ADR-0097 explicitly selected acceptance runtime only.
// Original AUTH completed; no test delay, spy, bypass or global setting.
if line.trim() == crate::transport_capability::START.trim() {
    crate::transport_endpoint::serve(r, tx, client_id);
    return;
}
if line.trim() == crate::transport_capability::QUERY {
    if let Ok(capability) = crate::transport_capability::Features(32767).line() {
        let _ = write_stream.write_all(capability.as_bytes());
        let _ = write_stream.flush();
    }
    return;
}
'''
    path.write_text(text.replace(marker, injection + marker, 1))
    path = root / 'src/transport_endpoint.rs'
    text = path.read_text()
    marker = 'Features(BASE | 16 | 64 | 128 | 256 | 512)'
    if text.count(marker) != 1:
        raise ValueError('fixed feature seam differs')
    path.write_text(text.replace(marker, f'Features({FEATURES})', 1))
    files = {p.relative_to(root).as_posix(): sha(p) for p in sorted(root.rglob('*')) if p.is_file()}
    manifest = {'phase': 'ADR-0097 explicit acceptance candidate; default remains disabled',
                'base_manifest_sha256': sha(source.parent / 'source-manifest.json'),
                'features': FEATURES, 'fault_hooks': False, 'clipboard_spy': False,
                'native_windows_executed': False, 'release_accepted': False,
                'changed_files': sorted(k for k in actual if actual[k] != files[k]),
                'dependency_lock_unchanged': actual['Cargo.lock'] == files['Cargo.lock'],
                'source_files': files}
    (destination / 'source-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    return root


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--destination', type=Path, required=True)
    args = parser.parse_args()
    print(prepare(args.source, args.destination))


if __name__ == '__main__':
    main()
