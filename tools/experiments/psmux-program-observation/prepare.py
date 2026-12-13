#!/usr/bin/env python3
"""Prepare ADR-0103 from the exact shipped ADR-0098 MIT source archive."""
from pathlib import Path, PurePosixPath
import argparse
import hashlib
import json
import shutil
import stat
import subprocess
import zipfile

HERE=Path(__file__).resolve().parent
BASE_SHA256='7c716f46108788505260c7517e30bc9565f538d6a26b1004771d76ab63eb5002'
ICON_SHA256='35919d08aa07023622e362ff86acc75eae88346c1d3e3b41fc61298ad7a6530c'
MODULES=['transport_view.rs','transport_view_tests.rs','transport_capture.rs',
         'transport_view_json.rs','transport_encode_work.rs','transport_view_notify.rs',
         'transport_capability.rs']
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def prepare(archive,destination,icon):
 if sha(archive)!=BASE_SHA256:raise ValueError('Shipped baseline source differs')
 if sha(icon)!=ICON_SHA256:raise ValueError('Fixed upstream icon differs')
 if destination.exists():raise ValueError('Fresh destination required')
 with zipfile.ZipFile(archive) as z:
  members=z.infolist()
  if len(members)>500 or sum(v.file_size for v in members)>32<<20:raise ValueError('Archive capacity')
  for v in members:
   p=PurePosixPath(v.filename)
   if p.is_absolute() or not p.parts or p.parts[0]!='psmux-alpha.1' or '..' in p.parts or ':' in v.filename or '\\' in v.filename or stat.S_ISLNK(v.external_attr>>16):raise ValueError('Archive path')
  z.extractall(destination)
 root=destination/'psmux-alpha.1';before={p.relative_to(root).as_posix():sha(p) for p in root.rglob('*') if p.is_file()}
 (root/'assets').mkdir(exist_ok=True);shutil.copyfile(icon,root/'assets/psmux.ico')
 for name in ['process_kill','process_info']:(root/'src/platform'/name).mkdir(parents=True,exist_ok=True)
 for extra in [['--check'],[]]:subprocess.run(['git','apply',*extra,str(HERE/'parser.patch')],cwd=root,check=True,capture_output=True)
 for name in ['program_observation.rs','program_observation_tests.rs']:shutil.copyfile(HERE/name,root/'crates/vt100-psmux/src'/name)
 shutil.copyfile(HERE/'parser_tests.rs',root/'crates/vt100-psmux/tests/asd_program_observation.rs')
 p=root/'crates/vt100-psmux/Cargo.toml';p.write_text(p.read_text()+'\n[[test]]\nname = "asd_program_observation"\npath = "tests/asd_program_observation.rs"\n')
 for name in MODULES:shutil.copyfile(HERE.parent/'psmux-transport-v2'/name,root/'src'/name)
 for name in ['src/server/connection.rs','src/transport_endpoint.rs']:
  p=root/name;s=p.read_text();old='Features(16383)'
  if old not in s:raise ValueError('Registered runtime feature seam differs')
  p.write_text(s.replace(old,'Features(32767)'))
 files={p.relative_to(root).as_posix():sha(p) for p in sorted(root.rglob('*')) if p.is_file()}
 manifest={'adr':'0103','baseline_source_sha256':BASE_SHA256,'features':32767,'fault_hooks':False,
           'dependency_lock_unchanged':files['Cargo.lock']==before['Cargo.lock'],
           'changed_files':sorted(k for k,v in files.items() if before.get(k)!=v),'source_files':files}
 (destination/'source-manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
 return root
if __name__=='__main__':
 p=argparse.ArgumentParser();p.add_argument('--archive',type=Path,required=True);p.add_argument('--icon',type=Path,required=True);p.add_argument('--destination',type=Path,required=True);a=p.parse_args();print(prepare(a.archive,a.destination,a.icon))
