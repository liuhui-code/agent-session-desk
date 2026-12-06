#!/usr/bin/env python3
"""Test actual owned view/codec/control modules, without missing upstream tests.

This is a separate private bin in a fresh copy. It neither stubs RPC/types nor
claims that cargo test --bin psmux or native Windows acceptance has passed.
"""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

MODULES = (
    'transport_worker_memory', 'transport_io_observation', 'transport_memory', 'capture_text', 'wire_record', 'frame_text', 'snapshot',
    'snapshot_memory', 'transport_view', 'wire_message', 'wire_json',
    'transport_capability', 'transport_bind', 'transport_endpoint_control',
)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--destination', type=Path, required=True)
    parser.add_argument('--target-dir', type=Path, required=True)
    args = parser.parse_args()
    source, output = args.source.resolve(), args.destination.resolve()
    if output.exists() or not (source / 'Cargo.lock').is_file():
        parser.error('existing fixed source and fresh destination required')
    shutil.copytree(source, output)
    original = {str(p.relative_to(source)): digest(p)
                for p in sorted(source.rglob('*')) if p.is_file()}
    with (output / 'Cargo.toml').open('a') as config:
        config.write('\n[[bin]]\nname="asd-transport-owned-probe"\n'
                     'path="owned-probe.rs"\n')
    (output / 'owned-probe.rs').write_text(
        ''.join(f'#[path="src/{name}.rs"] mod {name};\n' for name in MODULES)
        + 'fn main() {}\n')
    manifest = {'source_files': original, 'modules': MODULES,
                'layout_standins': False, 'native_windows': False,
                'whole_upstream_test_suite': False}
    (output.parent / (output.name + '-manifest.json')).write_text(
        json.dumps(manifest, indent=2) + '\n')
    return subprocess.run([
        'cargo', 'test', '--locked', '--offline', '--bin',
        'asd-transport-owned-probe', '--manifest-path', str(output / 'Cargo.toml'),
        '--target-dir', str(args.target_dir.resolve()), '--', '--test-threads=1',
    ], check=False).returncode


if __name__ == '__main__':
    raise SystemExit(main())
