// ASD original MIT. Growth is admitted before allocation; original text stays
// unpublished on failure. Only active format scopes impose their policy.
use crate::format_budget as budget;
use std::fmt;
use std::ops::Deref;
pub struct Text { text: String }
impl Text {
    pub fn with_capacity(capacity: usize) -> Self {
        if !budget::active() { return Self { text: String::with_capacity(capacity) }; }
        let capacity = capacity.min(budget::STRING);
        let mut value = Self { text: String::new() };
        if capacity != 0 && budget::allocation(capacity) {
            if value.text.try_reserve_exact(capacity).is_err() { budget::refuse(); }
        }
        value
    }
    fn append(&mut self, text: &str) -> bool {
        if !budget::active() { self.text.push_str(text); return true; }
        if budget::failed() { return false; }
        let Some(size) = self.text.len().checked_add(text.len()).filter(|n| *n <= budget::STRING) else {
            budget::refuse(); return false;
        };
        if size > self.text.capacity() {
            let capacity = size.max(self.text.capacity().saturating_mul(2)).max(64).min(budget::STRING);
            if !budget::allocation(capacity) { return false; }
            let mut next = String::new();
            if next.try_reserve_exact(capacity).is_err() { budget::refuse(); return false; }
            next.push_str(&self.text);
            self.text = next;
        }
        self.text.push_str(text);
        true
    }
    pub fn push_str(&mut self, text: &str) { self.append(text); }
    pub fn push(&mut self, value: char) {
        let mut bytes = [0; 4]; self.append(value.encode_utf8(&mut bytes));
    }
    pub fn into_string(self) -> String { self.text }
}
impl Deref for Text { type Target = str; fn deref(&self) -> &str { &self.text } }
impl fmt::Write for Text {
    fn write_str(&mut self, text: &str) -> fmt::Result {
        if self.append(text) { Ok(()) } else { Err(fmt::Error) }
    }
}
pub fn join<T: std::borrow::Borrow<str>>(parts: &[T], separator: &str) -> String {
    if !budget::active() { return parts.join(separator); }
    let size = parts.iter().try_fold(0usize, |size, part| {
        size.checked_add(part.borrow().len())
    }).and_then(|size| separator.len().checked_mul(parts.len().saturating_sub(1))
        .and_then(|separators| size.checked_add(separators)));
    let Some(size) = size.filter(|n| *n <= budget::STRING) else { budget::refuse(); return String::new(); };
    let mut output = Text::with_capacity(size);
    for (i, part) in parts.iter().enumerate() {
        if i != 0 { output.push_str(separator); }
        output.push_str(part.borrow());
        if budget::failed() { return String::new(); }
    }
    output.into_string()
}

// Borrowed terminal metadata is admitted before its first owned projection.
// A later trim must not conceal an oversized copy from the producer budget.
pub fn copy(text: &str) -> String {
    if budget::allocation(text.len()) { text.to_owned() } else { String::new() }
}
