// ASD original MIT. Channel allocation and deferred text outlive either endpoint.
use crate::{run_shell_jobs::Response,transport_memory::Lease};
use std::{cell::Cell,sync::{Arc,mpsc}};
pub const CHANNEL:usize=4096;
pub struct ReplySender {send:mpsc::SyncSender<Response>,_memory:Arc<Lease>}
pub struct ReplyReceiver {receive:mpsc::Receiver<Response>,_memory:Arc<Lease>}
pub fn reply(memory:Lease)->(ReplySender,ReplyReceiver){
    let memory=Arc::new(memory);let (send,receive)=mpsc::sync_channel(1);
    (ReplySender{send,_memory:memory.clone()},ReplyReceiver{receive,_memory:memory})
}
impl ReplySender {pub fn try_send(&self,value:Response)->Result<(),mpsc::TrySendError<Response>>{self.send.try_send(value)}}
impl ReplyReceiver {pub fn recv(&self)->Result<Response,mpsc::RecvError>{self.receive.recv()}}
pub struct Signal {send:mpsc::SyncSender<bool>,sent:bool,_memory:Arc<Lease>}
pub struct Completion {receive:mpsc::Receiver<bool>,finished:Cell<Option<bool>>,memory:Arc<Lease>}
pub fn completion(memory:Lease)->(Signal,Completion){
    let memory=Arc::new(memory);let (send,receive)=mpsc::sync_channel(1);
    (Signal{send,sent:false,_memory:memory.clone()},Completion{receive,finished:Cell::new(None),memory})
}
impl Signal {pub fn finish(mut self,success:bool){let _=self.send.try_send(success);self.sent=true;}}
impl Drop for Signal {fn drop(&mut self){if !self.sent{let _=self.send.try_send(false);}}}
impl Completion {
    pub fn ready(&self)->Option<bool>{
        if let Some(value)=self.finished.get(){return Some(value);}
        let value=match self.receive.try_recv(){Ok(value)=>Some(value),Err(mpsc::TryRecvError::Disconnected)=>Some(false),Err(mpsc::TryRecvError::Empty)=>None};
        self.finished.set(value);value
    }
    pub fn memory(&self)->Arc<Lease>{self.memory.clone()}
}
