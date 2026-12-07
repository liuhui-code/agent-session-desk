import argparse,json,subprocess,tempfile,time,shutil,re
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('build');p.add_argument('label');p.add_argument('patterns',nargs='+');a=p.parse_args();r=Path(__file__).parent
source=r/a.build
if source.suffix=='.jsonl':
 records=[d for l in source.read_text().splitlines() if (d:=json.loads(l)).get('reason')=='compiler-artifact' and d.get('executable')]
 source=Path(next(d['executable'] for d in records if d['target']['name']=='psmux'))
binary=r/(a.label+'-binary');shutil.copy2(source,binary)
with tempfile.TemporaryDirectory(prefix='asd-bounded-control-') as tmp:
 root=Path(tmp);cfg=root/'empty.conf';cfg.write_text('');env={'PATH':'/usr/bin:/bin','HOME':tmp,'USERPROFILE':tmp,'APPDATA':tmp,'LOCALAPPDATA':tmp,'TMPDIR':tmp,'TMP':tmp,'TEMP':tmp,'XDG_CONFIG_HOME':tmp,'XDG_STATE_HOME':tmp,'PSMUX_DATA_DIR':str(root/'registry'),'PSMUX_CONFIG_FILE':str(cfg),'PSMUX_NO_WARM':'1','PSMUX_ALLOW_NESTING':'1','TERM':'xterm-256color','SHELL':'/bin/sh','RUST_TEST_THREADS':'1'}
 results=[]
 for n,pattern in enumerate(a.patterns):
  at=time.monotonic();log=r/(a.label+'-'+str(n)+'.log')
  with log.open('wb') as out:ret=subprocess.run([str(binary),pattern,'--test-threads=1'],env=env,stdout=out,stderr=subprocess.STDOUT,timeout=900 if pattern == "" else 60)
  record={'filter':pattern,'exit':ret.returncode if not re.search(r'^running 0 tests$',log.read_text(),re.M) else 125,'seconds':round(time.monotonic()-at,3)};results.append(record);print(json.dumps(record),flush=True)
 (r/(a.label+'.json')).write_text(json.dumps(results,indent=2)+'\n')
 raise SystemExit(1 if any(d['exit'] for d in results) else 0)
