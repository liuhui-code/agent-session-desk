// ASD original MIT. Complete bounded legacy listing reply, never idle-gap EOF.
use std::io::{self, BufRead, BufReader, Read, Write};
use std::net::{Shutdown, TcpStream};
use std::path::Path;
use std::time::{Duration, Instant};
pub const BODY: usize = 2 * 1024 * 1024;
const AUTH: usize = 256;
pub fn error(kind: io::ErrorKind, stage: &'static str) -> io::Error { io::Error::new(kind, stage) }
pub fn remaining(deadline: Instant) -> io::Result<Duration> {
    deadline.checked_duration_since(Instant::now()).filter(|left| !left.is_zero())
        .ok_or_else(|| error(io::ErrorKind::TimedOut, "terminal listing deadline exceeded"))
}
fn safe(error: io::Error, stage: &'static str) -> io::Error {
    let kind = if matches!(error.kind(), io::ErrorKind::WouldBlock | io::ErrorKind::TimedOut) {
        io::ErrorKind::TimedOut
    } else { error.kind() };
    self::error(kind, stage)
}
pub fn key(path: &Path, deadline: Instant) -> io::Result<String> {
    remaining(deadline)?;
    let mut file = std::fs::File::open(path).map_err(|e| safe(e,"terminal listing authentication unavailable"))?;
    if !file.metadata().map_err(|e| safe(e,"terminal listing key metadata failed"))?.is_file() {
        return Err(error(io::ErrorKind::InvalidData,"terminal listing key is not a file"));
    }
    let mut bytes = [0u8; AUTH + 1]; let mut used = 0;
    while used < bytes.len() {
        remaining(deadline)?;
        match file.read(&mut bytes[used..]) {
            Ok(0) => break,
            Ok(n) => used += n,
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            Err(e) => return Err(safe(e,"terminal listing key read failed")),
        }
    }
    remaining(deadline)?;
    if used > AUTH { return Err(error(io::ErrorKind::InvalidData,"terminal listing key exceeds limit")); }
    let key = std::str::from_utf8(&bytes[..used]).map_err(|_| error(io::ErrorKind::InvalidData,"terminal listing key is invalid"))?.trim();
    if key.is_empty() || key.contains(['\n','\r','\0']) { return Err(error(io::ErrorKind::InvalidData,"terminal listing key is invalid")); }
    Ok(key.to_string())
}
fn send(stream: &mut TcpStream, mut value: &[u8], deadline: Instant) -> io::Result<()> {
    while !value.is_empty() {
        stream.set_write_timeout(Some(remaining(deadline)?)).map_err(|e| safe(e,"terminal listing timeout setup failed"))?;
        match stream.write(value) {
            Ok(0) => return Err(error(io::ErrorKind::WriteZero,"terminal listing write stopped")),
            Ok(n) => value = &value[n..],
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            Err(e) => return Err(safe(e,"terminal listing write failed")),
        }
    }
    remaining(deadline)?; Ok(())
}
fn read(reader: &mut BufReader<TcpStream>, deadline: Instant, limit: usize, auth: bool) -> io::Result<Vec<u8>> {
    let mut value = Vec::new();
    loop {
        remaining(deadline)?;
        let bytes = match reader.fill_buf() {
            Ok(bytes) => bytes,
            Err(e) if matches!(e.kind(),io::ErrorKind::Interrupted | io::ErrorKind::WouldBlock | io::ErrorKind::TimedOut) => continue,
            Err(e) => return Err(safe(e,"terminal listing reply read failed")),
        };
        remaining(deadline)?;
        if bytes.is_empty() { break; }
        let count = if auth { bytes.iter().position(|b| *b == b'\n').map_or(bytes.len(),|n| n+1) } else { bytes.len() };
        let size = value.len().checked_add(count).ok_or_else(|| error(io::ErrorKind::InvalidData,"terminal listing reply exceeds limit"))?;
        if size > limit { return Err(error(io::ErrorKind::InvalidData,"terminal listing reply exceeds limit")); }
        if size > value.capacity() {
            let capacity = size.next_power_of_two().min(limit);
            value.try_reserve_exact(capacity - value.len()).map_err(|_| error(io::ErrorKind::Other,"terminal listing allocation refused"))?;
        }
        value.extend_from_slice(&bytes[..count]); reader.consume(count);
        if auth && value.last() == Some(&b'\n') { return Ok(value); }
    }
    if value.last() != Some(&b'\n') { return Err(error(io::ErrorKind::UnexpectedEof,"terminal listing reply incomplete")); }
    Ok(value)
}
pub fn query(mut stream: TcpStream, key: &str, query: &str, deadline: Instant) -> io::Result<String> {
    if key.len() > AUTH || key.is_empty() || key.contains(['\n','\r','\0']) {
        return Err(error(io::ErrorKind::InvalidInput,"terminal listing key is invalid"));
    }
    if query.len() > 256 * 1024 || !query.ends_with('\n') || query[..query.len()-1].contains(['\n','\0']) {
        return Err(error(io::ErrorKind::InvalidInput,"terminal listing command is not one record"));
    }
    // Install before the request: after both FINs some hosts reject timeout
    // updates even when reply bytes remain buffered. A fixed read quantum plus
    // an absolute deadline bounds idle/progress without mutating a closed socket.
    stream.set_read_timeout(Some(remaining(deadline)?.min(Duration::from_millis(50))))
        .map_err(|e| safe(e,"terminal listing timeout setup failed"))?;
    send(&mut stream,b"AUTH ",deadline)?; send(&mut stream,key.as_bytes(),deadline)?;
    send(&mut stream,b"\n",deadline)?; send(&mut stream,query.as_bytes(),deadline)?;
    stream.shutdown(Shutdown::Write).map_err(|e| safe(e,"terminal listing request end failed"))?;
    let mut reader = BufReader::with_capacity(8192,stream);
    let ack = read(&mut reader,deadline,AUTH,true)?;
    if ack != b"OK\n" && ack != b"OK\r\n" {
        return Err(error(io::ErrorKind::PermissionDenied,"terminal listing authentication failed"));
    }
    let value = read(&mut reader,deadline,BODY,false)?;
    String::from_utf8(value).map_err(|_| error(io::ErrorKind::InvalidData,"terminal listing reply is not UTF-8"))
}
#[cfg(test)]
#[path = "listing_io_tests.rs"]
mod tests;
