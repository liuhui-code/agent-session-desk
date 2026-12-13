// ASD original MIT. Bounded signal producer; never retains terminal text.
use std::sync::{Arc, Mutex};
use std::time::Instant;
struct Latest { value:[u64;8], output:Option<Instant> }
#[derive(Clone, Copy)]
struct Slot { id: [u8;128], len: usize, state: u8, kind: u8, occurrence: u64, updated: u64 }
const EMPTY: Slot=Slot{id:[0;128],len:0,state:0,kind:0,occurrence:0,updated:0};
#[derive(Clone)]
struct State { output:u64, bell:u64, revision:u64, shell:Slot, progress:Slot, slots:[Slot;8], incomplete:bool }
impl Default for State {
 fn default()->Self { Self{output:0,bell:0,revision:0,shell:EMPTY,progress:EMPTY,slots:[EMPTY;8],incomplete:false} }
}
#[derive(Clone)]
pub struct Observer { local:State, shared:Arc<Mutex<Latest>> }
impl Default for Observer {
 fn default()->Self {Self{local:State::default(),shared:Arc::new(Mutex::new(Latest{value:[0;8],output:None}))}}
}
fn rank(state:u8)->u8 {match state {3=>5,5=>4,4=>3,2=>2,1=>1,_=>0}}
fn valid_id(id:&[u8])->bool {
 id.len()<=128 && (id.is_empty() || (id.split(|b|*b==b'/').count()<=8 && id.split(|b|*b==b'/').all(|s| !s.is_empty() && s.len()<=32 && s.iter().all(|b| b.is_ascii_alphanumeric()||b"_.+-".contains(b)))))
}
impl Observer {
 pub fn printable(&mut self){ self.local.output=self.local.output.saturating_add(1); }
 pub fn control(&mut self,b:u8){
  if b==7 {self.local.bell=self.local.bell.saturating_add(1);}
  else if matches!(b,8..=13){self.printable();}
 }
 fn revision(&mut self)->u64 {self.local.revision=self.local.revision.saturating_add(1);self.local.revision}
 fn changed(old:Slot,state:u8,kind:u8,revision:u64)->Slot {
  Slot{state,kind,occurrence:if old.state==state&&old.kind==kind {old.occurrence}else{revision},updated:revision,..old}
 }
 pub fn reset(&mut self){
  self.revision();self.local.shell=EMPTY;self.local.progress=EMPTY;self.local.slots=[EMPTY;8];self.local.incomplete=false;
 }
 pub fn osc(&mut self,p:&[&[u8]]){
  if p.iter().map(|s|s.len()).sum::<usize>()>4096 {self.local.incomplete=true;self.revision();return;}
  match p {
   [b"133",kind,rest @ ..] if matches!(*kind,b"A"|b"N"|b"C"|b"D")=>{
    if rest.iter().any(|p|matches!(*p,b"k=s"|b"k=c"|b"k=r")){return;}
    match *kind {
     b"A"|b"N"=>{self.reset();let n=self.revision();self.local.shell=Self::changed(EMPTY,1,0,n);}
     b"C"=>{let n=self.revision();self.local.shell=Self::changed(self.local.shell,2,0,n);}
     b"D" if self.local.shell.state==2=>{self.reset();let n=self.revision();self.local.shell=Self::changed(EMPTY,1,0,n);}
     _=>{}
    }
   }
   [b"9",b"4",rest @ ..]=>{
    let Some(raw)=rest.first() else {self.local.progress=EMPTY;self.revision();return;};
    if rest.len()>2 || rest.get(1).is_some_and(|v|v.len()>3||v.is_empty()||!v.iter().all(u8::is_ascii_digit)||std::str::from_utf8(v).ok().and_then(|s|s.parse::<u8>().ok()).is_none_or(|n|n>100)){return;}
    let state=match *raw {b"0"=>0,b"1"|b"3"=>2,b"2"=>5,b"4"=>6,_=>return};
    let n=self.revision();self.local.progress=if state==0 {EMPTY}else{Self::changed(self.local.progress,state,0,n)};
   }
   [b"7501",body] if *body!=b"?"=>self.program(body),
   _=>{}
  }
 }
 fn program(&mut self,body:&[u8]){
  let(mut state,mut id,mut kind)=(0u8,&b""[..],0u8);
  let(mut got_state,mut got_id,mut got_kind)=(false,false,false);
  for pair in body.split(|b|*b==b':') {
   let Some(eq)=pair.iter().position(|b|*b==b'=') else {continue;};
   let(k,v)=(&pair[..eq],&pair[eq+1..]);
   if k.len()>16||!k.iter().all(u8::is_ascii_lowercase)||!v.iter().all(|b|b.is_ascii_alphanumeric()||b"_.,+/=-".contains(b)){continue;}
   match k {
    b"state"=>{if got_state{return;}got_state=true;state=match v {b"idle"=>1,b"working"=>2,b"blocked"=>3,b"done"=>4,b"error"=>5,b"clear"=>7,_=>return};}
    b"id"=>{if got_id||!valid_id(v){return;}got_id=true;id=v;}
    b"kind"=>{if got_kind{return;}got_kind=true;kind=match v{b"permission"=>1,b"question"=>2,b"auth"=>3,_=>0};}
    _=>{}
   }
  }
  if state==0{return;}
  if state==7 {
   for slot in &mut self.local.slots {
    let sid=&slot.id[..slot.len];
    if id.is_empty()||sid==id||(sid.starts_with(id)&&sid.get(id.len())==Some(&b'/')){*slot=EMPTY;}
   }
   if id.is_empty(){self.local.incomplete=false;}
   self.revision();return;
  }
  let index=self.local.slots.iter().position(|s|s.state!=0&&&s.id[..s.len]==id).or_else(||self.local.slots.iter().position(|s|s.state==0));
  let Some(index)=index else {self.local.incomplete=true;self.revision();return;};
  let n=self.revision();let mut slot=Self::changed(self.local.slots[index],state,if state==3 {kind}else{0},n);
  slot.id=[0;128];slot.id[..id.len()].copy_from_slice(id);slot.len=id.len();self.local.slots[index]=slot;
 }
 fn value(&self)->[u64;8] {
  let winner=self.local.slots.iter().filter(|s|s.state!=0).max_by_key(|s|(rank(s.state),s.updated));
  let (slot,source)=if let Some(s)=winner {(*s,3)}else if self.local.progress.state!=0 {(self.local.progress,2)}else if self.local.shell.state!=0{(self.local.shell,1)}else{(EMPTY,0)};
  [self.local.output,self.local.bell,self.local.revision,slot.occurrence,slot.state as u64,source,slot.kind as u64,u64::from(self.local.incomplete||self.local.output==u64::MAX||self.local.bell==u64::MAX||self.local.revision==u64::MAX)]
 }
 pub fn publish(&mut self){if let Ok(mut target)=self.shared.lock(){let next=self.value();if next[0]!=target.value[0]{target.output=Some(Instant::now());}target.value=next;}}
 pub fn read(&self)->Option<[u64;9]>{self.shared.try_lock().ok().map(|v|{let mut result=[0;9];result[..8].copy_from_slice(&v.value);result[8]=v.output.map_or(u64::MAX,|at|at.elapsed().as_millis().min(u64::MAX as u128) as u64);result})}
}
#[cfg(test)]
#[path="program_observation_tests.rs"]
mod tests;
