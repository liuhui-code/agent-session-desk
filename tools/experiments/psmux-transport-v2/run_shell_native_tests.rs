// ASD original MIT. Native commands, public private-dir side effects only.
struct AsdRunShellDir(std::path::PathBuf);
impl AsdRunShellDir {
    fn new() -> Self {
        let at=std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH).unwrap().as_nanos();
        let path=std::env::temp_dir().join(format!("asd-run-shell-budget-{}-{}",std::process::id(),at));
        std::fs::create_dir(&path).unwrap();Self(path)
    }
    fn command(&self, n:usize, output:bool)->String {
        let path=self.0.join(format!("public-{}",n));
        format!("run-shell \"printf PUBLIC > '{}'; {}\"",path.display(),if output {"printf PUBLIC"}else {":"})
    }
}
impl Drop for AsdRunShellDir { fn drop(&mut self) {let _=std::fs::remove_dir_all(&self.0);} }
#[test]
fn asd_run_shell_native_pool_refusal_must_precede_child_side_effects() {
    use std::sync::atomic::Ordering;
    let mut f=AsdEncodingFixture::new();let root=AsdRunShellDir::new();let pool=crate::transport_memory::global();
    let used=pool.used.load(Ordering::Acquire);let pressure=pool.take(crate::transport_memory::LIMIT-used-16384).unwrap();
    crate::commands::execute_command_string(&mut f.app,&root.command(0,false)).unwrap();
    std::thread::sleep(std::time::Duration::from_millis(200));
    let started=root.0.join("public-0").exists();
    eprintln!("run_shell_pool_remaining=16384 child_side_effect_started={}",started);
    assert!(!started,"run-shell began a side effect without its output/worker budget");drop(pressure);
}
#[test]
fn asd_run_shell_native_completed_results_cannot_grow_without_main_consumption() {
    let mut f=AsdEncodingFixture::new();let root=AsdRunShellDir::new();
    for n in 0..10 {crate::commands::execute_command_string(&mut f.app,&root.command(n,true)).unwrap();}
    std::thread::sleep(std::time::Duration::from_millis(300));
    let count=std::fs::read_dir(&root.0).unwrap().count();
    eprintln!("run_shell_requests=10 main_result_consumptions=0 completed_side_effects={}",count);
    assert!(count>0,"fixture never started a command");assert!(count<=2,"completion released its slot before Main retired the result");
}
#[test]
fn asd_run_shell_native_late_result_cannot_install_a_popup_in_a_replaced_session() {
    let mut f=AsdEncodingFixture::new();
    crate::commands::execute_command_string(&mut f.app,"run-shell \"sleep 0.05; printf PUBLIC_OLD_SESSION\"").unwrap();
    f.app.session_id+=1;
    let until=std::time::Instant::now()+std::time::Duration::from_secs(1);
    let mut retired=0;
    while std::time::Instant::now()<until {
        let (count,_)=crate::native_popup::drain(&mut f.app);retired+=count;
        if count!=0 {break;}
        std::thread::sleep(std::time::Duration::from_millis(2));
    }
    assert!(retired>0,"fixture completion was not observed");
    assert!(matches!(f.app.mode,crate::types::Mode::Passthrough),"late run-shell output crossed native Session identity");
}

#[test]
fn asd_run_shell_native_unaddressable_popup_is_refused_before_mode_replacement() {
    let mut f=AsdEncodingFixture::new();
    crate::commands::execute_command_string(&mut f.app,"run-shell \"yes p | head -n 70000\"").unwrap();
    let until=std::time::Instant::now()+std::time::Duration::from_secs(2);
    let mut retired=0;
    while std::time::Instant::now()<until {
        let (count,_)=crate::native_popup::drain(&mut f.app);retired+=count;if count!=0{break;}
        std::thread::sleep(std::time::Duration::from_millis(2));
    }
    assert_eq!(retired,1,"fixture did not complete");
    assert!(matches!(f.app.mode,crate::types::Mode::Passthrough),"unaddressable result installed a permanently invalid native popup");
}

#[test]
fn asd_run_shell_native_closed_persistent_source_cannot_start_a_child() {
    use std::sync::{Arc,Mutex,mpsc};
    let mut f=AsdEncodingFixture::new();let root=AsdRunShellDir::new();
    let slot=Arc::new(Mutex::new(crate::view_slot::Slot::new()));
    let allowance=crate::reply_payload::Allowance::new().unwrap();assert!(allowance.bind_view(&slot));
    let (wake,_)=mpsc::channel();
    let origin=crate::input_origin::Origin::new(&slot,wake,allowance).unwrap();
    let (tx,rx)=mpsc::channel();
    let sender=crate::server::connection::TargetedSender::new(&tx,None).with_input_origin(Some(&origin));
    let command=format!("printf PUBLIC > '{}'",root.0.join("closed").display());
    let request=crate::run_shell_jobs::popup(command).unwrap();
    assert!(sender.send(crate::types::CtrlReq::RunShellSubmit(request)).is_ok());
    origin.close();
    let crate::types::CtrlReq::RunShellSubmit(request)=rx.recv().unwrap()else{panic!("unexpected request")};
    crate::run_shell_jobs::accept(&mut f.app,request,None);
    let until=std::time::Instant::now()+std::time::Duration::from_secs(1);
    while crate::run_shell_jobs::drain(&mut f.app,2).0==0 {
        assert!(std::time::Instant::now()<until,"closed source did not retire");
        std::thread::sleep(std::time::Duration::from_millis(2));
    }
    assert!(!root.0.join("closed").exists(),"closed persistent source started run-shell");
}

#[test]
fn asd_run_shell_native_closed_control_source_cannot_start_a_child() {
    use std::sync::mpsc;
    let mut f=AsdEncodingFixture::new();let root=AsdRunShellDir::new();
    let (client,_reader)=crate::control_queue::channel(None).unwrap();
    let scope=crate::control_command::Scope::enter(&client,64).unwrap();
    let (tx,rx)=mpsc::channel();
    let command=format!("printf PUBLIC > '{}'",root.0.join("closed-control").display());
    let request=crate::run_shell_jobs::popup(command).unwrap();
    assert!(crate::control_command::send(&tx,crate::types::CtrlReq::RunShellSubmit(request)).is_ok());
    let (request,guard)=crate::control_command::unpack(rx.recv().unwrap()).unwrap();
    let crate::types::CtrlReq::RunShellSubmit(request)=request else{panic!()};
    // Main accepted the original parse owner, but the actual worker has not
    // received its final start observation. A normal EOF is not an input error.
    let (main,observe)=mpsc::channel();f.app.control_tx=Some(main);
    assert!(crate::run_shell_jobs::accept(&mut f.app,request,guard));
    let crate::types::CtrlReq::RunShellStart(start)=observe.recv_timeout(std::time::Duration::from_secs(1)).unwrap()else{panic!()};
    client.finish();crate::run_shell_jobs::start(&f.app,start);
    let until=std::time::Instant::now()+std::time::Duration::from_secs(1);
    while crate::run_shell_jobs::drain(&mut f.app,2).0==0 {
        assert!(std::time::Instant::now()<until,"closed CONTROL source did not retire");
        std::thread::sleep(std::time::Duration::from_millis(2));
    }
    assert!(!root.0.join("closed-control").exists(),"closed CONTROL source started run-shell");
    drop(scope);
}

#[test]
fn asd_run_shell_native_reply_keeps_its_slot_until_socket_owner_retires() {
    let mut f=AsdEncodingFixture::new();
    let (request,result)=crate::run_shell_jobs::query("printf 'public 界🙂'; printf err >&2".into()).unwrap();
    assert!(crate::run_shell_jobs::accept(&mut f.app,request,None));
    let until=std::time::Instant::now()+std::time::Duration::from_secs(1);
    while crate::run_shell_jobs::drain(&mut f.app,2).0==0 {
        assert!(std::time::Instant::now()<until,"query did not finish");
        std::thread::sleep(std::time::Duration::from_millis(2));
    }
    let response=result.recv().unwrap();
    assert_eq!(response.value.as_ref().unwrap().as_str(),"public 界🙂\nerr");
    assert!(crate::run_shell_jobs::popup("printf must_not_start".into()).is_err(),"writer refunded the outstanding job");
    drop(response);
    assert!(crate::run_shell_jobs::popup("printf available".into()).is_ok());
}

#[test]
fn asd_run_shell_native_expired_request_never_starts_or_replays() {
    let mut f=AsdEncodingFixture::new();let root=AsdRunShellDir::new();
    let command=format!("printf PUBLIC > '{}'",root.0.join("expired").display());
    let (mut request,result)=crate::run_shell_jobs::query(command).unwrap();
    crate::run_shell_jobs::test_deadline(&mut request,std::time::Instant::now()-std::time::Duration::from_millis(1));
    assert!(!crate::run_shell_jobs::accept(&mut f.app,request,None));
    assert!(matches!(result.recv().unwrap().value,Err(crate::run_shell_collect::Failure::Expired)));
    assert!(!root.0.join("expired").exists());
}

#[test]
fn asd_run_shell_native_target_metadata_is_bounded_before_first_copy() {
    let mut f=AsdEncodingFixture::new();f.app.session_name="s".repeat(131073);
    let request=crate::run_shell_jobs::popup("printf must_not_start".into()).unwrap();
    let (accepted,largest)=crate::wire_json::allocation_probe::measure(||crate::run_shell_jobs::accept(&mut f.app,request,None));
    assert!(!accepted,"oversize target metadata was accepted");
    assert!(largest<16384,"target metadata cloned before admission: {}",largest);
}
