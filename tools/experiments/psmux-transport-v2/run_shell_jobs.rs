// ASD original MIT. One indefinite job, bounded completions, original native source.
use crate::{control_command::{Detached,Guard,Witness},format_task_topology::Stamp,format_task::RunShellPermit,
    run_shell_collect::{self as collect,Failure},transport_memory::{global,Lease,SharedText},types::{AppState,CtrlReq}};
use std::{sync::{Arc,Weak,Mutex,mpsc,atomic::{AtomicBool,AtomicU64,Ordering}},time::{Instant,Duration}};
const JOB:usize=6*1024*1024;
const DESC:usize=64*1024;
const OWNER:usize=16*1024;
const HEADROOM:usize=12*1024*1024;
static SEQUENCE:AtomicU64=AtomicU64::new(1);
enum Slot {Empty,Running(u64),Ready(Reply)}
struct Life {alive:AtomicBool,slots:Mutex<[Slot;2]>,_memory:Lease}
#[derive(Default)]
pub struct Owner(Option<Arc<Life>>);
impl Drop for Owner {fn drop(&mut self){if let Some(life)=&self.0 {
    life.alive.store(false,Ordering::Release);
    let retired={let mut slots=life.slots.lock().unwrap_or_else(std::sync::PoisonError::into_inner);std::mem::replace(&mut *slots,[Slot::Empty,Slot::Empty])};drop(retired);
}}}
struct Source {session:usize,pane:Option<(usize,Stamp)>}
impl Source {
    fn capture(app:&AppState)->Option<Self> {
        if !crate::legacy_state::tree_safe(app){return None;}
        let pane=if app.windows.is_empty(){None}else{
            let w=app.windows.get(app.active_idx)?;
            let p=w.floating_focus.and_then(|i|w.floating.get(i).map(|f|&f.pane))
                .or_else(||crate::tree::active_pane(&w.root,&w.active_path))?;
            Some((w.id,Stamp::new(p)))
        };Some(Self{session:app.session_id,pane})
    }
    fn valid(&self,app:&AppState)->bool {
        if self.session!=app.session_id||!crate::legacy_state::tree_safe(app){return false;}
        let Some((id,stamp))=&self.pane else{return true;};
        let Some(w)=app.windows.iter().find(|w|w.id==*id) else{return false;};
        let Ok(pos)=crate::format_task_topology::locate(w,stamp.id) else{return false;};
        let tiled=crate::tree::count_panes(&w.root);
        let p=if pos<tiled {crate::tree::get_nth_pane(&w.root,pos)}else{w.floating.get(pos-tiled).map(|f|&f.pane)};
        p.is_some_and(|p|stamp.matches(p))
    }
}
pub enum Delivery {Popup(Option<crate::run_shell_completion::Signal>),Reply(crate::run_shell_completion::ReplySender)}
enum ResponseMemory {Ticket(Arc<Ticket>),Rejected{_memory:Lease,_slot:RunShellPermit}}
pub struct Response {pub value:Result<SharedText,Failure>,_memory:ResponseMemory}
pub struct Request {command:Option<String>,delivery:Option<Delivery>,slot:Option<RunShellPermit>,memory:Option<Lease>,descriptor:Option<Lease>,until:Instant,watch:Option<crate::input_origin::CloseWatch>,failure:Failure}
struct Paid {command:String,memory:Lease,descriptor:Lease}
fn reserve(command:String,delivery:Delivery)->Result<Box<Request>,Failure> {
    let started=Instant::now();
    if command.len()>65536||command.capacity()>131072{return Err(Failure::Resource);}
    let Some(mut memory)=global().take_below(JOB+DESC+OWNER,crate::transport_memory::LIMIT-HEADROOM) else{return Err(Failure::Resource);};
    let descriptor=memory.split(DESC).unwrap();let paid=Paid{command,memory,descriptor};
    let Some(slot)=crate::format_task::run_shell_slot()else{return Err(Failure::Resource);};
    Ok(Box::new(Request{command:Some(paid.command),delivery:Some(delivery),slot:Some(slot),memory:Some(paid.memory),descriptor:Some(paid.descriptor),until:crate::control_command::original_deadline().unwrap_or(started+Duration::from_secs(3)).min(started+Duration::from_secs(3)),watch:None,failure:Failure::Closed}))
}
pub fn popup(command:String)->Result<Box<Request>,Failure>{reserve(command,Delivery::Popup(None))}
pub fn query(command:String)->Result<(Box<Request>,crate::run_shell_completion::ReplyReceiver),Failure>{
    // Reserve before allocating the response cell. An admission refusal never starts a child.
    let mut request=popup(command)?;let memory=request.descriptor.as_mut().unwrap().split(crate::run_shell_completion::CHANNEL).ok_or(Failure::Resource)?;
    let (send,receive)=crate::run_shell_completion::reply(memory);request.delivery=Some(Delivery::Reply(send));Ok((request,receive))
}
impl Request {
    pub fn source(&mut self,origin:Option<&crate::input_origin::Origin>)->bool{
        if self.watch.is_some(){self.failure=Failure::Resource;return false;}
        let Some(origin)=origin else{return true;};
        let Some(memory)=self.descriptor.as_mut().and_then(|m|m.split(crate::input_origin::CloseWatch::bytes()))else{self.failure=Failure::Resource;return false;};
        self.watch=origin.close_watch(memory);if self.watch.is_none(){self.failure=Failure::Resource;return false;}true
    }
    pub fn completion(&mut self,commands:&Vec<String>)->Result<crate::run_shell_completion::Completion,Failure>{
        if !matches!(self.delivery,Some(Delivery::Popup(None)))||commands.len()>64{return Err(Failure::Resource);}
        let size=commands.iter().try_fold(commands.capacity().checked_mul(std::mem::size_of::<String>()).ok_or(Failure::Resource)?,|n,s|n.checked_add(s.capacity()).ok_or(Failure::Resource))?;
        if size>128*1024{return Err(Failure::Resource);}
        let memory=self.memory.as_mut().and_then(|m|m.split(size+crate::run_shell_completion::CHANNEL)).ok_or(Failure::Resource)?;
        let (signal,completion)=crate::run_shell_completion::completion(memory);self.delivery=Some(Delivery::Popup(Some(signal)));Ok(completion)
    }
}
impl Drop for Request {fn drop(&mut self){
    if let Some(Delivery::Reply(send))=self.delivery.take(){
        if let (Some(slot),Some(memory))=(self.slot.take(),self.descriptor.take()){
            let _=send.try_send(Response{value:Err(if self.failure==Failure::Closed&&Instant::now()>=self.until {Failure::Expired}else{self.failure}),_memory:ResponseMemory::Rejected{_memory:memory,_slot:slot}});
        }
    }
}}
struct Ticket {source:Source,started:AtomicBool,watch:Option<crate::input_origin::CloseWatch>,witness:Option<Witness>,owner:Weak<Life>,index:usize,token:u64,until:Instant,_origin:Option<Detached>,_slot:RunShellPermit,_memory:Lease}
impl Ticket {
    fn alive(&self)->bool {self.watch.as_ref().is_none_or(|o|!o.closed())&&self.witness.as_ref().is_none_or(|w|!w.source_closed())&&self.owner.upgrade().is_some_and(|o|o.alive.load(Ordering::Acquire))}
    fn pre_start(&self,app:&AppState)->Result<(),Failure>{
        if Instant::now()>=self.until{return Err(Failure::Expired);}
        if !self.alive()||self.witness.as_ref().is_some_and(|w|!w.valid()){return Err(Failure::Closed);}
        if !self.source.valid(app){return Err(Failure::Target);}Ok(())
    }
    fn publish(&self,reply:Reply){
        let Some(owner)=self.owner.upgrade() else{return;};let mut value=Some(reply);
        {let mut slots=owner.slots.lock().unwrap_or_else(std::sync::PoisonError::into_inner);
         if owner.alive.load(Ordering::Acquire)&&matches!(slots[self.index],Slot::Running(token) if token==self.token){slots[self.index]=Slot::Ready(value.take().unwrap());}}
        if value.is_none(){crate::types::wake_server_loop();}
        drop(value);
    }
}
pub struct Start {response:mpsc::SyncSender<Result<(),Failure>>,ticket:Arc<Ticket>}
pub fn start(app:&AppState,request:Box<Start>){let _=request.response.try_send(request.ticket.pre_start(app));}
struct Reply {delivery:Delivery,response:Response}
pub struct Job {command:String,target:String,ticket:Arc<Ticket>,delivery:Option<Delivery>,memory:Option<Lease>,main:Option<mpsc::Sender<CtrlReq>>}
impl Job {
    fn run_inner(&mut self)->Result<SharedText,Failure>{
        let expanded=crate::util::expand_run_shell_path(&self.command);
        if expanded.len()>65536||expanded.capacity()>131072{return Err(Failure::Resource);}
        let mut command=crate::commands::build_run_shell_command(&expanded);
        drop(expanded);
        if !self.target.is_empty(){command.env("PSMUX_TARGET_SESSION",&self.target);}
        if let Some(main)=&self.main {
            let (send,receive)=mpsc::sync_channel(1);
            main.send(CtrlReq::RunShellStart(Box::new(Start{ticket:self.ticket.clone(),response:send}))).map_err(|_|Failure::Closed)?;
            let left=self.ticket.until.saturating_duration_since(Instant::now());
            receive.recv_timeout(left).map_err(|_|Failure::Expired)??;
        }
        // Direct in-process callers have just validated on Main. Recheck time
        // and liveness after command construction, before the only spawn call.
        if !self.ticket.alive()||self.ticket.witness.as_ref().is_some_and(|w|!w.valid()){return Err(Failure::Closed);}
        if Instant::now()>=self.ticket.until{return Err(Failure::Expired);}
        self.ticket.started.store(true,Ordering::Release);
        let text=collect::run(&mut command,||self.ticket.alive())?;
        drop(command);self.command.clear();self.command.shrink_to_fit();self.target.clear();self.target.shrink_to_fit();
        crate::transport_memory::adopt_prepaid(text,self.memory.take().unwrap()).ok_or(Failure::Resource)
    }
    fn finish(&mut self,value:Result<SharedText,Failure>){
        let Some(delivery)=self.delivery.take() else{return;};
        let response=Response{value,_memory:ResponseMemory::Ticket(self.ticket.clone())};
        self.ticket.publish(Reply{delivery,response});
    }
    pub fn run(mut self:Box<Self>){let value=self.run_inner();self.finish(value);}
}
impl Drop for Job {fn drop(&mut self){if self.delivery.is_some(){self.finish(Err(if self.ticket.started.load(Ordering::Acquire){Failure::CaptureStarted}else{Failure::Closed}));}}}
fn failure(app:&mut AppState,error:Failure){app.status_message=Some((error.message().into(),Instant::now(),None));}
pub fn accept(app:&mut AppState,mut request:Box<Request>,origin:Option<Guard>)->bool{
    if request.failure!=Failure::Closed{failure(app,request.failure);return false;}
    if Instant::now()>=request.until{request.failure=Failure::Expired;failure(app,Failure::Expired);return false;}
    let target_size=app.session_name.len().checked_add(app.socket_name.as_ref().map_or(0,|name|name.len().saturating_add(2)));
    if target_size.is_none_or(|size|size>65536){request.failure=Failure::Resource;failure(app,Failure::Resource);return false;}
    let Some(source)=Source::capture(app) else{request.failure=Failure::Target;failure(app,Failure::Target);return false;};
    if app.run_shell_jobs.0.is_none(){let memory=request.memory.as_mut().unwrap().split(OWNER).unwrap();app.run_shell_jobs.0=Some(Arc::new(Life{alive:AtomicBool::new(true),slots:Mutex::new([Slot::Empty,Slot::Empty]),_memory:memory}));}
    let owner=app.run_shell_jobs.0.as_ref().unwrap().clone();
    let token=match SEQUENCE.fetch_update(Ordering::AcqRel,Ordering::Acquire,|n|n.checked_add(1)){Ok(n)=>n,Err(_)=>{request.failure=Failure::Resource;failure(app,Failure::Resource);return false;}};
    let index={let mut slots=owner.slots.lock().unwrap_or_else(std::sync::PoisonError::into_inner);
        let Some(i)=slots.iter().position(|s|matches!(s,Slot::Empty))else{drop(slots);request.failure=Failure::Resource;failure(app,Failure::Resource);return false;};slots[i]=Slot::Running(token);i};
    let detached=origin.map(Guard::detach);
    let witness=detached.as_ref().map(Detached::witness).or_else(crate::control_command::current_witness);
    let until=witness.as_ref().map(|w|w.deadline()).unwrap_or(request.until).min(request.until);
    let ticket=Arc::new(Ticket{source,started:AtomicBool::new(false),watch:request.watch.take(),witness,owner:Arc::downgrade(&owner),index,token,until,_origin:detached,_slot:request.slot.take().unwrap(),_memory:request.descriptor.take().unwrap()});
    let job=Box::new(Job{command:request.command.take().unwrap(),target:app.port_file_base(),ticket,delivery:request.delivery.take(),memory:request.memory.take(),main:app.control_tx.clone()});
    if let Err(mut job)=crate::format_task::run_shell(job){job.finish(Err(Failure::Resource));drop(job);return false;}true
}
pub fn local(app:&mut AppState,command:String)->bool {match popup(command){Ok(request)=>accept(app,request,None),Err(e)=>{failure(app,e);false}}}
pub fn drain(app:&mut AppState,maximum:usize)->(usize,bool){
    let Some(owner)=app.run_shell_jobs.0.as_ref().cloned()else{return (0,false);};let mut count=0;let mut changed=false;
    for _ in 0..maximum.min(2){
        let reply={let mut slots=owner.slots.lock().unwrap_or_else(std::sync::PoisonError::into_inner);
            let Some(i)=slots.iter().position(|s|matches!(s,Slot::Ready(_)))else{break;};
            let Slot::Ready(reply)=std::mem::replace(&mut slots[i],Slot::Empty)else{unreachable!()};reply};count+=1;
        let Reply{delivery,mut response}=reply;
        let mut original=true;
        if let ResponseMemory::Ticket(ticket)=&response._memory {
            let invalid=if !ticket.alive(){Some(if ticket.started.load(Ordering::Acquire){Failure::ClosedAfterStart}else{Failure::Closed})}
                else if !ticket.source.valid(app){Some(if ticket.started.load(Ordering::Acquire){Failure::TargetAfterStart}else{Failure::Target})}else{None};
            if let Some(reason)=invalid {original=false;if response.value.is_ok(){response.value=Err(reason);}}
        }
        match delivery {
            Delivery::Reply(send)=>{let _=send.try_send(response);},
            Delivery::Popup(done)=>{
                let success=original&&response.value.is_ok();
                if original {match response.value {
                    Ok(text) if !text.is_empty()=>{changed|=crate::native_popup::shared(app,"run-shell".into(),text,u16::MAX);},
                    Err(Failure::Target|Failure::Closed|Failure::TargetAfterStart|Failure::ClosedAfterStart)=>{},
                    Err(e)=>{failure(app,e);changed=true;},_=>{},
                }}
                if let Some(done)=done{done.finish(success);}
            },
        }
    }(count,changed)
}

#[cfg(test)]
pub(crate) fn test_deadline(request:&mut Request,until:Instant){request.until=until;}
