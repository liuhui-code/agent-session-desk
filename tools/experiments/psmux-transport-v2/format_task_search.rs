// MIT adaptation of psmux 20aa1d7's C modifier. Search stays off Main.
// Copyright (c) 2025 Godwin Sam Josh. Original LICENSE is retained.
use std::sync::{Arc, Mutex};
pub fn search(parser: &Arc<Mutex<vt100::Parser>>, rows: u16, cols: u16,
    pattern: &str, regex: bool, insensitive: bool, state: &crate::format_task::State) -> String {
    if pattern.is_empty() { return String::new(); }
    if usize::from(rows).saturating_mul(usize::from(cols)) > 100000 {
        crate::format_budget::refuse(); return String::new();
    }
    let Ok(parser) = crate::format_lock::acquire(parser) else { return String::new(); };
    if pattern.len() > 1024 || !crate::format_budget::workspace(1024 * 1024) {
        crate::format_budget::refuse(); return String::new();
    }
    let escaped = if regex { pattern.to_string() } else { regex::escape(pattern) };
    let pattern = if insensitive { format!("(?i){}", escaped) } else { escaped };
    let re = regex::RegexBuilder::new(&pattern).size_limit(65536).dfa_size_limit(65536).nest_limit(32).build();
    let re = match re { Ok(re) => re, Err(regex::Error::CompiledTooBig(_)) => { crate::format_budget::refuse(); return String::new(); }, Err(_) => return String::new() };
    for row in 0..rows {
        if let Err(error) = state.live() { crate::format_budget::fail(error); return String::new(); }
        let mut text = crate::format_text::Text::with_capacity(usize::from(cols));
        for col in 0..cols {
            let value = parser.screen().cell(row, col).map(|c| c.contents()).unwrap_or("");
            if value.is_empty() { text.push(' '); } else { text.push_str(value); }
            if crate::format_budget::failed() { return String::new(); }
        }
        if re.is_match(&text) { return row.to_string(); }
    }
    String::new()
}
