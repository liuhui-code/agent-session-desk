#!/usr/bin/env python3
"""Check every fixed Ultraviolet source file, patch and retained MIT license."""
import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def verify():
    source = ROOT / 'third_party/ultraviolet'
    tools = ROOT / 'tools/experiments/ultraviolet-input'
    record = json.loads((source / 'ASD_SOURCE.json').read_text())
    if (record['module'] != 'github.com/charmbracelet/ultraviolet' or record['version'] != 'v0.0.0-20261008173134-6b8d4baf91b4'
            or record['license'] != 'MIT'
            or record['upstream_zip_sha256'] != '87eb57acb5fec6e392f7b3d0a1b2766161637d426c72288b2912752bdaa55796'
            or record['go_module_h1'] != 'h1:hISLzUbwcvJbGoNR6A3L/TpguRRnACBmZOee8LcHLJw='
            or record['patch_sha256'] != sha(tools / 'input.patch')
            or record['splitter_sha256'] != sha(ROOT / 'tools/experiments/tea-output-isolation/split/main.go')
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
    if 'replace github.com/charmbracelet/ultraviolet => ./third_party/ultraviolet' not in (ROOT / 'go.mod').read_text():
        raise ValueError('parent no longer selects the reviewed fixed source')
    print(f"Fixed Ultraviolet v0.0.0-20261008173134-6b8d4baf91b4: {len(actual)} files and original MIT license verified")


if __name__ == '__main__':
    verify()
