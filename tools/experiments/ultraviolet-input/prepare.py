#!/usr/bin/env python3
"""Prepare a fixed MIT Ultraviolet source/patch; retain all original tests.

Generated files are split by Go AST declarations, with unchanged bodies,
imports and build constraints. This never changes the parent go.mod.
"""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import shutil
import stat
import subprocess
import tempfile
import zipfile

HERE = Path(__file__).resolve().parent
ZIP_SHA256 = "87eb57acb5fec6e392f7b3d0a1b2766161637d426c72288b2912752bdaa55796"
PREFIX = "github.com/charmbracelet/ultraviolet@v0.0.0-20261008173134-6b8d4baf91b4/"
H1 = "h1:hISLzUbwcvJbGoNR6A3L/TpguRRnACBmZOee8LcHLJw="


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def hashes(root):
    return {p.relative_to(root).as_posix(): sha(p)
            for p in sorted(root.rglob('*')) if p.is_file()}


def validate_patch(patch):
    # Unified context has a mandatory leading space; lint the real additions,
    # not the patch container's space+tab / context blank lines.
    for line in patch.read_text().splitlines():
        if line.startswith('+') and not line.startswith('+++'):
            added = line[1:]
            if added != added.rstrip() or (' \t' in added[:len(added) - len(added.lstrip())]):
                raise ValueError('added source whitespace differs')


def prepare(archive, destination, patch=None):
    if patch:
        validate_patch(patch)
    destination = destination.absolute()
    if destination.exists() or destination.is_symlink() or sha(archive) != ZIP_SHA256:
        raise ValueError('fixed archive and fresh destination required')
    destination.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='asd-fixed-tea-', dir=destination.parent) as tmp:
        source = Path(tmp) / 'upstream'
        source.mkdir()
        with zipfile.ZipFile(archive) as z:
            seen, total = set(), 0
            for entry in z.infolist():
                if not entry.filename.startswith(PREFIX):
                    raise ValueError('fixed archive root differs')
                name = entry.filename.removeprefix(PREFIX)
                p = PurePosixPath(name)
                if (p.is_absolute() or '..' in p.parts or '\\' in name or ':' in name
                        or stat.S_ISLNK(entry.external_attr >> 16) or name in seen):
                    raise ValueError('unsafe fixed source member')
                seen.add(name)
                total += entry.file_size
                if entry.file_size > 2 << 20 or total > 32 << 20 or len(seen) > 1024:
                    raise ValueError('source archive exceeds preparation bound')
                target = source.joinpath(*p.parts)
                if entry.is_dir():
                    target.mkdir(parents=True, exist_ok=True)
                else:
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_bytes(z.read(entry))
        original = hashes(source)
        if patch:
            for flags in [['--check'], []]:
                subprocess.run(['git', 'apply', *flags, str(patch.resolve())],
                               cwd=source, check=True, capture_output=True)
        patched = hashes(source)
        splitter = HERE.parent / 'tea-output-isolation/split/main.go'
        subprocess.run(['go', 'run', str(splitter), '--source', str(source),
                        '--destination', str(destination), '--packages', str(HERE / 'package_names.json')],
                       check=True, timeout=60)
        for p in destination.rglob('*.go'):
            if not p.name.endswith('_test.go') and len(p.read_text().splitlines()) > 500:
                raise ValueError('generated product Go exceeds 500 lines')
        record = {'module': 'github.com/charmbracelet/ultraviolet', 'version': 'v0.0.0-20261008173134-6b8d4baf91b4',
                  'license': 'MIT', 'upstream_zip_sha256': ZIP_SHA256, 'go_module_h1': H1,
                  'patch_sha256': sha(patch) if patch else None,
                  'splitter_sha256': sha(splitter), 'package_names_sha256': sha(HERE / 'package_names.json'),
                  'go_version': subprocess.check_output(['go', 'version']).decode().strip(),
                  'upstream_files': original, 'patched_files': patched,
                  'files': hashes(destination), 'native_windows_executed': False,
                  'default_v2_accepted': False}
        (destination / 'ASD_SOURCE.json').write_text(json.dumps(record, indent=2) + '\n')
    return record


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--archive', type=Path, required=True)
    p.add_argument('--destination', type=Path, required=True)
    p.add_argument('--patch', type=Path)
    a = p.parse_args()
    r = prepare(a.archive, a.destination, a.patch)
    print(json.dumps({'files': len(r['files']), 'upstream_sha256': ZIP_SHA256,
                      'patch_sha256': r['patch_sha256']}))


if __name__ == '__main__':
    main()
