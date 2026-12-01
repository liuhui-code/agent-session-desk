// Psmux functions: MIT, preserved from the published source archive.
// See third_party/psmux/LICENSE; functions below are extracted unchanged.
#![allow(dead_code)]


const SENDKEYS_BTAB: &str = "\x1b[Z";

const SENDKEYS_TAB: &str = "\t";

pub(crate) const LEFT_CTRL_PRESSED: u32 = 0x0008;

pub(crate) const SHIFT_PRESSED: u32 = 0x0010;

pub(crate) const LEFT_ALT_PRESSED: u32 = 0x0002;

pub(crate) const ENHANCED_KEY: u32 = 0x0100;

pub fn parse_modified_special_key(s: &str) -> Option<String> {
    let upper = s.to_uppercase();
    // Extract modifier prefixes and base key name
    let mut rest = upper.as_str();
    let mut bits: u8 = 0;
    loop {
        if rest.starts_with("C-") { bits |= 4; rest = &rest[2..]; }
        else if rest.starts_with("M-") { bits |= 2; rest = &rest[2..]; }
        else if rest.starts_with("S-") { bits |= 1; rest = &rest[2..]; }
        else { break; }
    }
    if bits == 0 { return None; } // no modifiers found
    let m = bits + 1; // xterm modifier param = 1 + modifier bits
    // Match the base key name
    match rest {
        // Enter is the second modified special key whose Windows encoding is
        // NOT a CSI sequence (issue #611, same shape as Backspace in #610).
        //
        // Measured by writing each candidate into a real pseudoconsole, the
        // same thing psmux gives a pane:
        //   ESC [ 13;2 ~   (S-Enter)  -> ZERO input records
        //   ESC [ 13;3 ~   (M-Enter)  -> ZERO input records
        //   1b 0d                     -> REC DOWN vk=0x0D uChar=0x000D ctrl=0x0002 [LALT]
        // So the CSI form silently delivered nothing at all to a pane child,
        // while ESC CR is what ConPTY turns back into a modified Return.  It
        // is also what `encode_key_event` already sends for a modified Enter
        // typed by a real user, so the binding and the keystroke now agree,
        // and it matches tmux, whose `M-Enter` is written as the `\033` prefix
        // (input-keys.c) followed by the key's own CR.
        "ENTER" | "RETURN" | "CR" => {
            #[cfg(windows)]
            {
                if bits & 4 == 0 {
                    // Shift and/or Alt: ESC CR, the pair libuv reports as
                    // meta+return so node TUIs insert a newline.
                    return Some("\x1b\r".to_string());
                }
                if bits == 4 {
                    // Plain Ctrl+Enter is LF, matching Windows Terminal and the
                    // native VK_RETURN injection payload (#409).
                    return Some("\n".to_string());
                }
            }
            Some(format!("\x1b[13;{}~", m))
        }
        "TAB" => Some(format!("\x1b[9;{}~", m)),
        "BTAB" | "BACKTAB" => {
            // Shift is implicit in BackTab; ensure Shift bit is set in the bitmask
            let sm = (bits | 1) + 1;
            Some(format!("\x1b[9;{}~", sm))
        }
        // Backspace is the one modified special key whose Windows encoding is a
        // RAW BYTE rather than a CSI sequence, so it cannot use `m` (issue #610).
        //
        // Measured against a real pseudoconsole (the same thing psmux gives a
        // pane), in both directions:
        //   * ConPTY's input parser turns the byte 0x7f into VK_BACK with no
        //     modifiers, and the byte 0x08 into VK_BACK with LEFT_CTRL_PRESSED.
        //   * conhost's own record to VT encoder produces exactly those two
        //     bytes for Backspace and Ctrl+Backspace, and 1b 7f for Alt+Backspace.
        // So 0x08 is not an approximation of Ctrl+Backspace on Windows, it IS
        // the encoding, and it is what a record reading app such as PSReadLine
        // needs to run BackwardKillWord.
        //
        // A CSI form would deliver NOTHING: ESC [ 127;5 u, ESC [ 8;5 u and
        // ESC [ 27;5;127 ~ were all measured to be silently discarded by the
        // ConPTY input parser, producing zero input records.
        //
        // Alt takes the usual ESC prefix, matching tmux 3.4, whose
        // `send-keys M-BSpace` writes 1b 7f into the pane.  Shift has no
        // distinct encoding on either side (conhost sends plain 0x7f for
        // Shift+Backspace), so S- collapses onto the unmodified byte.
        "BSPACE" | "BACKSPACE" => {
            let base = if bits & 4 != 0 { '\u{8}' } else { '\u{7f}' };
            if bits & 2 != 0 {
                Some(format!("\x1b{}", base))
            } else {
                Some(base.to_string())
            }
        }
        "LEFT" => Some(format!("\x1b[1;{}D", m)),
        "RIGHT" => Some(format!("\x1b[1;{}C", m)),
        "UP" => Some(format!("\x1b[1;{}A", m)),
        "DOWN" => Some(format!("\x1b[1;{}B", m)),
        "HOME" => Some(format!("\x1b[1;{}H", m)),
        "END" => Some(format!("\x1b[1;{}F", m)),
        "INSERT" | "IC" => Some(format!("\x1b[2;{}~", m)),
        "DELETE" | "DC" => Some(format!("\x1b[3;{}~", m)),
        "PAGEUP" | "PPAGE" => Some(format!("\x1b[5;{}~", m)),
        "PAGEDOWN" | "NPAGE" => Some(format!("\x1b[6;{}~", m)),
        s if s.starts_with('F') && s.len() >= 2 => {
            if let Ok(n) = s[1..].parse::<u8>() {
                let seq = encode_fkey(n, m);
                if seq.is_empty() { None } else { Some(String::from_utf8_lossy(&seq).into_owned()) }
            } else { None }
        }
        _ => None,
    }
}

fn encode_fkey(n: u8, m: u8) -> Vec<u8> {
    // F1-F4 use SS3 when unmodified, CSI with modifier when modified.
    let (prefix, num) = match n {
        1 => if m > 1 { ("", Some((11, 'P'))) } else { return b"\x1bOP".to_vec() },
        2 => if m > 1 { ("", Some((12, 'Q'))) } else { return b"\x1bOQ".to_vec() },
        3 => if m > 1 { ("", Some((13, 'R'))) } else { return b"\x1bOR".to_vec() },
        4 => if m > 1 { ("", Some((14, 'S'))) } else { return b"\x1bOS".to_vec() },
        5 => ("", Some((15, '~'))),
        6 => ("", Some((17, '~'))),
        7 => ("", Some((18, '~'))),
        8 => ("", Some((19, '~'))),
        9 => ("", Some((20, '~'))),
        10 => ("", Some((21, '~'))),
        11 => ("", Some((23, '~'))),
        12 => ("", Some((24, '~'))),
        _ => return Vec::new(),
    };
    let _ = prefix;
    if let Some((code, suffix)) = num {
        if suffix == '~' {
            if m > 1 { format!("\x1b[{};{}~", code, m).into_bytes() }
            else { format!("\x1b[{}~", code).into_bytes() }
        } else {
            // F1-F4 modified: \x1b[1;{mod}P/Q/R/S
            format!("\x1b[1;{}{}", m, suffix).into_bytes()
        }
    } else {
        Vec::new()
    }
}

pub fn ctrl_char_send_keys_byte(c: char) -> Option<u8> {
    if !c.is_ascii() { return None; }
    let b = c as u8;
    // tmux input-keys.c standard_map: special punctuation/digit remaps.
    // Pairs: input char -> output byte. Some remaps are to printable ASCII
    // (e.g. C-! -> '1'); others to control bytes (e.g. C-/ -> 0x1f).
    let remap: &[(u8, u8)] = &[
        (b'1', b'1'), (b'!', b'1'),
        (b'9', b'9'), (b'(', b'9'),
        (b'0', b'0'), (b')', b'0'),
        (b'=', b'='), (b'+', b'+'),
        (b';', b';'), (b':', b';'),
        (b'\'', b'\''), (b'"', b'\''),
        (b',', b','), (b'<', b','),
        (b'.', b'.'), (b'>', b'.'),
        (b'/', 0x1f), (b'-', 0x1f),
        (b'8', 0x7f), (b'?', 0x7f),
        (b' ', 0x00), (b'2', 0x00),
    ];
    if let Some(&(_, v)) = remap.iter().find(|(k, _)| *k == b) {
        return Some(v);
    }
    // Digits 3-7 map to C0 codes 0x1b-0x1f.
    if (b'3'..=b'7').contains(&b) {
        return Some(b - 0x18);
    }
    // Standard Ctrl+letter/punct range '@'..'~' -> mask with 0x1f.
    if (b'@'..=b'~').contains(&b) {
        return Some(b.to_ascii_lowercase() & 0x1f);
    }
    None
}

pub(crate) fn win32_input_key_seq(vk: u16, scan: u16, uchar: u16, ctrl_state: u32) -> String {
    format!(
        "\x1b[{};{};{};1;{};1_\x1b[{};{};{};0;{};1_",
        vk, scan, uchar, ctrl_state,
        vk, scan, uchar, ctrl_state,
    )
}

pub(crate) fn named_key_record(seq: &[u8]) -> Option<(u16, u16, u32)> {
    fn cursor_vk(c: u8) -> Option<u16> {
        Some(match c {
            b'A' => 0x26, // VK_UP
            b'B' => 0x28, // VK_DOWN
            b'C' => 0x27, // VK_RIGHT
            b'D' => 0x25, // VK_LEFT
            b'H' => 0x24, // VK_HOME
            b'F' => 0x23, // VK_END
            _ => return None,
        })
    }
    fn pf_vk(c: u8) -> Option<u16> {
        Some(match c {
            b'P' => 0x70, b'Q' => 0x71, b'R' => 0x72, b'S' => 0x73, // VK_F1..VK_F4
            _ => return None,
        })
    }
    fn tilde_vk(n: u32) -> Option<(u16, bool)> {
        Some(match n {
            2 => (0x2D, true),  // VK_INSERT
            3 => (0x2E, true),  // VK_DELETE
            5 => (0x21, true),  // VK_PRIOR
            6 => (0x22, true),  // VK_NEXT
            15 => (0x74, false), 17 => (0x75, false), 18 => (0x76, false),
            19 => (0x77, false), 20 => (0x78, false), 21 => (0x79, false),
            23 => (0x7A, false), 24 => (0x7B, false), // VK_F5..VK_F12
            _ => return None,
        })
    }
    fn mods(m: u32) -> Option<u32> {
        if !(2..=8).contains(&m) {
            return None;
        }
        let b = m - 1;
        Some(
            if b & 1 != 0 { SHIFT_PRESSED } else { 0 }
                | if b & 2 != 0 { LEFT_ALT_PRESSED } else { 0 }
                | if b & 4 != 0 { LEFT_CTRL_PRESSED } else { 0 },
        )
    }
    fn num(s: &[u8]) -> Option<u32> {
        if s.is_empty() || s.len() > 3 || !s.iter().all(u8::is_ascii_digit) {
            return None;
        }
        std::str::from_utf8(s).ok()?.parse().ok()
    }

    if seq.len() < 3 || seq[0] != 0x1b {
        return None;
    }
    let last = *seq.last()?;
    match seq[1] {
        b'O' if seq.len() == 3 => {
            if let Some(vk) = cursor_vk(last) {
                return Some((vk, 0, ENHANCED_KEY));
            }
            pf_vk(last).map(|vk| (vk, 0, 0))
        }
        b'[' => {
            let params = &seq[2..seq.len() - 1];
            if params.is_empty() {
                if last == b'Z' {
                    return Some((0x09, 0x09, SHIFT_PRESSED)); // VK_TAB, Shift+Tab
                }
                return cursor_vk(last).map(|vk| (vk, 0, ENHANCED_KEY));
            }
            let mut it = params.splitn(2, |&b| b == b';');
            let first = num(it.next()?)?;
            let modifier = match it.next() {
                Some(m) => Some(mods(num(m)?)?),
                None => None,
            };
            if last == b'~' {
                let (vk, enhanced) = tilde_vk(first)?;
                let cs = modifier.unwrap_or(0) | if enhanced { ENHANCED_KEY } else { 0 };
                return Some((vk, 0, cs));
            }
            // `CSI 1;m x` only: an unmodified key never carries the `1;`.
            if first != 1 {
                return None;
            }
            let m = modifier?;
            if let Some(vk) = cursor_vk(last) {
                return Some((vk, 0, m | ENHANCED_KEY));
            }
            pf_vk(last).map(|vk| (vk, 0, m))
        }
        _ => None,
    }
}

fn write_named_key_as_record(p: &mut crate::types::Pane, bytes: &[u8]) -> bool {
    use std::io::Write as _;
    let Some((vk, uchar, ctrl_state)) = named_key_record(bytes) else { return false };
    if !crate::window_ops::pane_reads_vt_bytes(p) {
        return false;
    }
    let scan = crate::platform::mouse_inject::vk_to_scan(vk);
    let seq = win32_input_key_seq(vk, scan, uchar, ctrl_state);
    let _ = p.writer.write_all(seq.as_bytes());
    let _ = p.writer.flush();
    p.win32_input_latched = true;
    crate::debug_log::input_log(
        "named-key-record",
        &format!("#729 {:?} as win32 record vk=0x{:02X} cs=0x{:X} pid={:?}",
            String::from_utf8_lossy(bytes), vk, ctrl_state, p.child_pid),
    );
    true
}

pub(crate) fn write_pane_input(p: &mut crate::types::Pane, bytes: &[u8]) {
    use std::io::Write as _;
    #[cfg(windows)]
    {
        if write_named_key_as_record(p, bytes) {
            return;
        }
        if bytes == b"\x1b" && p.win32_input_latched {
            const VK_ESCAPE: u16 = 0x1B;
            let scan = crate::platform::mouse_inject::vk_to_scan(VK_ESCAPE);
            let seq = win32_input_key_seq(VK_ESCAPE, scan, VK_ESCAPE, 0);
            let _ = p.writer.write_all(seq.as_bytes());
            let _ = p.writer.flush();
            return;
        }
    }
    let _ = p.writer.write_all(bytes);
    let _ = p.writer.flush();
}

    pub fn is_shell_exe(name: &str) -> bool {
        let stem = name.strip_suffix(".exe").unwrap_or(name);
        matches!(stem,
            "pwsh" | "powershell" | "cmd" | "command"
            | "bash" | "sh" | "dash" | "zsh" | "fish"
            | "ksh" | "tcsh" | "csh" | "nu" | "elvish" | "xonsh" | "busybox"
        )
    }

    fn is_system_exe(name: &str) -> bool {
        matches!(name,
            "conhost.exe" | "csrss.exe" | "dwm.exe" | "services.exe"
            | "svchost.exe" | "wininit.exe" | "winlogon.exe"
            | "openconsole.exe" | "runtimebroker.exe"
        )
    }

    pub fn broadcast_can_reach_foreground(
        root_pid: u32,
        foreground_leaf: Option<u32>,
        console_pids: &[u32],
    ) -> bool {
        match foreground_leaf {
            None => true,
            Some(leaf) => leaf == root_pid || console_pids.contains(&leaf),
        }
    }

pub(crate) mod proc_tree {
    /// A row of a process table: what a walk needs from it.
    pub(crate) trait ProcRow {
        fn pid(&self) -> u32;
        fn ppid(&self) -> u32;
    }

    /// The kill path's table: `(pid, ppid)`.
    impl ProcRow for (u32, u32) {
        fn pid(&self) -> u32 { self.0 }
        fn ppid(&self) -> u32 { self.1 }
    }

    /// The process_info table: `(pid, ppid, lowercased exe name)`.
    impl ProcRow for (u32, u32, String) {
        fn pid(&self) -> u32 { self.0 }
        fn ppid(&self) -> u32 { self.1 }
    }

    /// Creation time (FILETIME ticks) of a pid, `None` when it cannot be read.
    pub(crate) type CreationOf<'a> = &'a mut dyn FnMut(u32) -> Option<u64>;

    /// A parent to child edge in a Toolhelp snapshot is only trustworthy if
    /// the child was created at or after the parent (see the module doc).
    /// Equal stamps are accepted: process creation times are taken from the
    /// system clock at tick granularity, so a shell and the command it starts
    /// at once routinely share one.  An unknown time on either side is NOT
    /// genuine: a process psmux cannot query is never walked into.  Every pane
    /// descendant runs under the server's own token in the server's own
    /// session, where `PROCESS_QUERY_LIMITED_INFORMATION` succeeds (elevated
    /// same session targets included, measured for #650), so "unknown" in a
    /// pane walk means the process has already exited or is not the pane's.
    pub(crate) fn edge_is_genuine(parent_creation: Option<u64>, child_creation: Option<u64>) -> bool {
        match (parent_creation, child_creation) {
            (Some(parent), Some(child)) => child >= parent,
            _ => false,
        }
    }

    /// Bound on how deep a single chain walk goes.  With every edge validated
    /// a cycle needs equal creation stamps all the way round, but the bound
    /// costs nothing and keeps any table, however malformed, finite.
    pub(crate) const MAX_CHAIN: usize = 64;

    /// The highest pid child of `parent` that `keep` accepts AND whose edge is
    /// genuine.  Highest pid is psmux's long standing "most recently created"
    /// heuristic; candidates are tried in descending pid order and only until
    /// one validates, so a walk pays one creation lookup per level in the
    /// common case, not one per process on the machine.
    pub(crate) fn highest_genuine_child<'r, R: ProcRow>(
        rows: &'r [R],
        parent: u32,
        creation_of: CreationOf<'_>,
        keep: &dyn Fn(&R) -> bool,
    ) -> Option<&'r R> {
        let mut candidates: Vec<&R> = rows
            .iter()
            .filter(|r| r.ppid() == parent && r.pid() != parent && keep(r))
            .collect();
        if candidates.is_empty() {
            return None;
        }
        // An unqueryable parent has no genuine children (see edge_is_genuine);
        // bail before paying for any child lookups.
        let parent_created = creation_of(parent)?;
        candidates.sort_unstable_by_key(|r| std::cmp::Reverse(r.pid()));
        candidates
            .into_iter()
            .find(|r| edge_is_genuine(Some(parent_created), creation_of(r.pid())))
    }

    /// Follow [`highest_genuine_child`] from `root` down to the deepest
    /// descendant.  `None` when the root has no genuine child at all.
    pub(crate) fn deepest_genuine_descendant<'r, R: ProcRow>(
        rows: &'r [R],
        root: u32,
        creation_of: CreationOf<'_>,
        keep: &dyn Fn(&R) -> bool,
    ) -> Option<&'r R> {
        let mut cur = root;
        let mut leaf = None;
        for _ in 0..MAX_CHAIN {
            match highest_genuine_child(rows, cur, &mut *creation_of, keep) {
                Some(r) => {
                    cur = r.pid();
                    leaf = Some(r);
                }
                None => break,
            }
        }
        leaf
    }

    /// Breadth first walk of `root`'s genuine descendants.  `visit` sees each
    /// accepted row as it is discovered and returns `true` to stop the walk.
    /// Returns the pids discovered, in discovery order.
    pub(crate) fn genuine_descendants<R: ProcRow>(
        rows: &[R],
        root: u32,
        creation_of: CreationOf<'_>,
        visit: &mut dyn FnMut(&R) -> bool,
    ) -> Vec<u32> {
        let mut descendants = Vec::new();
        let mut queue: Vec<u32> = vec![root];
        let mut head = 0;
        while head < queue.len() {
            let parent = queue[head];
            head += 1;
            for r in rows {
                let pid = r.pid();
                if r.ppid() == parent && pid != root && !queue.contains(&pid)
                    && edge_is_genuine(creation_of(parent), creation_of(pid))
                {
                    queue.push(pid);
                    descendants.push(pid);
                    if visit(r) {
                        return descendants;
                    }
                }
            }
        }
        descendants
    }

    /// Is `pid` a genuine descendant of `root`?  Walks UP from `pid`, so the
    /// cost is the depth of `pid`, and every step validates the edge it climbs.
    /// `pid == root` is not answered here (a pid is not its own descendant).
    pub(crate) fn is_genuine_descendant<R: ProcRow>(
        rows: &[R],
        root: u32,
        pid: u32,
        creation_of: CreationOf<'_>,
    ) -> bool {
        let mut cur = pid;
        for _ in 0..MAX_CHAIN {
            let Some(row) = rows.iter().find(|r| r.pid() == cur) else {
                return false;
            };
            let ppid = row.ppid();
            if ppid == 0 || ppid == cur {
                return false;
            }
            if !edge_is_genuine(creation_of(ppid), creation_of(cur)) {
                return false;
            }
            if ppid == root {
                return true;
            }
            cur = ppid;
        }
        false
    }
}
// Host-only API doubles for exact write_pane_input/write_named_key_as_record.
// No signal router, console API, ConPTY, process, or global mode is executed.
mod types {
    pub struct Pane {
        pub writer: std::io::Cursor<Vec<u8>>,
        pub win32_input_latched: bool,
        pub child_pid: Option<u32>,
        pub vti: bool,
    }
}
mod window_ops {
    pub fn pane_reads_vt_bytes(p: &mut crate::types::Pane) -> bool { p.vti }
}
mod platform {
    pub mod mouse_inject {
        // Scan code 15 is a synthetic Tab reference, not an OS query result.
        pub fn vk_to_scan(vk: u16) -> u16 { if vk == 9 { 15 } else { 0 } }
    }
}
mod debug_log {
    pub fn input_log(_: &str, _: &str) {}
}
fn pane(vti: bool, latched: bool) -> types::Pane {
    types::Pane { writer: std::io::Cursor::new(Vec::new()), win32_input_latched: latched,
                  child_pid: Some(100), vti }
}
fn hex(bytes: &[u8]) -> String {
    bytes.iter().map(|b| format!("{b:02x}")).collect()
}

// Synthetic tests exercise the exact extracted functions, never a Windows API.
#[test]
fn modified_tab_is_not_recognized_as_a_native_key_record() {
    let bytes = parse_modified_special_key("S-Tab").unwrap();
    assert_eq!(bytes.as_bytes(), b"\x1b[9;2~");
    assert_eq!(named_key_record(bytes.as_bytes()), None);
    println!("S-Tab bytes={:02x?}; named_key_record=None", bytes.as_bytes());
}
#[test]
fn backtab_has_a_native_tab_shift_record() {
    assert_eq!(named_key_record(b"\x1b[Z"), Some((9, 9, SHIFT_PRESSED)));
    println!("BTab bytes=1b 5b 5a; record=(VK_TAB=9, UChar=9, Shift=16)");
}
#[test]
fn ctrl_c_raw_byte_has_no_named_key_conversion() {
    assert_eq!(ctrl_char_send_keys_byte('c'), Some(3));
    assert_eq!(named_key_record(b"\x03"), None);
    println!("C-c byte=03; named_key_record=None; native signal routing is not executed");
}
#[test]
fn modified_left_keeps_control_in_the_native_record() {
    let bytes = parse_modified_special_key("C-Left").unwrap();
    assert_eq!(bytes.as_bytes(), b"\x1b[1;5D");
    assert_eq!(named_key_record(bytes.as_bytes()), Some((0x25, 0, LEFT_CTRL_PRESSED | ENHANCED_KEY)));
    println!("C-Left record=(VK_LEFT=37, UChar=0, Ctrl|Enhanced=264)");
}
#[test]
fn windows_shift_and_alt_enter_share_the_same_convention() {
    let shift = parse_modified_special_key("S-Enter").unwrap();
    let alt = parse_modified_special_key("M-Enter").unwrap();
    assert_eq!(shift.as_bytes(), b"\x1b\r");
    assert_eq!(shift, alt);
    println!("S-Enter and M-Enter bytes=1b 0d; this encoding cannot distinguish them");
}
#[test]
fn generic_ctrl_selector_on_shifted_letter_selects_s() {
    let key = "C-S-c";
    assert_eq!(parse_modified_special_key(key), None);
    // server/mod.rs:4444 selects key.chars().nth(2) in its generic C- arm.
    // This repeats only that selector, not the whole server dispatch loop.
    let selected = key.chars().nth(2).unwrap();
    assert_eq!(selected, 'S');
    assert_eq!(ctrl_char_send_keys_byte(selected), Some(0x13));
    println!("C-S-c generic selector=S; Ctrl byte=13 (Ctrl+S), not 03");
}
#[test]
fn ctrl_router_classification_and_reachability_are_conditional() {
    assert!(is_shell_exe("pwsh.exe"));
    assert!(!is_shell_exe("custom-agent.exe"));
    assert!(!broadcast_can_reach_foreground(10, Some(30), &[10, 20]));
    assert!(broadcast_can_reach_foreground(10, None, &[10, 20]));
    println!("shell classification and console membership can select different Ctrl+C routes");
}
#[test]
fn explicit_win32_ctrl_c_record_keeps_vk_and_modifier_fields() {
    let record = win32_input_key_seq(67, 46, 3, LEFT_CTRL_PRESSED);
    assert_eq!(record, "\x1b[67;46;3;1;8;1_\x1b[67;46;3;0;8;1_");
    println!("reference Ctrl+C records keep VK_C=67, UChar=3, Ctrl=8; parsing by ConPTY is not executed");
}

#[test]
fn fixed_dispatch_and_pane_writes_preserve_backtab_and_plain_tab() {
    assert_eq!(SENDKEYS_BTAB.as_bytes(), b"\x1b[Z");
    assert_eq!(SENDKEYS_TAB.as_bytes(), b"\t");
    for (name, bytes) in [("BTab", SENDKEYS_BTAB), ("Tab", SENDKEYS_TAB)] {
        let mut native = pane(false, false);
        let mut vt = pane(true, false);
        write_pane_input(&mut native, bytes.as_bytes());
        write_pane_input(&mut vt, bytes.as_bytes());
        assert_eq!(native.writer.get_ref(), bytes.as_bytes());
        if name == "BTab" {
            assert_eq!(vt.writer.get_ref(), win32_input_key_seq(9, 15, 9, SHIFT_PRESSED).as_bytes());
            assert!(vt.win32_input_latched);
        } else {
            assert_eq!(vt.writer.get_ref(), b"\t");
            assert!(!vt.win32_input_latched);
        }
        println!("KEY_ENCODING {} {} {}", name, hex(native.writer.get_ref()), hex(vt.writer.get_ref()));
    }
}
#[test]
fn ctrl_c_remains_one_raw_byte_after_pane_writer_in_each_mode() {
    for vti in [false, true] {
        for latched in [false, true] {
            let mut p = pane(vti, latched);
            write_pane_input(&mut p, &[ctrl_char_send_keys_byte('c').unwrap()]);
            assert_eq!(p.writer.get_ref(), b"\x03");
            println!("Ctrl+C pane boundary vti={vti} latched={latched}: exactly 03; signal router/API not executed");
        }
    }
    println!("KEY_ENCODING C-c 03 03");
}
fn leaf<'a>(rows: &'a [(u32, u32, String)], times: &[(u32, Option<u64>)]) -> Option<&'a (u32, u32, String)> {
    proc_tree::deepest_genuine_descendant(rows, 100, &mut |p| times.iter().find(|r| r.0 == p).and_then(|r| r.1),
                                         &|r| !is_system_exe(&r.2))
}
#[test]
fn nested_shell_wrappers_resolve_to_non_shell_agent() {
    let rows = vec![(100, 1, "powershell.exe".into()), (200, 100, "cmd.exe".into()),
                    (300, 200, "node.exe".into())];
    let result = leaf(&rows, &[(100,Some(10)),(200,Some(20)),(300,Some(30))]).unwrap();
    assert_eq!(result.0, 300);
    assert!(!is_shell_exe(&result.2));
    println!("synthetic powershell -> cmd -> node: leaf=300 non-shell; root shell is not automatically foreground");
}
#[test]
fn highest_pid_sibling_can_replace_actual_agent_in_attribution() {
    let rows = vec![(100, 1, "powershell.exe".into()), (200, 100, "custom-agent.exe".into()),
                    (900, 100, "pwsh.exe".into())];
    // The Agent is newer, but psmux orders siblings by PID, not creation time.
    let result = leaf(&rows, &[(100,Some(10)),(200,Some(50)),(900,Some(20))]).unwrap();
    assert_eq!(result.0, 900);
    assert!(is_shell_exe(&result.2));
    println!("synthetic stable sibling tree: highest PID shell wins over newer Agent; this is not an observed Windows tree");
}
#[test]
fn unknown_creation_rejects_agent_edge_instead_of_trusting_pid() {
    let rows = vec![(100, 1, "powershell.exe".into()), (200, 100, "custom-agent.exe".into())];
    assert!(leaf(&rows, &[(100,Some(10)),(200,None)]).is_none());
    println!("synthetic unreadable child creation time: no descendant; caller's root fallback may classify shell");
}
#[test]
fn pid_reuse_does_not_adopt_older_unrelated_agent() {
    let rows = vec![(100, 1, "powershell.exe".into()), (200, 100, "unrelated-agent.exe".into())];
    assert!(leaf(&rows, &[(100,Some(50)),(200,Some(10))]).is_none());
    assert!(!broadcast_can_reach_foreground(100, Some(300), &[100,200]));
    println!("synthetic PID reuse rejected and absent console leaf cannot receive this broadcast");
}
