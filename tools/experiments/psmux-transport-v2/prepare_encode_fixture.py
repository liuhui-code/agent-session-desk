#!/usr/bin/env python3
"""Pause the original v2 encoder in a fresh, hash-verified test-only copy."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(source, destination, milliseconds, control_delay=0, ready_marker=False):
    source, destination = source.resolve(), destination.resolve()
    manifest = json.loads((source.parent / 'source-manifest.json').read_text())
    actual = {p.relative_to(source).as_posix(): sha(p) for p in source.rglob('*') if p.is_file()}
    if (destination.exists() or actual != manifest['source_files']
            or any(p.is_symlink() for p in source.rglob('*'))
            or not 0 <= milliseconds <= 4000 or not 0 <= control_delay <= 4000
            or milliseconds + control_delay == 0):
        raise ValueError('fresh destination, fixed source and bounded delay required')
    marker = '        let shared = if c.features.0 & 32 != 0 {'
    locations = [(p, p.read_text()) for p in source.glob('src/transport_*.rs')
                 if marker in p.read_text()]
    if len(locations) != 1 or locations[0][1].count(marker) != 1:
        raise ValueError('exact original encoder seam required')
    path, text = locations[0]
    injection = '''        // TEST ONLY: original bounded encoder still executes after this pause.
        if r.seq == 2 {
            if let Some(path) = std::env::var_os("ASD_TEST_ENCODE_ENTERED") {
                let _ = std::fs::write(path, b"");
            }
            std::thread::sleep(std::time::Duration::from_millis(DELAY));
            if let Some(path) = std::env::var_os("ASD_TEST_ENCODE_ENTERED") {
                let _ = std::fs::write(std::path::PathBuf::from(path).with_extension("done"), b"");
            }
        }
'''.replace('DELAY', str(milliseconds))
    root = destination / source.name
    shutil.copytree(source, root)
    if milliseconds:
        (root / path.relative_to(source)).write_text(text.replace(marker, injection + marker, 1))
    if control_delay:
        io = root / 'src/transport_endpoint_io.rs'
        original = io.read_text()
        seam = '        if result.is_err() {'
        if original.count(seam) != 1:
            raise ValueError('exact control Write return seam required')
        pause = '''        // TEST ONLY: one public pong is visible before its original call returns.
        if kind == Kind::Control && result.is_ok() && data.windows(b"\\"nonce\\":7813,".len()).any(|v| v == b"\\"nonce\\":7813,") {
            if let Some(path) = std::env::var_os("ASD_TEST_CONTROL_WRITE_ENTERED") { let _ = std::fs::write(path, b""); }
            std::thread::sleep(Duration::from_millis(CONTROL_DELAY));
            if let Some(path) = std::env::var_os("ASD_TEST_CONTROL_WRITE_ENTERED") { let _ = std::fs::write(std::path::PathBuf::from(path).with_extension("done"), b""); }
        }
'''.replace('CONTROL_DELAY', str(control_delay))
        io.write_text(original.replace(seam, pause + seam, 1))
    if ready_marker:
        work = root / 'src/transport_encode_work.rs'
        original = work.read_text()
        seam = '    r.step = Step::Encode(captured, info);'
        if original.count(seam) != 1:
            raise ValueError('exact Main encode handoff seam required')
        note = '''    // TEST ONLY structural marker, never source text.
    if r.seq == 2 { if let Some(path) = std::env::var_os("ASD_TEST_JOB_READY") { let _ = std::fs::write(path, b""); } }
'''
        work.write_text(original.replace(seam, seam + '\n' + note, 1))
    result = {'base_manifest_sha256': sha(source.parent / 'source-manifest.json'),
              'encoder_delay_ms': milliseconds, 'control_return_delay_ms': control_delay,
              'ready_marker': ready_marker, 'test_only': True,
              'real_encoder_preserved': True, 'native_windows_executed': False,
              'source_files': {p.relative_to(root).as_posix(): sha(p)
                               for p in sorted(root.rglob('*')) if p.is_file()}}
    (destination / 'source-manifest.json').write_text(json.dumps(result, indent=2) + '\n')
    return root


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--source', type=Path, required=True)
    parser.add_argument('--destination', type=Path, required=True)
    parser.add_argument('--delay-ms', type=int, default=900)
    parser.add_argument('--control-return-delay-ms', type=int, default=0)
    parser.add_argument('--ready-marker', action='store_true')
    args = parser.parse_args()
    print(prepare(args.source, args.destination, args.delay_ms, args.control_return_delay_ms, args.ready_marker))


if __name__ == '__main__':
    main()
