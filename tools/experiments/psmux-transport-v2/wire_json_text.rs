// ASD original, MIT. Borrowed canonical keys; string lengths, no decoded copies.
use super::Cursor;
use crate::wire_record::Error;

impl Cursor<'_> {
    pub(super) fn key(&mut self) -> Result<(usize, usize), Error> {
        if self.peek() != b'"' {
            return Err(self.error("invalid-json"));
        }
        self.i += 1;
        let start = self.i;
        while self.i < self.data.len() && self.peek() != b'"' {
            let b = self.peek();
            if !(b.is_ascii_lowercase() || b.is_ascii_digit() || b == b'_') {
                return Err(self.error("invalid-key"));
            }
            self.i += 1;
            if self.i - start > super::MAX_KEY_BYTES {
                return Err(self.error("field-limit"));
            }
        }
        if self.i == start || self.peek() != b'"' {
            return Err(self.error("invalid-key"));
        }
        let end = self.i;
        self.i += 1;
        Ok((start, end))
    }
    pub(super) fn literal(&mut self, text: &[u8]) -> Result<(), Error> {
        if !self.data[self.i..].starts_with(text) {
            return Err(self.error("invalid-json"));
        }
        self.i += text.len();
        Ok(())
    }
    pub(super) fn number(&mut self) -> Result<(), Error> {
        if self.peek() == b'-' {
            self.i += 1;
        }
        if self.peek() == b'0' {
            self.i += 1;
        } else {
            if !(b'1'..=b'9').contains(&self.peek()) {
                return Err(self.error("invalid-json"));
            }
            while self.peek().is_ascii_digit() {
                self.i += 1;
            }
        }
        if self.peek() == b'.' {
            self.i += 1;
            if !self.peek().is_ascii_digit() {
                return Err(self.error("invalid-json"));
            }
            while self.peek().is_ascii_digit() {
                self.i += 1;
            }
        }
        if matches!(self.peek(), b'e' | b'E') {
            self.i += 1;
            if matches!(self.peek(), b'+' | b'-') {
                self.i += 1;
            }
            if !self.peek().is_ascii_digit() {
                return Err(self.error("invalid-json"));
            }
            while self.peek().is_ascii_digit() {
                self.i += 1;
            }
        }
        Ok(())
    }
    fn hex4(&mut self) -> Result<u32, Error> {
        let mut n = 0;
        for _ in 0..4 {
            if self.i >= self.data.len() {
                return Err(self.error("invalid-json"));
            }
            let b = self.peek();
            self.i += 1;
            let v = match b {
                b'0'..=b'9' => b - b'0',
                b'a'..=b'f' => b - b'a' + 10,
                b'A'..=b'F' => b - b'A' + 10,
                _ => return Err(self.error("invalid-json")),
            };
            n = n * 16 + u32::from(v);
        }
        Ok(n)
    }
    pub(super) fn quoted(&mut self) -> Result<u32, Error> {
        self.i += 1;
        let mut decoded = 0;
        while self.i < self.data.len() {
            let b = self.peek();
            self.i += 1;
            match b {
                b'"' => return Ok(decoded),
                0..=0x1f => return Err(self.error("invalid-json")),
                b'\\' => {
                    if self.i == self.data.len() {
                        return Err(self.error("invalid-json"));
                    }
                    let e = self.peek();
                    self.i += 1;
                    match e {
                        b'"' | b'\\' | b'/' | b'b' | b'f' | b'n' | b'r' | b't' => decoded += 1,
                        b'u' => {
                            let u = self.hex4()?;
                            match u {
                                0xD800..=0xDBFF => {
                                    if !self.data[self.i..].starts_with(b"\\u") {
                                        return Err(self.error("invalid-json"));
                                    }
                                    self.i += 2;
                                    let v = self.hex4()?;
                                    if !(0xDC00..=0xDFFF).contains(&v) {
                                        return Err(self.error("invalid-json"));
                                    }
                                    decoded += 4;
                                }
                                0xDC00..=0xDFFF => return Err(self.error("invalid-json")),
                                0..=0x7f => decoded += 1,
                                0x80..=0x7ff => decoded += 2,
                                _ => decoded += 3,
                            }
                        }
                        _ => return Err(self.error("invalid-json")),
                    }
                }
                _ => decoded += 1, // Whole input UTF-8 already validated.
            }
        }
        Err(self.error("invalid-json"))
    }
}
