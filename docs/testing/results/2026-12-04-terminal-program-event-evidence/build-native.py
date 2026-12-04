from pathlib import Path
import subprocess,json,hashlib,shutil,time
repo=Path('/Users/liuhui/Documents/code/agent-session-desk')
root=Path('/private/tmp/asd-v2-events-20261204')
source=root/'final-source/psmux-alpha.1'
target=Path('/private/tmp/asd-v2-backend-deadlines-20261204/native-target')
results=[]
roles=[('service',[]),('normal',None),('delay',['--capture-delay-ms','900']),('timeout',['--capture-delay-ms','4000']),('control',['--control-delay-ms','5']),('publish',['--publish-delay-ms','4000']),('fault',['fault']),('native-race',['--finish-delay-ms','900','--watch-poll-delay-ms','300']),('reader-race',['--capture-delay-ms','4000','--finish-delay-ms','1000','--watch-poll-delay-ms','100'])]
def run(args,log):
 with log.open('wb') as out:
  r=subprocess.run(args,cwd=repo,stdout=out,stderr=subprocess.STDOUT)
 if r.returncode:
  print(log.name,'failed',r.returncode,flush=True)
  raise SystemExit(r.returncode)
for role,options in roles:
 if options is None: build_source=source
 else:
  fixture=root/('final-'+role)
  script='prepare_input_fault.py' if role=='fault' else 'prepare_endpoint_fixture.py'
  args=['python3','-B',str(repo/'tools/experiments/psmux-transport-v2'/script),'--source',str(source),'--destination',str(fixture)]
  if role!='fault': args+=options
  run(args,root/'evidence'/('final-'+role+'-prepare.txt'))
  build_source=fixture/'psmux-alpha.1'
 manifest=build_source/'Cargo.toml'
 run(['cargo','clean','--manifest-path',str(manifest),'--target-dir',str(target),'-p','psmux'],root/'evidence'/('final-'+role+'-clean.txt'))
 start=time.monotonic()
 run(['cargo','build','--offline','--locked','--manifest-path',str(manifest),'--target-dir',str(target),'--bin','psmux'],root/'evidence'/('final-'+role+'-build.txt'))
 binary=root/'bin'/('final-'+role)/'psmux'
 binary.parent.mkdir(parents=True,exist_ok=True)
 shutil.copy2(target/'debug/psmux',binary)
 results.append({'role':role,'seconds':round(time.monotonic()-start,3),'bytes':binary.stat().st_size,'sha256':hashlib.sha256(binary.read_bytes()).hexdigest()})
 (root/'evidence/native-builds.json').write_text(json.dumps(results,indent=2)+'\n')
 print('built',role,results[-1]['bytes'],flush=True)
