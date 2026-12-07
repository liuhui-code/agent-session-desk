// ASD original MIT. Own PGID, kept anchored until kill-before-reap (no PID ABA).
use std::io::{self, Read};
use std::os::fd::AsRawFd;
use std::os::unix::process::CommandExt;
use std::process::{Child, ChildStdout, Command, ExitStatus, Stdio};
pub struct Process { child: Child, output: ChildStdout, reaped: bool }
impl Process {
    pub fn spawn(text: &str) -> io::Result<Self> {
        let mut policy: libc::sigaction = unsafe { std::mem::zeroed() };
        if unsafe { libc::sigaction(libc::SIGCHLD, std::ptr::null(), &mut policy) } != 0
            || policy.sa_sigaction == libc::SIG_IGN || policy.sa_flags & libc::SA_NOCLDWAIT != 0 {
            return Err(io::ErrorKind::Unsupported.into());
        }
        let mut child = Command::new("sh").args(["-c", text]).process_group(0)
            .stdin(Stdio::null()).stdout(Stdio::piped()).stderr(Stdio::null()).spawn()?;
        let output = match child.stdout.take() { Some(output) => output, None => {
            let _ = child.kill(); let _ = child.wait(); return Err(io::ErrorKind::BrokenPipe.into());
        }};
        let process = Self { child, output, reaped: false };
        let fd = process.output.as_raw_fd();
        // Sole reader; retain all preexisting flags and never block on stdout.
        let flags = unsafe { libc::fcntl(fd, libc::F_GETFL) };
        if flags < 0 || unsafe { libc::fcntl(fd, libc::F_SETFL, flags | libc::O_NONBLOCK) } < 0 {
            return Err(io::Error::last_os_error());
        }
        Ok(process)
    }
    pub fn read(&mut self, buffer: &mut [u8]) -> io::Result<usize> { self.output.read(buffer) }
    pub fn finished(&mut self) -> io::Result<bool> {
        let mut info: libc::siginfo_t = unsafe { std::mem::zeroed() };
        // WNOWAIT is essential: try_wait would reap the PGID anchor too early.
        let status = unsafe { libc::waitid(libc::P_PID, self.child.id(), &mut info,
            libc::WEXITED | libc::WNOHANG | libc::WNOWAIT) };
        if status != 0 {
            let error = io::Error::last_os_error();
            if error.raw_os_error() == Some(libc::ECHILD) { self.reaped = true; }
            if error.kind() == io::ErrorKind::Interrupted { return Ok(false); }
            return Err(error);
        }
        Ok(unsafe { info.si_pid() } != 0)
    }
    pub fn reap(&mut self) -> io::Result<ExitStatus> {
        if !self.reaped {
            self.finished()?; // ECHILD disarms cleanup: never signal an unowned/reused PID.
            unsafe { libc::kill(-(self.child.id() as libc::pid_t), libc::SIGKILL); }
            let result = self.child.wait();
            if result.is_ok() { self.reaped = true; }
            result
        } else { self.child.wait() }
    }
}
impl Drop for Process { fn drop(&mut self) { if !self.reaped { let _ = self.reap(); } } }
