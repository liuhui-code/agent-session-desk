// ASD context adapter; MIT adaptation of pinned psmux 20aa1d7 format getters.
// Original LICENSE retained in the prepared source; no native handles cloned.
use crate::format_context::Context;
use crate::types::AppState;
use crate::tree::{active_pane, count_panes, get_active_pane_id};
impl Context for AppState {
    fn active_idx(&self) -> usize { self.active_idx }
    fn real_active_idx(&self) -> usize { self.temp_focus_saved_active.unwrap_or(self.active_idx) }
    fn window_count(&self) -> usize { self.windows.len() }
    fn pane_count(&self, window: usize) -> usize {
        self.windows.get(window).map_or(0, |w| count_panes(&w.root).saturating_add(w.floating.len()))
    }
    fn find_pane(&self, pane: usize) -> Option<(usize, usize)> {
        crate::tree::find_pane_by_id_global(self, pane).or_else(|| {
            self.windows.iter().enumerate().find_map(|(wi, w)| {
                w.floating.iter().position(|p| p.id == pane).map(|fi| (wi, count_panes(&w.root) + fi))
            })
        })
    }
    fn clients(&self) -> Vec<u64> {
        if !crate::format_budget::workspace(self.client_registry.len().saturating_mul(4 * std::mem::size_of::<u64>())) {
            return Vec::new();
        }
        let mut clients: Vec<u64> = self.client_registry.keys().copied().collect();
        clients.sort_unstable(); clients
    }
    fn variable(&self, name: &str, window: usize, client: bool) -> Option<String> {
        if client && name.starts_with("client_") {
            if let Some(value) = super::expand_client_var(name, self) { return Some(value); }
        }
        let value = super::expand_var_inner(name, self, window);
        if value == super::UNKNOWN_VAR { None } else { Some(value) }
    }
    fn option(&self, name: &str) -> Option<String> { super::lookup_option(name, self) }
    fn shell(&self, command: &str, _window: usize) -> String { super::run_shell_command(command, self) }
    fn shorthand(&self, code: u8, index: usize) -> String {
        let window = self.windows.get(index);
        match code {
            b'S' => self.session_name.clone(),
            b'I' => if index < self.windows.len() { self.win_display_index(index) } else { 0 }.to_string(),
            b'W' => window.map(|w| w.name.clone()).unwrap_or_default(),
            b'T' => window.map(|w| {
                let title = active_pane(&w.root, &w.active_path).map(|p| p.title.as_str()).unwrap_or("");
                if title.is_empty() { super::hostname_cached() } else { title.to_string() }
            }).unwrap_or_default(),
            b'P' => window.map(|w| {
                let id = get_active_pane_id(&w.root, &w.active_path).unwrap_or(0);
                let position = crate::tree::get_pane_position_in_window(&w.root, id).unwrap_or(0);
                (position + self.pane_base_index).to_string()
            }).unwrap_or_default(),
            b'F' => if index == self.real_active_idx() { "*" } else if index == self.last_window_idx { "-" } else { "" }.into(),
            b'H' | b'h' => super::hostname_cached(),
            b'D' => window.map(|w| format!("%{}", get_active_pane_id(&w.root, &w.active_path).unwrap_or(0))).unwrap_or_default(),
            _ => String::new(),
        }
    }
    fn search(&self, pattern: &str, regex: bool, insensitive: bool, win_idx: usize) -> String {
        let app = self;
        let _regex = &regex;
        let _case_insensitive = &insensitive;
            if pattern.is_empty() { return String::new(); }
            if let Some(w) = app.windows.get(win_idx) {
                if let Some(p) = active_pane(&w.root, &w.active_path) {
                    if let Ok(parser) = crate::format_lock::acquire(&p.term) {
                        let screen = parser.screen();
                        let re_result = if *_regex {
                            let pat = if *_case_insensitive { format!("(?i){}", pattern) } else { pattern.to_string() };
                            regex::Regex::new(&pat).ok()
                        } else {
                            let escaped = regex::escape(pattern);
                            let pat = if *_case_insensitive { format!("(?i){}", escaped) } else { escaped };
                            regex::Regex::new(&pat).ok()
                        };
                        if let Some(re) = re_result {
                            for r in 0..p.last_rows {
                                let mut row_text = String::with_capacity(p.last_cols as usize);
                                for c in 0..p.last_cols {
                                    if let Some(cell) = screen.cell(r, c) {
                                        let t = cell.contents();
                                        if t.is_empty() { row_text.push(' '); } else { row_text.push_str(t); }
                                    } else { row_text.push(' '); }
                                }
                                if re.is_match(&row_text) {
                                    return r.to_string();
                                }
                            }
                        }
                    }
                }
            }
            String::new()
    }
}
