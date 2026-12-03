use super::*;

struct ShortWriter {
    bytes: Vec<u8>,
    remaining: usize,
}
impl Write for ShortWriter {
    fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
        if self.remaining == 0 {
            return Err(io::ErrorKind::BrokenPipe.into());
        }
        let n = bytes.len().min(3).min(self.remaining);
        self.bytes.extend_from_slice(&bytes[..n]);
        self.remaining -= n;
        Ok(n)
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}

#[test]
fn short_writes_preserve_one_complete_line_and_partial_failure_has_no_false_lf() {
    let mut writer = ShortWriter {
        bytes: Vec::new(),
        remaining: 100,
    };
    line(&mut writer, "{\"x\":1}").unwrap();
    assert_eq!(writer.bytes, b"{\"x\":1}\n");
    let mut writer = ShortWriter {
        bytes: Vec::new(),
        remaining: 3,
    };
    assert!(line(&mut writer, "{\"x\":1}").is_err());
    assert_eq!(writer.bytes, b"{\"x");
}
