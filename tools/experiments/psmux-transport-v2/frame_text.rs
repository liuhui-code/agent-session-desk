// ASD original implementation, MIT. Borrowed escaping and compatible JSON edits.
use crate::capture_text::CaptureText;
use std::fmt::{self, Write};
use std::ops::Deref;

pub trait Buffer: Write + Deref<Target = str> {
    fn push_str(&mut self, text: &str) {
        let _ = self.write_str(text);
    }
    fn push(&mut self, value: char) {
        let _ = self.write_char(value);
    }
    fn pop(&mut self) -> Option<char>;
    fn reject_resource(&mut self);
}
impl Buffer for String {
    fn reject_resource(&mut self) {
        self.clear();
        self.push_str("ERROR: terminal resource limit");
    }
    fn pop(&mut self) -> Option<char> {
        String::pop(self)
    }
}
impl Buffer for CaptureText {
    fn reject_resource(&mut self) {
        CaptureText::reject_resource(self);
    }
    fn pop(&mut self) -> Option<char> {
        CaptureText::pop(self)
    }
}
// Lowercasing also owns storage: keep it in the same transport pool.
pub fn lowercase(text: &str) -> CaptureText {
    let mut out = CaptureText::new();
    for ch in text.chars().flat_map(char::to_lowercase) {
        out.push(ch);
        if out.failed() {
            break;
        }
    }
    out
}
pub struct Escaped<'a>(pub &'a str);
impl fmt::Display for Escaped<'_> {
    fn fmt(&self, out: &mut fmt::Formatter<'_>) -> fmt::Result {
        for value in self.0.chars() {
            match value {
                '\\' => out.write_str("\\\\")?,
                '"' => out.write_str("\\\"")?,
                '\n' => out.write_str("\\n")?,
                '\r' => out.write_str("\\r")?,
                '\t' => out.write_str("\\t")?,
                c if (c as u32) < 0x20 => write!(out, "\\u{:04x}", c as u32)?,
                c => out.write_char(c)?,
            }
        }
        Ok(())
    }
}
pub fn escaped_into<B: Buffer>(out: &mut B, text: &str) {
    let _ = write!(out, "{}", Escaped(text));
}
#[cfg(test)]
#[path = "frame_text_tests.rs"]
mod tests;
