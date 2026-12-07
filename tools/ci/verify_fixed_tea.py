#!/usr/bin/env python3
"""Check every fixed Bubble Tea source file, patch and retained MIT license."""
import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify():
    source = ROOT / 'third_party/bubbletea'
    tools = ROOT / 'tools/experiments/tea-output-isolation'
    record = json.loads((source / 'ASD_SOURCE.json').read_text())
    if (record['module'] != 'charm.land/bubbletea/v2' or record['version'] != 'v2.1.2'
            or record['license'] != 'MIT'
            or record['upstream_zip_sha256'] != '234d50d77b43e87b1629c43295be45799352b1d088871eddf292a9bf950e1627'
            or record['go_module_h1'] != 'h1:vB3XAcHhLB2gR3HOHpwO3lHB3nbvaowIgL3e5x/DUZo='
            or record['patch_sha256'] != sha(tools / 'output.patch')
            or record['splitter_sha256'] != sha(tools / 'split/main.go')
            or record['package_names_sha256'] != sha(tools / 'package_names.json')):
        raise ValueError('fixed source provenance differs')
    actual = {}
    for path in source.rglob('*'):
        if path.is_symlink():
            raise ValueError('fixed source contains a symlink')
        if path.is_file() and path.name not in ('ASD_SOURCE.json', 'ASD_README.md'):
            actual[path.relative_to(source).as_posix()] = sha(path)
    if actual != record['files'] or actual['LICENSE'] != record['upstream_files']['LICENSE']:
        raise ValueError('generated source, tests or original license differ')
    if 'replace charm.land/bubbletea/v2 => ./third_party/bubbletea' not in (ROOT / 'go.mod').read_text():
        raise ValueError('parent no longer selects the reviewed fixed source')
    print(f"Fixed Bubble Tea v2.1.2: {len(actual)} files and original MIT license verified")


if __name__ == '__main__':
    verify()
