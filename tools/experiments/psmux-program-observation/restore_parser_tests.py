#!/usr/bin/env python3
"""Restore omitted fixed MIT parser tests into a fresh test-only source copy."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
import shutil
import tarfile

UPSTREAM = '1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844'
PREFIX = 'psmux-20aa1d7254ee93f64dafa059ef89341d9767470a'

def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def restore(source, archive, destination):
    if destination.exists() or digest(archive) != UPSTREAM:
        raise ValueError('fixed archive and fresh destination required')
    before = json.loads((source.parent / 'source-manifest.json').read_text())['source_files']
    actual = {p.relative_to(source).as_posix(): digest(p)
              for p in source.rglob('*') if p.is_file()}
    if actual != before or any(p.is_symlink() for p in source.rglob('*')):
        raise ValueError('prepared source changed')
    shutil.copytree(source, destination)
    added = {}
    with tarfile.open(archive) as t:
        for member in t.getmembers():
            path = PurePosixPath(member.name)
            if not member.isfile() or len(path.parts) < 3 or path.parts[:2] != (PREFIX, 'tests-rs'):
                continue
            if path.is_absolute() or '..' in path.parts or member.size > 2 << 20:
                raise ValueError('unsafe test member')
            relative = PurePosixPath(*path.parts[1:])
            target = destination / relative
            if target.exists():
                continue  # never replace an existing ASD adaptation or test
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(t.extractfile(member).read())
            added[str(relative)] = digest(target)
    after = {p.relative_to(destination).as_posix(): digest(p)
             for p in destination.rglob('*') if p.is_file()}
    if any(after.get(k) != v for k, v in before.items()):
        raise ValueError('original source changed')
    report = {'upstream_sha256': UPSTREAM, 'unchanged_source_files': len(before),
              'added_test_inputs': added, 'production_overlay': False}
    (destination.parent / 'restored-parser-tests.json').write_text(json.dumps(report, indent=2)+'\n')

if __name__ == '__main__':
    p = argparse.ArgumentParser()
    p.add_argument('--source', type=Path, required=True)
    p.add_argument('--archive', type=Path, required=True)
    p.add_argument('--destination', type=Path, required=True)
    a = p.parse_args()
    restore(a.source, a.archive, a.destination)
