// Adapted from psmux 3.4.0 src/server/mod.rs, MIT.
// Copyright (c) 2025 Godwin Sam Josh
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
use crate::input::{
    send_bytes_to_active, send_key_to_active, send_paste_to_active, send_text_to_active,
};
#[cfg(windows)]
use crate::tree::active_pane_mut;
use crate::types::{AppState, CtrlReq};
use std::io;

pub enum Input {
    Text(String),
    Key(String),
    Paste(String),
    Bytes(Vec<u8>),
    Keys(Vec<String>, bool),
}
pub struct Effects {
    pub dirty: bool,
    pub echo: bool,
}
impl Input {
    pub fn from_request(req: CtrlReq) -> Result<Self, CtrlReq> {
        match req {
            CtrlReq::SendText(s) => Ok(Self::Text(s)),
            CtrlReq::SendKey(s) => Ok(Self::Key(s)),
            CtrlReq::SendPaste(s) => Ok(Self::Paste(s)),
            CtrlReq::SendBytes(b) => Ok(Self::Bytes(b)),
            CtrlReq::SendKeys(v, l) => Ok(Self::Keys(v, l)),
            other => Err(other),
        }
    }
    pub fn into_request(self) -> CtrlReq {
        match self {
            Self::Text(s) => CtrlReq::SendText(s),
            Self::Key(s) => CtrlReq::SendKey(s),
            Self::Paste(s) => CtrlReq::SendPaste(s),
            Self::Bytes(b) => CtrlReq::SendBytes(b),
            Self::Keys(v, l) => CtrlReq::SendKeys(v, l),
        }
    }
    pub fn retained(&self) -> Option<usize> {
        match self {
            Self::Text(s) | Self::Key(s) | Self::Paste(s) => Some(s.capacity()),
            Self::Bytes(b) => Some(b.capacity()),
            Self::Keys(v, _) => v.iter().try_fold(
                v.capacity().checked_mul(std::mem::size_of::<String>())?,
                |n, s| n.checked_add(s.capacity()),
            ),
        }
    }
    pub fn mutates(&self) -> bool {
        matches!(self, Self::Bytes(_) | Self::Keys(..))
    }
    pub fn perform(self, mut app: &mut AppState) -> io::Result<Effects> {
        let dirty = self.mutates();
        let echo = !matches!(&self, Self::Bytes(_));
        let prompt_before = crate::copy_mode::copy_prompt_text(&app.mode).is_some();
        match self {
            Self::Text(s) => {
                app.status_message = None;
                crate::input::stamp_interactive_text(&mut app);
                send_text_to_active(&mut app, &s)?;
            }
            Self::Key(k) => {
                crate::pty_trace::mark("g", 0, k.as_bytes());
                app.status_message = None;
                crate::input::stamp_interactive_key(&mut app, &k);
                send_key_to_active(&mut app, &k)?;
            }
            Self::Paste(s) => send_paste_to_active(&mut app, &s)?,
            Self::Bytes(b) => send_bytes_to_active(&mut app, &b)?,
            Self::Keys(keys, literal) => send_keys(&mut app, keys, literal)?,
        }
        Ok(Effects {
            dirty: dirty
                || prompt_before
                || crate::copy_mode::copy_prompt_text(&app.mode).is_some(),
            echo,
        })
    }
}
// Shared classification only: native mode/key tables still perform the action.
// The bool means the original named-key path lowercases this token.
pub fn copy_key_token(key: &str) -> (Option<&str>, bool) {
    const NAMED: &[(&str, &str)] = &[
        ("ENTER", "enter"),
        ("TAB", "tab"),
        ("BTAB", "btab"),
        ("BACKTAB", "btab"),
        ("ESCAPE", "esc"),
        ("ESC", "esc"),
        ("SPACE", "space"),
        ("BSPACE", "backspace"),
        ("BACKSPACE", "backspace"),
        ("UP", "up"),
        ("DOWN", "down"),
        ("RIGHT", "right"),
        ("LEFT", "left"),
        ("HOME", "home"),
        ("END", "end"),
        ("PAGEUP", "pageup"),
        ("PPAGE", "pageup"),
        ("PAGEDOWN", "pagedown"),
        ("NPAGE", "pagedown"),
        ("DELETE", "delete"),
        ("DC", "delete"),
        ("INSERT", "insert"),
        ("IC", "insert"),
    ];
    if let Some((_, name)) = NAMED.iter().find(|(old, _)| key.eq_ignore_ascii_case(old)) {
        return (Some(name), false);
    }
    let bytes = key.as_bytes();
    let modified = bytes.len() > 2
        && bytes[1] == b'-'
        && matches!(bytes[0], b'C' | b'c' | b'M' | b'm' | b'S' | b's');
    let function = bytes.len() >= 2
        && matches!(bytes[0], b'F' | b'f')
        && bytes[1..].iter().all(u8::is_ascii_digit);
    if modified || function {
        (Some(key), true)
    } else {
        (None, false)
    }
}
fn send_keys(mut app: &mut AppState, keys: Vec<String>, literal: bool) -> io::Result<()> {
    let in_copy = app.mode.in_copy();
    if in_copy {
        // In copy/search mode — route through mode-aware handlers
        if literal {
            send_text_to_active(&mut app, &keys.join(""))?;
        } else {
            // #490: `keys` holds the send-keys arguments as
            // separate tokens. Match each WHOLE token as a
            // named key or send it verbatim — never split a
            // token on whitespace, which destroyed spacing
            // inside quoted arguments.
            let parts: Vec<&str> = keys.iter().map(|s| s.as_str()).collect();
            for key in parts.iter() {
                let (name, lower) = copy_key_token(key);
                match name {
                    Some(name) if lower => send_key_to_active(&mut app, &name.to_lowercase())?,
                    Some(name) => send_key_to_active(&mut app, name)?,
                    None => send_text_to_active(&mut app, key)?,
                }
            }
        }
    } else if literal {
        send_text_to_active(&mut app, &keys.join(""))?;
    } else {
        // #490: `keys` holds the send-keys arguments as
        // separate tokens. A token either matches a named key
        // in its entirety or is typed verbatim with its
        // whitespace intact; a single separator space is
        // still inserted between adjacent PLAIN tokens for
        // backward compatibility with multi word scripts
        // (strict tmux would concatenate them).
        let parts: Vec<&str> = keys.iter().map(|s| s.as_str()).collect();
        for (i, key) in parts.iter().enumerate() {
            let key_upper = key.to_uppercase();
            let _is_special = matches!(
                key_upper.as_str(),
                "ENTER"
                    | "TAB"
                    | "BTAB"
                    | "BACKTAB"
                    | "ESCAPE"
                    | "ESC"
                    | "SPACE"
                    | "BSPACE"
                    | "BACKSPACE"
                    | "UP"
                    | "DOWN"
                    | "RIGHT"
                    | "LEFT"
                    | "HOME"
                    | "END"
                    | "PAGEUP"
                    | "PPAGE"
                    | "PAGEDOWN"
                    | "NPAGE"
                    | "DELETE"
                    | "DC"
                    | "INSERT"
                    | "IC"
                    | "F1"
                    | "F2"
                    | "F3"
                    | "F4"
                    | "F5"
                    | "F6"
                    | "F7"
                    | "F8"
                    | "F9"
                    | "F10"
                    | "F11"
                    | "F12"
            ) || key_upper.starts_with("C-")
                || key_upper.starts_with("M-")
                || key_upper.starts_with("S-");

            match key_upper.as_str() {
                "ENTER" => send_text_to_active(&mut app, "\r")?,
                "TAB" => send_text_to_active(&mut app, "\t")?,
                "BTAB" | "BACKTAB" => send_text_to_active(&mut app, "\x1b[Z")?,
                "ESCAPE" | "ESC" => send_text_to_active(&mut app, "\x1b")?,
                "SPACE" => send_text_to_active(&mut app, " ")?,
                "BSPACE" | "BACKSPACE" => send_text_to_active(&mut app, "\x7f")?,
                // DECCKM app-cursor mode: SS3, not CSI (see crate::input::csi_cursor_to_ss3).
                "UP" => send_key_to_active(&mut app, "up")?,
                "DOWN" => send_key_to_active(&mut app, "down")?,
                "RIGHT" => send_key_to_active(&mut app, "right")?,
                "LEFT" => send_key_to_active(&mut app, "left")?,
                "HOME" => send_key_to_active(&mut app, "home")?,
                "END" => send_key_to_active(&mut app, "end")?,
                "PAGEUP" | "PPAGE" => send_text_to_active(&mut app, "\x1b[5~")?,
                "PAGEDOWN" | "NPAGE" => send_text_to_active(&mut app, "\x1b[6~")?,
                "DELETE" | "DC" => send_text_to_active(&mut app, "\x1b[3~")?,
                "INSERT" | "IC" => send_text_to_active(&mut app, "\x1b[2~")?,
                "F1" => send_text_to_active(&mut app, "\x1bOP")?,
                "F2" => send_text_to_active(&mut app, "\x1bOQ")?,
                "F3" => send_text_to_active(&mut app, "\x1bOR")?,
                "F4" => send_text_to_active(&mut app, "\x1bOS")?,
                "F5" => send_text_to_active(&mut app, "\x1b[15~")?,
                "F6" => send_text_to_active(&mut app, "\x1b[17~")?,
                "F7" => send_text_to_active(&mut app, "\x1b[18~")?,
                "F8" => send_text_to_active(&mut app, "\x1b[19~")?,
                "F9" => send_text_to_active(&mut app, "\x1b[20~")?,
                "F10" => send_text_to_active(&mut app, "\x1b[21~")?,
                "F11" => send_text_to_active(&mut app, "\x1b[23~")?,
                "F12" => send_text_to_active(&mut app, "\x1b[24~")?,
                // Modifier + special key combos (C-Left, S-Right, C-M-Up, etc.)
                // must be checked BEFORE the generic C-x / M-x single-char handlers.
                s if crate::input::parse_modified_special_key(s).is_some() => {
                    let seq = crate::input::parse_modified_special_key(s).unwrap();
                    send_text_to_active(&mut app, &seq)?;
                }
                s if s.starts_with("C-M-") || s.starts_with("C-m-") => {
                    if let Some(c) = key.chars().nth(4) {
                        if let Some(ctrl) = crate::input::ctrl_char_send_keys_byte(c) {
                            send_text_to_active(&mut app, &format!("\x1b{}", ctrl as char))?;
                        }
                    }
                }
                // Ctrl+Shift+<punctuation/digit> that collapses to a single
                // C0 byte, e.g. Ctrl+/ delivered by ConPTY terminals
                // (Alacritty, WezTerm) as "C-S--" (VK_OEM_MINUS + Ctrl +
                // Shift).  It must reach the child as 0x1f (^_), matching
                // Ctrl+_ and tmux, so neovim's Ctrl+/ comment toggle fires
                // (issue #394).  This MUST precede the generic C- arm below,
                // whose nth(2) extraction would otherwise read the 'S' and
                // mis-send Ctrl+S.
                s if (s.starts_with("C-S-") || s.starts_with("C-s-"))
                    && s.chars().count() == 5
                    && s.chars().nth(4).map_or(false, |c| !c.is_ascii_alphabetic()) =>
                {
                    if let Some(c) = s.chars().nth(4) {
                        // Issue #623: Ctrl+Shift+<digit> (Far's folder
                        // shortcuts) has no VT encoding either.
                        #[cfg(windows)]
                        let handled = match ctrl_key_record_seq_for_active(&mut app, c, true) {
                            Some(seq) => {
                                send_text_to_active(&mut app, &seq)?;
                                crate::input::mark_win32_input_latched(&mut app);
                                true
                            }
                            None => false,
                        };
                        #[cfg(not(windows))]
                        let handled = false;
                        if !handled {
                            if let Some(ctrl) = crate::input::ctrl_char_send_keys_byte(c) {
                                send_text_to_active(&mut app, &String::from(ctrl as char))?;
                            }
                        }
                    }
                }
                // Ctrl+Space by name: a space cannot survive as the
                // third character of "C-x" on a whitespace split
                // command line, and the generic C- arm below would read
                // the 'S' of "C-Space" and send Ctrl+S.  tmux byte: NUL.
                "C-Space" | "c-space" | "C-space" => {
                    #[cfg(windows)]
                    let handled = match ctrl_key_record_seq_for_active(&mut app, ' ', false) {
                        Some(seq) => {
                            send_text_to_active(&mut app, &seq)?;
                            crate::input::mark_win32_input_latched(&mut app);
                            true
                        }
                        None => false,
                    };
                    #[cfg(not(windows))]
                    let handled = false;
                    if !handled {
                        send_text_to_active(&mut app, "\x00")?;
                    }
                }
                s if s.starts_with("C-") => {
                    if let Some(c) = s.chars().nth(2) {
                        let Some(ctrl) = crate::input::ctrl_char_send_keys_byte(c) else {
                            continue;
                        };
                        // On Windows with Win32 input mode, write the key as
                        // a Win32 input mode escape sequence so ConPTY generates
                        // a proper KEY_EVENT with VK + LEFT_CTRL_PRESSED (#305).
                        #[cfg(windows)]
                        {
                            if c.is_ascii_alphabetic() {
                                // Keep Ctrl+C on the legacy interrupt path:
                                // raw 0x03 + the interrupt router. The router
                                // runs BEFORE the byte: when it decides "raw
                                // 0x03 only" it may strip PROCESSED_INPUT from
                                // the pane console so conhost delivers the byte
                                // as input instead of converting it into a
                                // console-wide CTRL_C_EVENT that aborts a
                                // booting WSL launch (#579).
                                if ctrl == 0x03 {
                                    let mut queued = false;
                                    if let Some(win) = app.windows.get_mut(app.active_idx) {
                                        // The console signal bypasses the pane
                                        // writer, so it needs the input-off gate
                                        // send_text_to_active applies to the byte.
                                        if let Some(p) =
                                            active_pane_mut(&mut win.root, &win.active_path)
                                                .filter(|p| p.accepts_input())
                                        {
                                            if p.child_pid.is_none() {
                                                p.child_pid =
                                                    crate::platform::mouse_inject::get_child_pid(
                                                        &*p.child,
                                                    );
                                            }
                                            if let Some(pid) = p.child_pid {
                                                queued = crate::native_interrupt::dispatch(
                                                    &mut *p.writer,
                                                    pid,
                                                );
                                                if !queued {
                                                    crate::platform::mouse_inject::send_ctrl_c_event(pid,false);
                                                }
                                            }
                                        }
                                    }
                                    if !queued {
                                        send_text_to_active(&mut app, &String::from(ctrl as char))?;
                                    }
                                } else {
                                    let vk = crate::platform::mouse_inject::char_to_vk(c);
                                    let scan = crate::platform::mouse_inject::vk_to_scan(vk);
                                    let u_char = (c.to_ascii_lowercase() as u16) & 0x1F;
                                    const LEFT_CTRL_PRESSED: u32 = 0x0008;
                                    let seq = crate::input::win32_input_key_seq(
                                        vk,
                                        scan,
                                        u_char,
                                        LEFT_CTRL_PRESSED,
                                    );
                                    send_text_to_active(&mut app, &seq)?;
                                    // Writing this LATCHES the receiving ConPTY into
                                    // win32 input mode for good: conhost stops
                                    // dispatching a dangling ESC as the Escape key,
                                    // so every later bare 0x1b would vanish (#588).
                                    // Remember it, so a lone Escape is written in
                                    // win32 form too from here on.
                                    crate::input::mark_win32_input_latched(&mut app);
                                }
                            } else if let Some(seq) =
                                ctrl_key_record_seq_for_active(&mut app, c, false)
                            {
                                // Issue #623: Ctrl+<digit> has no VT
                                // encoding at all, so a record reading
                                // pane (Far Manager) was handed the
                                // bare digit and could not tell it from
                                // an unmodified keypress.
                                send_text_to_active(&mut app, &seq)?;
                                crate::input::mark_win32_input_latched(&mut app);
                            } else {
                                send_text_to_active(&mut app, &String::from(ctrl as char))?;
                            }
                        }
                        #[cfg(not(windows))]
                        send_text_to_active(&mut app, &String::from(ctrl as char))?;
                    }
                }
                s if s.starts_with("M-") => {
                    if let Some(c) = key.chars().nth(2) {
                        send_text_to_active(&mut app, &format!("\x1b{}", c))?;
                    }
                }
                _ => {
                    // Plain token: typed VERBATIM (#490 — the
                    // token's own whitespace is untouched).
                    // Keep the historical single separator
                    // space between two adjacent plain tokens
                    // so existing multi word scripts like
                    // `send-keys echo hi Enter` keep working.
                    send_text_to_active(&mut app, key)?;
                    if i + 1 < parts.len() {
                        let next_upper = parts[i + 1].to_uppercase();
                        let next_is_special = matches!(
                            next_upper.as_str(),
                            "ENTER"
                                | "TAB"
                                | "BTAB"
                                | "BACKTAB"
                                | "ESCAPE"
                                | "ESC"
                                | "SPACE"
                                | "BSPACE"
                                | "BACKSPACE"
                                | "UP"
                                | "DOWN"
                                | "RIGHT"
                                | "LEFT"
                                | "HOME"
                                | "END"
                                | "PAGEUP"
                                | "PPAGE"
                                | "PAGEDOWN"
                                | "NPAGE"
                                | "DELETE"
                                | "DC"
                                | "INSERT"
                                | "IC"
                                | "F1"
                                | "F2"
                                | "F3"
                                | "F4"
                                | "F5"
                                | "F6"
                                | "F7"
                                | "F8"
                                | "F9"
                                | "F10"
                                | "F11"
                                | "F12"
                        ) || next_upper.starts_with("C-")
                            || next_upper.starts_with("M-")
                            || next_upper.starts_with("S-");
                        if !next_is_special {
                            send_text_to_active(&mut app, " ")?;
                        }
                    }
                }
            }
        }
    }

    Ok(())
}
#[cfg(windows)]
fn ctrl_key_record_seq_for_active(app: &mut AppState, c: char, shift: bool) -> Option<String> {
    let seq = crate::input::ctrl_key_win32_seq(c, shift)?;
    if crate::input::active_pane_is_record_reader(app) {
        Some(seq)
    } else {
        None
    }
}
