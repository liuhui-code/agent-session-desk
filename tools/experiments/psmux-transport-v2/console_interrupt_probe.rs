#![allow(dead_code, non_snake_case, unused_unsafe, unused_assignments)]
use std::ffi::c_void;
use std::sync::Mutex;
#[derive(Clone, Debug, PartialEq, Eq)]
struct Config {
    mode: u32,
    shell: bool,
    flags: u32,
    attach: bool,
    open: bool,
    query: bool,
    generated: i32,
    sets: Vec<i32>,
    handlers: Vec<i32>,
    detach: i32,
}
impl Default for Config {
    fn default() -> Self {
        Self {
            mode: 0,
            shell: false,
            flags: 0,
            attach: true,
            open: true,
            query: true,
            generated: 1,
            sets: vec![1, 1],
            handlers: vec![1, 1],
            detach: 1,
        }
    }
}
#[derive(Clone, Debug, PartialEq, Eq, Default)]
struct Trace {
    generated: u32,
    groups: Vec<u32>,
    modes: Vec<u32>,
    handlers: Vec<i32>,
    detaches: u32,
}
static CONFIG: Mutex<Option<Config>> = Mutex::new(None);
static TRACE: Mutex<Option<Trace>> = Mutex::new(None);
fn reset(c: Config) {
    *CONFIG.lock().unwrap() = Some(c);
    *TRACE.lock().unwrap() = Some(Trace::default());
}
fn trace() -> Trace {
    TRACE.lock().unwrap().as_ref().unwrap().clone()
}
fn cfg() -> Config {
    CONFIG.lock().unwrap().as_ref().unwrap().clone()
}
fn flag(n: u32) -> bool {
    cfg().flags & n != 0
}
mod portable_pty {
    static LOCK: std::sync::Mutex<()> = std::sync::Mutex::new(());
    pub fn console_state_lock() -> std::sync::MutexGuard<'static, ()> {
        LOCK.lock().unwrap()
    }
}
mod platform {
    pub mod process_info {
        pub const BRIDGE_BOOT_WINDOW: std::time::Duration = std::time::Duration::from_secs(3);
        pub fn foreground_is_shell(_: u32) -> Option<bool> {
            Some(crate::cfg().shell)
        }
        pub fn foreground_leaf_pid(_: u32) -> Option<u32> {
            Some(17)
        }
        pub fn foreground_is_vt_bridge(_: u32) -> bool {
            crate::flag(1)
        }
        pub fn has_vt_bridge_descendant(_: u32) -> bool {
            crate::flag(2)
        }
        pub fn foreground_fell_back_to_root(_: u32) -> bool {
            crate::flag(4)
        }
        pub fn recently_started_vt_bridge(
            _: std::time::Duration,
        ) -> Option<(u32, std::time::Duration)> {
            if crate::flag(4) {
                Some((17, std::time::Duration::from_millis(1)))
            } else {
                None
            }
        }
        pub fn classify_console_member(_: u32) -> String {
            String::from("public-fixture")
        }
        pub fn console_broadcast_hits_bridge(_: &[u32]) -> bool {
            crate::flag(8)
        }
        pub fn console_has_plain_native_app(_: &[u32]) -> bool {
            crate::flag(16)
        }
        pub fn broadcast_can_reach_foreground(_: u32, _: Option<u32>, _: &[u32]) -> bool {
            !crate::flag(32)
        }
    }
}
mod delivery_ledger {
    pub struct Reporter;
}
mod native_key {
    pub enum Admission {
        Unsupported,
        Refused,
    }
}
mod pane {
    pub trait PaneInputSink {
        fn queue_interrupt(&mut self, _: u32) -> Result<(), crate::native_key::Admission>;
    }
}
const GENERIC_READ: u32 = 1;
const GENERIC_WRITE: u32 = 2;
const FILE_SHARE_READ: u32 = 1;
const FILE_SHARE_WRITE: u32 = 2;
const OPEN_EXISTING: u32 = 3;
const INVALID_HANDLE: isize = -1;
fn debug_log(_: &str) {}
fn GetConsoleWindow() -> isize {
    0
}
fn free_and_attach(_: u32, _: &str) -> bool {
    cfg().attach
}
fn reattach_parent_console() {}
fn FreeConsole() -> i32 {
    TRACE.lock().unwrap().as_mut().unwrap().detaches += 1;
    cfg().detach
}
fn CloseHandle(_: isize) -> i32 {
    1
}
fn GetLastError() -> u32 {
    0
}
fn CreateFileW(_: *const u16, _: u32, _: u32, _: *const (), _: u32, _: u32, _: *const ()) -> isize {
    if cfg().open {
        1
    } else {
        INVALID_HANDLE
    }
}
unsafe fn GetConsoleMode(_: *mut c_void, m: *mut u32) -> i32 {
    let c = cfg();
    if c.query {
        *m = c.mode;
        1
    } else {
        0
    }
}
unsafe fn GetConsoleProcessList(p: *mut u32, _: u32) -> u32 {
    *p = 17;
    1
}
fn SetConsoleMode(_: *mut c_void, m: u32) -> i32 {
    TRACE.lock().unwrap().as_mut().unwrap().modes.push(m);
    let mut lock = CONFIG.lock().unwrap();
    let c = lock.as_mut().unwrap();
    let result = c.sets.remove(0);
    if result != 0 {
        c.mode = m;
    }
    result
}
fn SetConsoleCtrlHandler(_: Option<unsafe extern "system" fn(u32) -> i32>, add: i32) -> i32 {
    TRACE.lock().unwrap().as_mut().unwrap().handlers.push(add);
    CONFIG.lock().unwrap().as_mut().unwrap().handlers.remove(0)
}
fn GenerateConsoleCtrlEvent(event: u32, group: u32) -> i32 {
    assert_eq!(event, 0);
    let mut t = TRACE.lock().unwrap();
    let t = t.as_mut().unwrap();
    t.generated += 1;
    t.groups.push(group);
    cfg().generated
}

// CHECK_ROUTER_TESTS
#[test]
fn raw_tui_is_byte_only_and_raw_shell_restores_mode_after_one_router_call() {
    reset(Config::default());
    let r = observe_ctrl_c(17);
    assert!(r.may_write_etx());
    assert!(!r.legacy());
    assert_eq!(trace().generated, 0);
    assert!(trace().modes.is_empty());
    assert!(trace().handlers.is_empty());
    reset(Config {
        shell: true,
        ..Config::default()
    });
    let r = observe_ctrl_c(17);
    assert!(r.may_write_etx());
    assert!(r.legacy());
    assert_eq!(trace().generated, 1);
    assert_eq!(trace().groups, vec![0]);
    assert_eq!(trace().modes, vec![1, 0]);
    assert_eq!(trace().handlers, vec![1, 0]);
    assert_eq!(cfg().mode, 0);
}
#[test]
fn cooked_shell_keeps_mode_and_runs_no_second_signal() {
    reset(Config {
        shell: true,
        mode: 1,
        ..Config::default()
    });
    assert!(observe_ctrl_c(17).may_write_etx());
    assert_eq!(trace().generated, 1);
    assert!(trace().modes.is_empty());
    assert_eq!(cfg().mode, 1);
}
#[test]
fn bridge_and_private_console_guards_remain_byte_only() {
    for flags in [1, 2, 4, 8, 8 | 16, 32] {
        reset(Config {
            flags,
            mode: if flags == 32 { 0 } else { 1 },
            ..Config::default()
        });
        assert!(observe_ctrl_c(17).may_write_etx());
        assert_eq!(trace().generated, 0);
        assert!(trace().handlers.is_empty());
        assert_eq!(
            trace().modes,
            if flags == 8 | 16 || flags == 32 {
                vec![]
            } else {
                vec![0]
            }
        );
    }
}
#[test]
fn uncertain_preparation_signal_and_restore_do_not_authorize_an_etx() {
    for (c, calls) in [
        (
            Config {
                shell: true,
                generated: 0,
                ..Config::default()
            },
            1,
        ),
        (
            Config {
                shell: true,
                handlers: vec![0, 1],
                ..Config::default()
            },
            0,
        ),
        (
            Config {
                shell: true,
                sets: vec![0, 1],
                ..Config::default()
            },
            0,
        ),
        (
            Config {
                shell: true,
                sets: vec![1, 0],
                ..Config::default()
            },
            1,
        ),
        (
            Config {
                shell: true,
                handlers: vec![1, 0],
                ..Config::default()
            },
            1,
        ),
        (
            Config {
                shell: true,
                query: false,
                ..Config::default()
            },
            0,
        ),
        (
            Config {
                shell: true,
                open: false,
                ..Config::default()
            },
            0,
        ),
        (
            Config {
                shell: true,
                attach: false,
                ..Config::default()
            },
            0,
        ),
        (
            Config {
                flags: 1,
                sets: vec![0],
                mode: 1,
                ..Config::default()
            },
            0,
        ),
        (
            Config {
                flags: 8,
                query: false,
                ..Config::default()
            },
            0,
        ),
    ] {
        reset(c);
        assert!(!observe_ctrl_c(17).may_write_etx());
        assert_eq!(trace().generated, calls);
    }
    reset(Config {
        shell: true,
        detach: 0,
        ..Config::default()
    });
    assert!(!observe_ctrl_c(17).may_write_etx());
    assert_eq!(trace().generated, 1);
    assert_eq!(trace().handlers, vec![1]);
}
#[test]
fn legacy_wrappers_keep_original_calls_and_boolean_even_on_failures() {
    for c in [
        Config::default(),
        Config {
            shell: true,
            ..Config::default()
        },
        Config {
            shell: true,
            generated: 0,
            ..Config::default()
        },
        Config {
            shell: true,
            sets: vec![0, 1],
            ..Config::default()
        },
        Config {
            shell: true,
            sets: vec![1, 0],
            ..Config::default()
        },
        Config {
            shell: true,
            handlers: vec![0, 1],
            ..Config::default()
        },
        Config {
            shell: true,
            detach: 0,
            ..Config::default()
        },
        Config {
            flags: 1,
            sets: vec![0],
            mode: 1,
            ..Config::default()
        },
        Config {
            shell: true,
            query: false,
            ..Config::default()
        },
        Config {
            shell: true,
            open: false,
            ..Config::default()
        },
        Config {
            shell: true,
            attach: false,
            ..Config::default()
        },
    ] {
        reset(c.clone());
        let original = baseline::send_ctrl_c_event(17, false);
        let original_trace = trace();
        let original_cfg = cfg();
        reset(c);
        assert_eq!(send_ctrl_c_event(17, false), original);
        assert_eq!(trace(), original_trace);
        assert_eq!(cfg(), original_cfg);
    }
}
