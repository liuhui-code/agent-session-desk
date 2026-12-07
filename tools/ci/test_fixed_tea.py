#!/usr/bin/env python3
"""Run retained upstream tests on the production dependency graph, in isolation.

Only temporary mod/sum files get the upstream dev test dependencies. No edits to
production requirements or module sums; Windows execution is recorded separately.
"""
import argparse
import json
from pathlib import Path
import shutil
import subprocess
import time

ROOT = Path(__file__).resolve().parents[2]


def run(destination):
    destination = destination.resolve()
    destination.mkdir()  # Keep previous evidence, never overwrite it.
    mod = destination / 'upstream-tests.mod'
    shutil.copyfile(ROOT / 'go.mod', mod)
    shutil.copyfile(ROOT / 'go.sum', mod.with_suffix('.sum'))
    # Go resolves a local replace relative to the main module root (cwd).
    dependencies = ['github.com/charmbracelet/x/exp/golden@v0.1.0',
                    'github.com/aymanbagabas/go-udiff@v0.4.1']
    subprocess.run(['go', 'mod', 'edit', '-modfile=' + str(mod),
                    *['-require=' + d for d in dependencies]], cwd=ROOT, check=True)
    start = time.monotonic()
    with (destination / 'upstream-tests.log').open('wb') as log:
        result = subprocess.run(['go', 'test', '-race', '-mod=mod', '-modfile=' + str(mod),
                                 'charm.land/bubbletea/v2', '-count=1', '-timeout=2m'],
                                cwd=ROOT, stdout=log, stderr=subprocess.STDOUT, timeout=180)
    record = {'module': 'charm.land/bubbletea/v2', 'version': 'v2.1.2',
              'dev_test_dependencies': dependencies, 'exit_code': result.returncode,
              'seconds': time.monotonic() - start,
              'scope': 'all retained upstream tests; parent product graph; local OS only'}
    (destination / 'result.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))
    if result.returncode:
        raise SystemExit(result.returncode)


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--output', type=Path, required=True)
    run(p.parse_args().output)
