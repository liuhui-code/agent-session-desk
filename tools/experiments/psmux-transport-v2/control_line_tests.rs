use super::*;
use std::io::{Cursor, Read};

struct Interrupted {
    chunks: std::collections::VecDeque<Result<Vec<u8>, io::ErrorKind>>,
    current: Vec<u8>,
    pos: usize,
}
impl Interrupted {
    fn new(chunks: Vec<Result<Vec<u8>, io::ErrorKind>>) -> Self {
        Self {
            chunks: chunks.into(),
            current: Vec::new(),
            pos: 0,
        }
    }
}
impl Read for Interrupted {
    fn read(&mut self, out: &mut [u8]) -> io::Result<usize> {
        let bytes = self.fill_buf()?;
        let n = bytes.len().min(out.len());
        out[..n].copy_from_slice(&bytes[..n]);
        self.consume(n);
        Ok(n)
    }
}
impl BufRead for Interrupted {
    fn fill_buf(&mut self) -> io::Result<&[u8]> {
        if self.pos == self.current.len() {
            self.current = match self.chunks.pop_front() {
                Some(Ok(v)) => v,
                Some(Err(e)) => return Err(e.into()),
                None => Vec::new(),
            };
            self.pos = 0;
        }
        Ok(&self.current[self.pos..])
    }
    fn consume(&mut self, n: usize) {
        self.pos += n;
    }
}
#[test]
fn bounded_complete_record_is_never_a_valid_prefix() {
    let mut source = Cursor::new(vec![b'x'; LIMIT + 200]);
    let error = Reader::new().unwrap().read(&mut source).unwrap_err();
    assert_eq!(error.kind(), io::ErrorKind::InvalidData);
    assert!(source.position() <= LIMIT as u64 + 1);
}
#[test]
fn partial_eof_is_not_a_complete_side_effecting_command() {
    let mut source = Cursor::new(b"kill-session");
    assert_eq!(
        Reader::new().unwrap().read(&mut source).unwrap_err().kind(),
        io::ErrorKind::UnexpectedEof
    );
}
#[test]
fn retry_keeps_partial_utf8_and_original_command() {
    let text = "display-message 界🙂\n";
    let at = text.find('界').unwrap() + 1;
    let mut source = Interrupted::new(vec![
        Ok(text.as_bytes()[..at].to_vec()),
        Err(io::ErrorKind::TimedOut),
        Ok(text.as_bytes()[at..].to_vec()),
    ]);
    let mut reader = Reader::new().unwrap();
    assert_eq!(
        reader.read(&mut source).unwrap_err().kind(),
        io::ErrorKind::TimedOut
    );
    assert_eq!(reader.read(&mut source).unwrap().unwrap(), text);
    assert!(reader.read(&mut source).unwrap().is_none());
}
#[test]
fn one_record_does_not_consume_the_next_or_replay_old_text() {
    let mut source = Cursor::new(b"display-message one\n\nlast\n");
    let mut reader = Reader::new().unwrap();
    assert_eq!(
        reader.read(&mut source).unwrap(),
        Some("display-message one\n")
    );
    assert_eq!(reader.read(&mut source).unwrap(), Some("\n"));
    assert_eq!(reader.read(&mut source).unwrap(), Some("last\n"));
    assert_eq!(reader.read(&mut source).unwrap(), None);
}
#[test]
fn fixed_deadline_starts_with_partial_record_not_idle_connection() {
    let mut reader = Reader::new().unwrap();
    let now = std::time::Instant::now();
    assert!(reader
        .check_deadline(now + Duration::from_secs(3600))
        .is_ok());
    reader.started = Some(now);
    assert!(reader.check_deadline(now + Duration::from_secs(29)).is_ok());
    assert_eq!(
        reader
            .check_deadline(now + Duration::from_secs(30))
            .unwrap_err()
            .kind(),
        io::ErrorKind::InvalidData
    );
}
#[test]
fn full_record_limit_includes_lf_and_rejects_invalid_utf8() {
    let mut bytes = vec![b'x'; LIMIT - 1];
    bytes.push(b'\n');
    let mut reader = Reader::new().unwrap();
    assert_eq!(
        reader.read(&mut Cursor::new(bytes)).unwrap().unwrap().len(),
        LIMIT
    );
    assert_eq!(
        reader.read(&mut Cursor::new(b"\xff\n")).unwrap_err().kind(),
        io::ErrorKind::InvalidData
    );
}
