// ASD original MIT. Private child pipes only; no console signal or PID kill.
use std::io::{self, Read};
use std::os::fd::AsRawFd;
use std::process::{Child,ChildStdout,ChildStderr,Command,Stdio};
pub struct Process { child:Child, stdout:Option<ChildStdout>, stderr:Option<ChildStderr> }
fn nonblocking(fd:std::os::fd::RawFd)->io::Result<()> {
    let flags=unsafe{libc::fcntl(fd,libc::F_GETFL)};
    if flags<0 || unsafe{libc::fcntl(fd,libc::F_SETFL,flags|libc::O_NONBLOCK)}<0 {return Err(io::Error::last_os_error());}Ok(())
}
impl Process {
    pub fn spawn(command:&mut Command)->Result<Self,(bool,io::ErrorKind)> {
        let mut child=command.stdin(Stdio::null()).stdout(Stdio::piped()).stderr(Stdio::piped()).spawn().map_err(|e|(false,e.kind()))?;
        let stdout=child.stdout.take();let stderr=child.stderr.take();let process=Self{child,stdout,stderr};
        let setup=(||{nonblocking(process.stdout.as_ref().ok_or(io::ErrorKind::BrokenPipe)?.as_raw_fd())?;
            nonblocking(process.stderr.as_ref().ok_or(io::ErrorKind::BrokenPipe)?.as_raw_fd())})();
        setup.map_err(|e:io::Error|(true,e.kind()))?;Ok(process)
    }
    pub fn read(&mut self,stderr:bool,buffer:&mut[u8])->io::Result<usize> {
        if stderr {self.stderr.as_mut().map_or(Ok(0),|r|r.read(buffer))}
        else {self.stdout.as_mut().map_or(Ok(0),|r|r.read(buffer))}
    }
    pub fn close(&mut self,stderr:bool) {if stderr {self.stderr.take();}else{self.stdout.take();}}
    pub fn finished(&mut self)->io::Result<bool> {Ok(self.child.try_wait()?.is_some())}
}
