// ASD original MIT. Two-pass replacement admission. No regex source copied.
// Interpolation syntax is the fixed regex 1.13.1 public replacement contract.
use crate::format_budget as budget;
use regex::{Captures, Regex};

fn pieces(caps: &Captures<'_>, replacement: &str, mut emit: impl FnMut(&str)) {
    let mut rest = replacement;
    while let Some(dollar) = rest.find('$') {
        emit(&rest[..dollar]);
        rest = &rest[dollar + 1..];
        if let Some(next) = rest.strip_prefix('$') {
            emit("$"); rest = next; continue;
        }
        let reference = if let Some(braced) = rest.strip_prefix('{') {
            braced.find('}').map(|end| (&braced[..end], end + 2))
        } else {
            let length = rest.bytes().take_while(|b| b.is_ascii_alphanumeric() || *b == b'_').count();
            (length != 0).then(|| (&rest[..length], length))
        };
        if let Some((name, consumed)) = reference {
            let value = match name.parse::<usize>() {
                Ok(index) => caps.get(index),
                Err(_) => caps.name(name),
            };
            if let Some(value) = value { emit(value.as_str()); }
            rest = &rest[consumed..];
        } else { emit("$"); }
    }
    emit(rest);
}

pub fn first(re: &Regex, value: &str, replacement: &str) -> String {
    if !budget::active() { return re.replace(value, replacement).into_owned(); }
    let slots = re.captures_len().checked_mul(4 * std::mem::size_of::<usize>());
    if !slots.is_some_and(budget::workspace) || !budget::steps(value.len().saturating_add(replacement.len())) {
        return String::new();
    }
    let Some(caps) = re.captures(value) else {
        if !budget::allocation(value.len()) { return String::new(); }
        return value.to_string();
    };
    let whole = caps.get(0).expect("successful regex always has group zero");
    let mut length = Some(whole.start() + value.len() - whole.end());
    pieces(&caps, replacement, |part| {
        length = length.and_then(|length| length.checked_add(part.len()));
    });
    let Some(length) = length.filter(|n| *n <= budget::STRING) else {
        budget::refuse(); return String::new();
    };
    let mut output = crate::format_text::Text::with_capacity(length);
    output.push_str(&value[..whole.start()]);
    pieces(&caps, replacement, |part| output.push_str(part));
    output.push_str(&value[whole.end()..]);
    output.into_string()
}

#[cfg(test)]
#[path = "format_replace_tests.rs"]
mod tests;
