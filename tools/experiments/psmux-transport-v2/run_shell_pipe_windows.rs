// ASD original MIT. Poll only freshly owned stdout/stderr; no console control.
use std::io::{self,Read};
use std::os::windows::io::AsRawHandle;
use std::process::{Child,ChildStdout,ChildStderr,Command,Stdio};
use windows_sys::Win32::{Foundation::*,System::Pipes::PeekNamedPipe};
pub struct Process { child:Child, stdout:Option<ChildStdout>, stderr:Option<ChildStderr> }
fn read<T:Read+AsRawHandle>(stream:&mut T,buffer:&mut[u8])->io::Result<usize> {
    let mut available=0;
    let ok=unsafe{PeekNamedPipe(stream.as_raw_handle(),std::ptr::null_mut(),0,std::ptr::null_mut(),&mut available,std::ptr::null_mut())};
    if ok==0 {let code=unsafe{GetLastError()};if code==ERROR_BROKEN_PIPE||code==ERROR_PIPE_NOT_CONNECTED{return Ok(0);}
        return Err(io::Error::from_raw_os_error(code as i32));}
    if available==0 {return Err(io::ErrorKind::WouldBlock.into());}
    let count=buffer.len().min(available as usize);stream.read(&mut buffer[..count])
}
impl Process {
    pub fn spawn(command:&mut Command)->Result<Self,(bool,io::ErrorKind)> {
        let mut child=command.stdin(Stdio::null()).stdout(Stdio::piped()).stderr(Stdio::piped()).spawn().map_err(|e|(false,e.kind()))?;
        let stdout=child.stdout.take();let stderr=child.stderr.take();
        if stdout.is_none()||stderr.is_none(){return Err((true,io::ErrorKind::BrokenPipe));}
        Ok(Self{child,stdout,stderr})
    }
    pub fn read(&mut self,stderr:bool,buffer:&mut[u8])->io::Result<usize> {
        if stderr {self.stderr.as_mut().map_or(Ok(0),|r|read(r,buffer))}
        else {self.stdout.as_mut().map_or(Ok(0),|r|read(r,buffer))}
    }
    pub fn close(&mut self,stderr:bool) {if stderr {self.stderr.take();}else{self.stdout.take();}}
    pub fn finished(&mut self)->io::Result<bool> {Ok(self.child.try_wait()?.is_some())}
}
