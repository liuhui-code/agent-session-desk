// ASD original MIT. Both streams bounded together; never kill/replay the command.
#[cfg(unix)] #[path="run_shell_pipe_unix.rs"] mod native;
#[cfg(windows)] #[path="run_shell_pipe_windows.rs"] mod native;
use std::{io::ErrorKind,process::Command,time::Duration};
pub const RAW:usize=256*1024;
#[derive(Clone,Copy,Debug,PartialEq,Eq)]
pub enum Failure { Resource,Closed,Target,Expired,Spawn,CaptureStarted,ReadStarted,WaitStarted,OutputLimit,ClosedAfterStart,TargetAfterStart }
impl Failure {
    pub fn message(self)->&'static str {match self {
        Self::Resource=>"ERROR: terminal run-shell resource limit",
        Self::Closed=>"ERROR: terminal run-shell source closed; not started",
        Self::Target=>"ERROR: terminal run-shell target changed; not started",
        Self::Expired=>"ERROR: terminal run-shell start deadline expired; not started",
        Self::Spawn=>"ERROR: terminal run-shell could not start",
        Self::CaptureStarted=>"ERROR: terminal run-shell capture unavailable; command may have started",
        Self::ReadStarted=>"ERROR: terminal run-shell output read failed after start",
        Self::WaitStarted=>"ERROR: terminal run-shell wait failed after start",
        Self::ClosedAfterStart=>"ERROR: terminal run-shell source closed after start; result discarded",
        Self::TargetAfterStart=>"ERROR: terminal run-shell target changed after start; result discarded",
        Self::OutputLimit=>"ERROR: terminal run-shell output limit after start",
    }}
}
// Must be called under the job's prepaid workspace, after original Main start
// validation. Nonzero child exit still returns its output as the pinned API did.
pub fn run(command:&mut Command,mut retain:impl FnMut()->bool)->Result<String,Failure> {
    let mut child=native::Process::spawn(command).map_err(|(started,_)|if started {Failure::CaptureStarted}else{Failure::Spawn})?;
    let mut stdout=Vec::with_capacity(RAW);let mut stderr=Vec::with_capacity(RAW);
    if stdout.capacity()!=RAW||stderr.capacity()!=RAW{return Err(Failure::CaptureStarted);}
    let mut eof=[false,false];let mut failure=None;let mut buffer=[0;4096];let mut delay=2;
    loop {
        let mut progress=false;
        let keep=retain();
        if !keep {stdout.clear();stderr.clear();}
        for stream in 0..2 {
            if eof[stream] {continue;}
            match child.read(stream==1,&mut buffer) {
                Ok(0)=>{eof[stream]=true;progress=true;},
                Ok(count)=>{
                    progress=true;
                    if keep&&failure.is_none() {
                        if stdout.len()+stderr.len()+count>RAW {failure=Some(Failure::OutputLimit);stdout.clear();stderr.clear();}
                        else {let out=if stream==1 {&mut stderr}else{&mut stdout};out.extend_from_slice(&buffer[..count]);}
                    }
                }
                Err(e) if matches!(e.kind(),ErrorKind::Interrupted|ErrorKind::WouldBlock)=>{},
                Err(_)=>{failure.get_or_insert(Failure::ReadStarted);child.close(stream==1);eof[stream]=true;},
            }
        }
        let finished=child.finished().map_err(|_|Failure::WaitStarted)?;
        if eof.iter().all(|v|*v)&&finished {break;}
        // Fixed worker only; neither a silent pipe nor an output flood spins Main.
        delay=if progress {2}else{(delay*2).min(50)};
        std::thread::sleep(Duration::from_millis(delay));
    }
    if let Some(error)=failure {return Err(error);}
    if !retain() {return Err(Failure::ClosedAfterStart);}
    let mut text=String::from_utf8_lossy(&stdout).into_owned();
    let error=String::from_utf8_lossy(&stderr);
    if !error.is_empty(){if !text.is_empty()&&!text.ends_with('\n'){text.push('\n');}text.push_str(&error);}
    if text.len()>3*RAW+1||text.capacity()>2*1024*1024 {return Err(Failure::OutputLimit);}Ok(text)
}

#[cfg(all(test,unix))]
#[path="run_shell_collect_tests.rs"] mod tests;
