// MIT adaptation of psmux 20aa1d7's C modifier. One bounded search producer.
// Copyright (c) 2025 Godwin Sam Josh. Original LICENSE is retained.
use std::sync::{Arc, Mutex};
use crate::{format_budget as budget, wire_record::Error};
pub fn search(parser: &Arc<Mutex<vt100::Parser>>, rows: u16, cols: u16,
    pattern: &str, regex: bool, insensitive: bool, state: &crate::format_task::State) -> String {
    match observe(parser, rows, cols, pattern, regex, insensitive, || state.live()) {
        Ok(value) => value, Err(error) => { budget::fail(error); String::new() }
    }
}
pub fn observe(parser: &Arc<Mutex<vt100::Parser>>, rows: u16, cols: u16,
    pattern: &str, regex: bool, insensitive: bool, live: impl Fn() -> Result<(), Error>) -> Result<String, Error> {
    observe_at(parser, rows, cols, pattern, regex, insensitive, None, live)
}
pub fn observe_at(parser: &Arc<Mutex<vt100::Parser>>, rows: u16, cols: u16,
    pattern: &str, regex: bool, insensitive: bool, view: Option<usize>, live: impl Fn() -> Result<(), Error>) -> Result<String, Error> {
    let scope = budget::Scope::enter()?;
    let value = evaluate(parser, rows, cols, pattern, regex, insensitive, view, &live);
    live()?;
    scope.finish_value(value)
}
fn evaluate(parser: &Arc<Mutex<vt100::Parser>>, rows: u16, cols: u16,
    pattern: &str, regex: bool, insensitive: bool, view: Option<usize>, live: &impl Fn() -> Result<(), Error>) -> String {
    if pattern.is_empty() { return String::new(); }
    // Refuse before locking, copying the pattern or constructing a regex.
    if pattern.len() > 1024 { budget::refuse(); return String::new(); }
    if !budget::steps(pattern.len() + 1) { return String::new(); }
    if usize::from(rows).saturating_mul(usize::from(cols)) > 100000 || !budget::workspace(1024 * 1024) {
        budget::refuse(); return String::new();
    }
    if let Err(error) = live() { budget::fail(error); return String::new(); }
    #[cfg(all(test, not(windows)))]
    crate::render_search_probe::enter(pattern);
    let escaped = if regex { pattern.to_string() } else { regex::escape(pattern) };
    let pattern = if insensitive { format!("(?i){}", escaped) } else { escaped };
    let re = regex::RegexBuilder::new(&pattern).size_limit(65536).dfa_size_limit(65536).nest_limit(32).build();
    let re = match re { Ok(re) => re, Err(regex::Error::CompiledTooBig(_)) => { budget::refuse(); return String::new(); }, Err(_) => return String::new() };
    if let Err(error) = live() { budget::fail(error); return String::new(); }
    let Ok(parser) = crate::format_lock::acquire(parser) else { return String::new(); };
    if view.is_some_and(|offset| parser.screen().scrollback() != offset || parser.screen().size() != (rows, cols)) {
        budget::fail(crate::format_task::error("target-changed")); return String::new();
    }
    for row in 0..rows {
        if let Err(error) = live() { budget::fail(error); return String::new(); }
        let mut text = crate::format_text::Text::with_capacity(usize::from(cols));
        for col in 0..cols {
            if !budget::steps(1) { return String::new(); }
            let cell = parser.screen().cell(row, col);
            if cell.is_some_and(|cell| cell.is_wide_continuation()) { continue; }
            let value = cell.map(|c| c.contents()).unwrap_or("");
            if value.is_empty() { text.push(' '); } else { text.push_str(value); }
            if budget::failed() { return String::new(); }
        }
        if re.is_match(&text) { return row.to_string(); }
    }
    String::new()
}
