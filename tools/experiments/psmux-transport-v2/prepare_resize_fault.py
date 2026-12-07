#!/usr/bin/env python3
"""Fingerprint one controlled slow resize boundary; never a runtime profile."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def replace(path, old, new):
    text = path.read_text()
    if text.count(old) != 1:
        raise ValueError('fixed resize seam differs')
    path.write_text(text.replace(old, new, 1))


def prepare(source, destination):
    manifest = source.parent / 'source-manifest.json'
    if (destination.exists() or destination.is_symlink() or manifest.is_symlink()
            or source.is_symlink() or any(p.is_symlink() for p in source.rglob('*'))):
        raise ValueError('fresh destination and regular fingerprinted source required')
    base = json.loads(manifest.read_text())
    actual = {p.relative_to(source).as_posix(): sha(p) for p in source.rglob('*') if p.is_file()}
    if destination.exists() or actual != base['source_files']:
        raise ValueError('fresh destination and exact source required')
    root = destination / 'psmux-alpha.1'
    shutil.copytree(source, root)
    replace(root / 'src/main.rs', 'mod types;', 'mod types;\nmod asd_resize_fixture;')
    body = '''// TEST ONLY: no terminal/auth values, no replacement API or input.
use std::sync::atomic::{AtomicBool,Ordering};
static FIRED: AtomicBool=AtomicBool::new(false);
static CALLS: std::sync::atomic::AtomicUsize=std::sync::atomic::AtomicUsize::new(0);
pub fn wait(pane:usize) {
 let Some(arm)=std::env::var_os("ASD_TEST_RESIZE_ARM") else{return;};
 if std::fs::read_to_string(arm).ok().and_then(|s|s.trim().parse::<usize>().ok())!=Some(pane) {return;}
 let calls=CALLS.fetch_add(1,Ordering::AcqRel)+1;
 if let Some(path)=std::env::var_os("ASD_TEST_RESIZE_CALLS") {std::fs::write(path,calls.to_string()).unwrap();}
 if FIRED.swap(true,Ordering::AcqRel){return;}
 if let Some(path)=std::env::var_os("ASD_TEST_RESIZE_ENTERED") {std::fs::write(path,b"entered").unwrap();}
 std::thread::sleep(std::time::Duration::from_millis(900));
}
'''
    asynchronous = (root / 'src/native_resize_job.rs').exists()
    if asynchronous:
        body += '''struct Slow {inner:Box<dyn portable_pty::ResizeHandle>,pane:usize}
impl portable_pty::ResizeHandle for Slow {
 fn resize(&mut self,size:portable_pty::PtySize)->anyhow::Result<()> {
  wait(self.pane);self.inner.resize(size)
 }
}
pub fn wrap(inner:Box<dyn portable_pty::ResizeHandle>,pane:usize)->Box<dyn portable_pty::ResizeHandle> {
 Box::new(Slow{inner,pane})
}
'''
        replace(root / 'src/native_resize_job.rs',
                'let handle = p.master.try_clone_resizer().map_err(|_| bad("native-unsupported"))?;',
                'let handle = crate::asd_resize_fixture::wrap(p.master.try_clone_resizer().map_err(|_| bad("native-unsupported"))?,p.id);')
    else:
        replace(root / 'src/tree.rs',
                'let _ = crate::resize_observation::record(pane.master.resize(',
                'crate::asd_resize_fixture::wait(pane.id);\n                        let _ = crate::resize_observation::record(pane.master.resize(')
    (root / 'src/asd_resize_fixture.rs').write_text(body)
    files = {p.relative_to(root).as_posix(): sha(p) for p in root.rglob('*') if p.is_file()}
    record = {'fixture_only': True, 'base_manifest_sha256': sha(manifest),
              'slow_pane': 'numeric identity from owned arm file', 'delay_ms': 900, 'asynchronous_boundary': asynchronous,
              'original_resize_called': True, 'input_replaced': False,
              'source_files': files}
    (destination / 'source-manifest.json').write_text(json.dumps(record, indent=2) + '\n')
    return root


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--source', type=Path, required=True)
    p.add_argument('--destination', type=Path, required=True)
    a = p.parse_args()
    print(prepare(a.source.resolve(), a.destination.resolve()))
