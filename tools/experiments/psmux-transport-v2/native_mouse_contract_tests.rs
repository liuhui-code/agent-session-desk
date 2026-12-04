use crate::delivery_ledger::{Outcome, Stage};
use crate::native_mouse::{dispatch, Attempt, Job};
use crate::pane::{spawn_pane_write_queue_with_mouse, PasteInjectResult};
use std::io::{self, Write};
use std::sync::{mpsc, Arc, Mutex};
use std::time::Duration;
struct Sink { data: Arc<Mutex<Vec<u8>>>, enter: Option<mpsc::Sender<()>>, release: Option<mpsc::Receiver<()>>, end: mpsc::Sender<()> }
impl Write for Sink {
    fn write(&mut self, b: &[u8]) -> io::Result<usize> {
        if let Some(tx)=self.enter.take() {tx.send(()).unwrap();}
        if let Some(rx)=self.release.take() {rx.recv_timeout(Duration::from_secs(3)).unwrap();}
        self.data.lock().unwrap().extend_from_slice(b);Ok(b.len())
    }
    fn flush(&mut self)->io::Result<()> {Ok(())}
}
impl Drop for Sink {fn drop(&mut self) {let _=self.end.send(());}}
fn paste(_:u32,_:&str,_:&std::sync::atomic::AtomicBool)->PasteInjectResult {panic!("paste")}
fn job()->Job {Job::record(41,3,7,0x780000,4).unwrap()}
#[test]
fn mouse_waits_on_original_fifo_and_its_fence_proves_callback_completion() {
    let data=Arc::new(Mutex::new(Vec::new()));
    let (tx,entered)=mpsc::channel();let (release,rx)=mpsc::channel();let (end,ended)=mpsc::channel();
    let trace=data.clone();let (called,saw_call)=mpsc::channel();
    let mut writer=spawn_pane_write_queue_with_mouse(Box::new(Sink{data:data.clone(),enter:Some(tx),release:Some(rx),end}),Arc::new(paste),|_|panic!("key"),|_|panic!("interrupt"),|_|panic!("query"),move |j| {
        assert_eq!(j.pid,41);called.send(()).unwrap();trace.lock().unwrap().push(b'M');Attempt{called:true,success:true,records:1}
    });
    let a=writer.begin_text_delivery(128).unwrap();writer.write_all(b"B").unwrap();let a=writer.finish_text_delivery(a).unwrap();
    entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let b=writer.begin_mouse_delivery().unwrap();
    writer.write_all(b"P").unwrap(); // original pipe + record route, one operation
    assert!(dispatch(&mut *writer,job(),||panic!("Main bypassed FIFO")));
    let b=writer.finish_text_delivery(b).unwrap();
    assert!(saw_call.try_recv().is_err());assert!(b.try_result().is_none());
    let c=writer.begin_text_delivery(128).unwrap();writer.write_all(b"A").unwrap();let c=writer.finish_text_delivery(c).unwrap();
    release.send(()).unwrap();
    for (t,n) in [(a,1),(b,2),(c,1)] {assert_eq!(t.wait_timeout(Duration::from_secs(2)),Some(Outcome::Written{queued_items:n}));}
    assert_eq!(*data.lock().unwrap(),b"BPMA");drop(writer);ended.recv_timeout(Duration::from_secs(2)).unwrap();
}
#[test]
fn partial_failed_empty_mouse_records_are_uncertain_never_retried_or_fallen_back() {
    for attempt in [Attempt::not_called(),Attempt{called:true,success:false,records:0},Attempt{called:true,success:true,records:0},Attempt{called:true,success:true,records:1},Attempt{called:true,success:true,records:11}] {
        let data=Arc::new(Mutex::new(Vec::new()));let (end,ended)=mpsc::channel();let calls=Arc::new(std::sync::atomic::AtomicUsize::new(0));let seen=calls.clone();
        let mut writer=spawn_pane_write_queue_with_mouse(Box::new(Sink{data:data.clone(),enter:None,release:None,end}),Arc::new(paste),|_|panic!("key"),|_|panic!("interrupt"),|_|panic!("query"),move |_|{seen.fetch_add(1,std::sync::atomic::Ordering::Relaxed);attempt});
        let start=writer.begin_mouse_delivery().unwrap();
        assert!(dispatch(&mut *writer,Job::sequence(41,b"\x1b[<64;5;9M").unwrap(),||panic!("fallback duplicates native input")));
        let ticket=writer.finish_text_delivery(start).unwrap();
        assert!(matches!(ticket.wait_timeout(Duration::from_secs(2)),Some(Outcome::Failed{stage:Stage::ConsoleWrite,..})));
        let after=writer.begin_text_delivery(128).unwrap();writer.write_all(b"A").unwrap();let after=writer.finish_text_delivery(after).unwrap();
        assert_eq!(after.wait_timeout(Duration::from_secs(2)),Some(Outcome::Written{queued_items:1}));
        assert_eq!(*data.lock().unwrap(),b"A");assert_eq!(calls.load(std::sync::atomic::Ordering::Relaxed),1);
        drop(writer);ended.recv_timeout(Duration::from_secs(2)).unwrap();
    }
}
#[test]
fn both_mouse_routes_are_prepaid_before_any_native_effect_and_fail_atomically() {
    use crate::native_payload::{State,Hold,MAX_ITEMS};
    let pool=crate::transport_memory::global();let baseline=pool.used.load(std::sync::atomic::Ordering::Acquire);
    let state=Arc::new(State::new());
    let holds:Vec<_>=(0..MAX_ITEMS-1).map(|_|Hold::new(&state,0,0).unwrap()).collect();
    let occupied=pool.used.load(std::sync::atomic::Ordering::Acquire);
    assert!(crate::native_mouse_budget::Reservation::new(&state,256).is_none());
    assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire),occupied);
    drop(holds);assert_eq!(pool.used.load(std::sync::atomic::Ordering::Acquire),baseline);
}
#[test]
fn legacy_outside_scope_keeps_one_direct_call_but_unpaid_scope_does_not_fall_back() {
    let data=Arc::new(Mutex::new(Vec::new()));let(end,ended)=mpsc::channel();
    let mut writer=spawn_pane_write_queue_with_mouse(Box::new(Sink{data,enter:None,release:None,end}),Arc::new(paste),|_|panic!("key"),|_|panic!("interrupt"),|_|panic!("query"),|_|panic!("unexpected native call"));
    let calls=std::cell::Cell::new(0);
    assert!(dispatch(&mut *writer,job(),||{calls.set(calls.get()+1);true}));assert_eq!(calls.get(),1);
    let start=writer.begin_text_delivery(128).unwrap();
    assert!(!dispatch(&mut *writer,job(),||panic!("unpaid fallback")));
    let ticket=writer.finish_text_delivery(start).unwrap();
    assert!(matches!(ticket.wait_timeout(Duration::from_secs(2)),Some(Outcome::Failed{stage:Stage::QueueAdmission,..})));
    drop(writer);ended.recv_timeout(Duration::from_secs(2)).unwrap();
}
#[test]
fn started_native_call_keeps_owner_after_close_and_does_not_hold_another_pane() {
    use std::sync::atomic::Ordering;
    let pool=crate::transport_memory::global();let baseline=pool.used.load(Ordering::Acquire);
    let data=Arc::new(Mutex::new(Vec::new()));let(end,ended)=mpsc::channel();
    let (entered_tx,entered)=mpsc::channel();let(release,rx)=mpsc::channel();let rx=Mutex::new(rx);
    let trace=data.clone();
    let mut writer=spawn_pane_write_queue_with_mouse(Box::new(Sink{data:data.clone(),enter:None,release:None,end}),Arc::new(paste),|_|panic!("key"),|_|panic!("interrupt"),|_|panic!("query"),move |_| {
        entered_tx.send(()).unwrap();rx.lock().unwrap().recv_timeout(Duration::from_secs(3)).unwrap();
        trace.lock().unwrap().push(b'M');Attempt{called:true,success:true,records:1}
    });
    let start=writer.begin_mouse_delivery().unwrap();assert!(dispatch(&mut *writer,job(),||panic!("direct")));
    let ticket=writer.finish_text_delivery(start).unwrap();entered.recv_timeout(Duration::from_secs(2)).unwrap();
    assert_eq!(ticket.try_result(),None);assert!(pool.used.load(Ordering::Acquire)>=baseline+crate::native_mouse_budget::WORKSPACE);
    drop(writer);assert_eq!(ticket.try_result(),Some(Outcome::ClosedUncertain));drop(ticket);
    assert!(pool.used.load(Ordering::Acquire)>=baseline+crate::native_mouse_budget::WORKSPACE);
    let(other_end,other_ended)=mpsc::channel();
    let mut other=spawn_pane_write_queue_with_mouse(Box::new(Sink{data:data.clone(),enter:None,release:None,end:other_end}),Arc::new(paste),|_|panic!("key"),|_|panic!("interrupt"),|_|panic!("query"),|_|panic!("other mouse"));
    let start=other.begin_text_delivery(128).unwrap();other.write_all(b"A").unwrap();let done=other.finish_text_delivery(start).unwrap();
    assert_eq!(done.wait_timeout(Duration::from_secs(2)),Some(Outcome::Written{queued_items:1}));
    assert_eq!(*data.lock().unwrap(),b"A");drop(other);other_ended.recv_timeout(Duration::from_secs(2)).unwrap();drop(done);
    release.send(()).unwrap();ended.recv_timeout(Duration::from_secs(2)).unwrap();assert_eq!(*data.lock().unwrap(),b"AM");
    let until=std::time::Instant::now()+Duration::from_secs(2);
    while pool.used.load(Ordering::Acquire)!=baseline && std::time::Instant::now()<until {std::thread::yield_now();}
    assert_eq!(pool.used.load(Ordering::Acquire),baseline);
}
#[test]
fn earlier_pipe_failure_prevents_the_mouse_api_and_remains_the_first_cause() {
    struct Broken { entered:mpsc::Sender<()>, release:mpsc::Receiver<()>, ended:mpsc::Sender<()> }
    impl Write for Broken {
        fn write(&mut self,_:&[u8])->io::Result<usize>{self.entered.send(()).unwrap();self.release.recv_timeout(Duration::from_secs(3)).unwrap();Err(io::ErrorKind::BrokenPipe.into())}
        fn flush(&mut self)->io::Result<()>{Ok(())}
    }
    impl Drop for Broken {fn drop(&mut self){let _=self.ended.send(());}}
    let(tx,entered)=mpsc::channel();let(release,rx)=mpsc::channel();let(end,ended)=mpsc::channel();
    let mut writer=spawn_pane_write_queue_with_mouse(Box::new(Broken{entered:tx,release:rx,ended:end}),Arc::new(paste),|_|panic!("key"),|_|panic!("interrupt"),|_|panic!("query"),|_|panic!("mouse after native pipe failure"));
    let first=writer.begin_text_delivery(128).unwrap();writer.write_all(b"B").unwrap();let first=writer.finish_text_delivery(first).unwrap();entered.recv_timeout(Duration::from_secs(2)).unwrap();
    let next=writer.begin_mouse_delivery().unwrap();assert!(dispatch(&mut *writer,job(),||panic!("direct")));let next=writer.finish_text_delivery(next).unwrap();
    release.send(()).unwrap();
    for ticket in [first,next] {assert_eq!(ticket.wait_timeout(Duration::from_secs(2)),Some(Outcome::Failed{stage:Stage::PipeWrite,kind:io::ErrorKind::BrokenPipe}));}
    drop(writer);ended.recv_timeout(Duration::from_secs(2)).unwrap();
}
