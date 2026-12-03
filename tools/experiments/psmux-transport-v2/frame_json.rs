// ASD original implementation, MIT. Serialize directly into a leased buffer.
use crate::capture_text::CaptureText;
use std::fmt::Write as _;
use std::io::{self, Write};

struct Utf8Writer<'a> {
    output: &'a mut CaptureText,
    pending: [u8; 4],
    used: usize,
    poisoned: bool,
}
impl<'a> Utf8Writer<'a> {
    fn new(output: &'a mut CaptureText) -> Self {
        Self {
            output,
            pending: [0; 4],
            used: 0,
            poisoned: false,
        }
    }
    fn invalid() -> io::Error {
        io::Error::new(
            io::ErrorKind::InvalidData,
            "terminal metadata UTF-8 invalid",
        )
    }
    fn reject(&mut self) -> io::Error {
        self.poisoned = true;
        Self::invalid()
    }
    fn capacity() -> io::Error {
        io::Error::new(
            io::ErrorKind::OutOfMemory,
            "terminal metadata capacity exhausted",
        )
    }
    fn append(&mut self, text: &str) -> io::Result<()> {
        self.output.write_str(text).map_err(|_| Self::capacity())
    }
    fn complete(&self) -> io::Result<()> {
        if self.output.failed() {
            return Err(Self::capacity());
        }
        if self.used != 0 || self.poisoned {
            Err(Self::invalid())
        } else {
            Ok(())
        }
    }
}
impl Write for Utf8Writer<'_> {
    fn write(&mut self, input: &[u8]) -> io::Result<usize> {
        if self.poisoned {
            return Err(self.reject());
        }
        if self.output.failed() || input.len().saturating_add(self.used) > self.output.remaining() {
            self.output.reject_resource();
            return Err(Self::capacity());
        }
        let mut rest = input;
        while self.used != 0 && !rest.is_empty() {
            if self.used >= 4 {
                return Err(self.reject());
            }
            self.pending[self.used] = rest[0];
            self.used += 1;
            rest = &rest[1..];
            match std::str::from_utf8(&self.pending[..self.used]) {
                Ok(value) => {
                    self.output.write_str(value).map_err(|_| Self::capacity())?;
                    self.used = 0;
                }
                Err(error) if error.error_len().is_some() => return Err(self.reject()),
                Err(_) => {}
            }
        }
        if !rest.is_empty() {
            match std::str::from_utf8(rest) {
                Ok(value) => self.append(value)?,
                Err(error) => {
                    let good = error.valid_up_to();
                    if good != 0 {
                        self.append(
                            std::str::from_utf8(&rest[..good]).map_err(|_| Self::invalid())?,
                        )?;
                    }
                    if error.error_len().is_some() {
                        return Err(self.reject());
                    }
                    let tail = &rest[good..];
                    if tail.len() >= 4 {
                        return Err(self.reject());
                    }
                    self.pending[..tail.len()].copy_from_slice(tail);
                    self.used = tail.len();
                }
            }
        }
        Ok(input.len())
    }
    fn flush(&mut self) -> io::Result<()> {
        Ok(())
    }
}

pub fn encode<T: serde::Serialize>(value: &T) -> io::Result<CaptureText> {
    let mut output = CaptureText::new();
    let result = {
        let mut writer = Utf8Writer::new(&mut output);
        serde_json::to_writer(&mut writer, value)
            .map_err(|_| ())
            .and_then(|_| writer.complete().map_err(|_| ()))
    };
    if output.failed() {
        return output.finish();
    }
    if result.is_err() {
        return Err(io::Error::other("terminal metadata serialization failed"));
    }
    output.finish()
}
#[cfg(test)]
#[path = "frame_json_tests.rs"]
mod tests;
