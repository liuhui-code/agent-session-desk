// ASD original MIT. A suspended owned helper enters its Job BEFORE executing.
// No console control event or PID-based kill of another shell/pane is used.
use std::io::{self, Read};
use std::os::windows::{io::AsRawHandle, process::CommandExt};
use std::process::{Child, ChildStdout, Command, ExitStatus, Stdio};
use windows_sys::Win32::{Foundation::*, System::{JobObjects::*, Threading::*,
    Diagnostics::ToolHelp::*, Pipes::PeekNamedPipe}};
struct Handle(HANDLE);
impl Drop for Handle { fn drop(&mut self) { unsafe { CloseHandle(self.0); } } }
pub struct Process { child: Child, output: ChildStdout, job: Option<Handle> }
fn resume(child: &Child) -> io::Result<()> {
    let raw = unsafe { CreateToolhelp32Snapshot(TH32CS_SNAPTHREAD, 0) };
    if raw == INVALID_HANDLE_VALUE { return Err(io::Error::last_os_error()); }
    let snapshot = Handle(raw);
    let mut entry: THREADENTRY32 = unsafe { std::mem::zeroed() };
    entry.dwSize = std::mem::size_of::<THREADENTRY32>() as u32;
    let mut present = unsafe { Thread32First(snapshot.0, &mut entry) };
    for _ in 0..65536 {
        if present == 0 { break; }
        if entry.th32OwnerProcessID == child.id() {
            let raw = unsafe { OpenThread(THREAD_SUSPEND_RESUME | THREAD_QUERY_LIMITED_INFORMATION, 0, entry.th32ThreadID) };
            if raw.is_null() { return Err(io::Error::last_os_error()); }
            let thread = Handle(raw);
            if unsafe { GetProcessIdOfThread(thread.0) } != child.id() { return Err(io::ErrorKind::PermissionDenied.into()); }
            // The entire process was created suspended: only its primary
            // thread exists and exactly one resume is permitted.
            if unsafe { ResumeThread(thread.0) } != 1 { return Err(io::ErrorKind::Other.into()); }
            return Ok(());
        }
        present = unsafe { Thread32Next(snapshot.0, &mut entry) };
    }
    Err(io::ErrorKind::NotFound.into())
}
impl Process {
    pub fn spawn(text: &str) -> io::Result<Self> {
        let raw = unsafe { CreateJobObjectW(std::ptr::null(), std::ptr::null()) };
        if raw.is_null() { return Err(io::Error::last_os_error()); }
        let job = Handle(raw);
        let mut limits: JOBOBJECT_EXTENDED_LIMIT_INFORMATION = unsafe { std::mem::zeroed() };
        limits.BasicLimitInformation.LimitFlags = JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE;
        if unsafe { SetInformationJobObject(job.0, JobObjectExtendedLimitInformation,
            &limits as *const _ as _, std::mem::size_of_val(&limits) as u32) } == 0 {
            return Err(io::Error::last_os_error());
        }
        let mut child = Command::new("cmd").args(["/C", text])
            .creation_flags(CREATE_SUSPENDED | CREATE_NO_WINDOW)
            .stdin(Stdio::null()).stdout(Stdio::piped()).stderr(Stdio::null()).spawn()?;
        if unsafe { AssignProcessToJobObject(job.0, child.as_raw_handle()) } == 0 {
            let error = io::Error::last_os_error(); let _ = child.kill(); let _ = child.wait(); return Err(error);
        }
        let output = match child.stdout.take() { Some(output) => output, None => {
            drop(job); let _ = child.wait(); return Err(io::ErrorKind::BrokenPipe.into());
        }};
        let process = Self { child, output, job: Some(job) };
        resume(&process.child)?;
        Ok(process)
    }
    pub fn read(&mut self, buffer: &mut [u8]) -> io::Result<usize> {
        let mut available = 0;
        let ok = unsafe { PeekNamedPipe(self.output.as_raw_handle(), std::ptr::null_mut(), 0,
            std::ptr::null_mut(), &mut available, std::ptr::null_mut()) };
        if ok == 0 {
            let code = unsafe { GetLastError() };
            if code == ERROR_BROKEN_PIPE || code == ERROR_PIPE_NOT_CONNECTED { return Ok(0); }
            return Err(io::Error::from_raw_os_error(code as i32));
        }
        if available == 0 { return Err(io::ErrorKind::WouldBlock.into()); }
        let length = buffer.len().min(available as usize);
        self.output.read(&mut buffer[..length])
    }
    pub fn finished(&mut self) -> io::Result<bool> { Ok(self.child.try_wait()?.is_some()) }
    pub fn reap(&mut self) -> io::Result<ExitStatus> {
        drop(self.job.take()); // Stops only this helper's Job and descendants.
        self.child.wait()
    }
}
impl Drop for Process { fn drop(&mut self) { let _ = self.reap(); } }
