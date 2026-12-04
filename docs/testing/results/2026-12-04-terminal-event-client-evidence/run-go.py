from pathlib import Path
import collections,json,subprocess,time,sys
root=Path('/private/tmp/asd-v2-event-client-20261204/evidence')
results={}
for name,args in [('all',['go','test','-json','./...']),('race',['go','test','-race','-json','./...']),('vet',['go','vet','./...']),('modules',['go','mod','verify'])]:
 log=root/(name+('.jsonl' if name in ['all','race'] else '.txt'))
 start=time.monotonic()
 with log.open('wb') as f: r=subprocess.run(args,stdout=f,stderr=subprocess.STDOUT)
 info={'exit_code':r.returncode,'seconds':round(time.monotonic()-start,3)}
 if name in ['all','race']:
  tests=collections.Counter();packages=collections.Counter();skips=[]
  for line in log.read_text().splitlines():
   try: event=json.loads(line)
   except ValueError: continue
   action=event.get('Action')
   if action in ['pass','fail','skip']:
    (tests if 'Test' in event else packages)[action]+=1
    if action=='skip' and 'Test' in event: skips.append(event['Test'])
  info.update(tests=dict(tests),packages=dict(packages),skips=skips)
 results[name]=info
 (root/'go-checks.json').write_text(json.dumps(results,indent=2)+'\n')
 print(name,json.dumps(info),flush=True)
 if r.returncode:sys.exit(r.returncode)
