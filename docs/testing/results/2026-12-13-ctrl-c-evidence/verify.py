#!/usr/bin/env python3
"""Verify archived evidence only; does not run product or Windows tests."""
from pathlib import Path
import gzip
import hashlib
import json

root = Path(__file__).resolve().parent
index = json.loads((root / 'index.json').read_text())
for entry in index['entries']:
    data = (root / entry['path']).read_bytes()
    assert len(data) == entry['bytes'], entry['path']
    assert hashlib.sha256(data).hexdigest() == entry['sha256'], entry['path']
    content = gzip.decompress(data) if entry['path'].endswith('.gz') else data
    assert hashlib.sha256(content).hexdigest() == entry['content_sha256'], entry['path']
repo = root.parents[3]
files = json.loads((root / 'source-fingerprints.json').read_text())
for name, digest in files.items():
    assert hashlib.sha256((repo / name).read_bytes()).hexdigest() == digest, name
print(f"Verified {len(index['entries'])} evidence entries and {len(files)} Go/module fingerprints; no product execution")
