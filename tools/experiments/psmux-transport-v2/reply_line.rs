// ASD original implementation, MIT. No full-length formatted send copy.
use std::io::{self, IoSlice, Write};

pub fn line(writer: &mut impl Write, text: &str) -> io::Result<()> {
    let mut body = text.as_bytes();
    let mut tail = b"\n".as_slice();
    while !body.is_empty() || !tail.is_empty() {
        let count = match writer.write_vectored(&[IoSlice::new(body), IoSlice::new(tail)]) {
            Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
            value => value?,
        };
        if count == 0 {
            return Err(io::ErrorKind::WriteZero.into());
        }
        if count > body.len() + tail.len() {
            return Err(io::ErrorKind::InvalidData.into());
        }
        let used = count.min(body.len());
        body = &body[used..];
        tail = &tail[count - used..];
    }
    writer.flush()
}

#[cfg(test)]
#[path = "reply_line_tests.rs"]
mod tests;
