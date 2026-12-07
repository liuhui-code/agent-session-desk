use super::*;
use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicIsize, AtomicUsize, Ordering};

#[path = "format_allocation_probe.rs"]
pub(crate) mod allocation_probe;

struct CountAlloc;
static ALLOCS: AtomicUsize = AtomicUsize::new(0);
static LIVE: AtomicIsize = AtomicIsize::new(0);
unsafe impl GlobalAlloc for CountAlloc {
    unsafe fn alloc(&self, l: Layout) -> *mut u8 {
        allocation_probe::observe(l.size());
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        let p = unsafe { System.alloc(l) };
        if !p.is_null() {
            LIVE.fetch_add(l.size() as isize, Ordering::Relaxed);
        }
        p
    }
    unsafe fn dealloc(&self, p: *mut u8, l: Layout) {
        LIVE.fetch_sub(l.size() as isize, Ordering::Relaxed);
        unsafe { System.dealloc(p, l) }
    }
    unsafe fn realloc(&self, p: *mut u8, l: Layout, n: usize) -> *mut u8 {
        allocation_probe::observe(n);
        ALLOCS.fetch_add(1, Ordering::Relaxed);
        let next = unsafe { System.realloc(p, l, n) };
        if !next.is_null() {
            LIVE.fetch_add(n as isize - l.size() as isize, Ordering::Relaxed);
        }
        next
    }
}
#[global_allocator]
static ALLOCATOR: CountAlloc = CountAlloc;

#[test]
fn depth_is_bounded_even_for_syntactically_valid_nested_objects() {
    let data = format!("{}0{}", "{\"x\":".repeat(17), "}".repeat(17));
    let error = inspect(Kind::View, data.as_bytes()).unwrap_err();
    assert_eq!(error.reason, "depth-limit");
}

#[test]
fn scan_counts_unicode_without_any_decoded_string_or_dom_allocation() {
    let data = br#"{"rows_v2":[{"runs":[{"text":"\u4E2De\u0301\uD83D\uDE42","width":4,"link":"file:///owned/a.md"}]}]}"#;
    let before = ALLOCS.load(Ordering::Relaxed);
    let result = inspect(Kind::View, data);
    let allocations = ALLOCS.load(Ordering::Relaxed) - before;
    let usage = result.unwrap();
    assert_eq!(allocations, 0);
    assert_eq!((usage.rows, usage.runs), (1, 1));
    assert!(usage.budget_bytes < MAX_BUDGET as u32);
}

#[test]
fn independent_decoded_utf8_and_budget_golden() {
    for data in [
        "{\"x\":\"é🙂é\"}".as_bytes(),
        br#"{"x":"\u00e9\uD83D\uDE42e\u0301"}"#,
    ] {
        let want = Usage {
            nodes: 2,
            objects: 1,
            fields: 1,
            strings: 1,
            decoded_bytes: 10,
            budget_bytes: 114,
            depth: 1,
            ..Usage::default()
        };
        assert_eq!(inspect(Kind::View, data).unwrap(), want);
    }
}

#[test]
fn small_object_expansion_is_rejected_without_building_the_objects() {
    let data = format!("{{\"x\":[{}]}}", "{},".repeat(160000).trim_end_matches(','));
    let before = ALLOCS.load(Ordering::Relaxed);
    let result = inspect(Kind::View, data.as_bytes());
    let allocations = ALLOCS.load(Ordering::Relaxed) - before;
    assert_eq!(allocations, 0);
    assert_eq!(result.unwrap_err().reason, "budget-limit");
}

#[test]
fn json_failure_releases_pending_view_and_seals_the_decoder() {
    use crate::wire_record::{write_record, Record, FIRST, LAST};
    let mut bytes = Vec::new();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::View,
            id: 1,
            flags: FIRST,
            offset: 0,
            total: 4,
            data: b"{\"".to_vec(),
        },
    )
    .unwrap();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::Input,
            id: 2,
            flags: FIRST,
            offset: 0,
            total: 4,
            data: b"{\"".to_vec(),
        },
    )
    .unwrap();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::Control,
            id: 3,
            flags: FIRST | LAST,
            offset: 0,
            total: 1,
            data: b"{".to_vec(),
        },
    )
    .unwrap();
    write_record(
        &mut bytes,
        &Record {
            kind: Kind::Control,
            id: 4,
            flags: FIRST | LAST,
            offset: 0,
            total: 2,
            data: b"{}".to_vec(),
        },
    )
    .unwrap();
    let mut input = std::io::Cursor::new(bytes);
    let mut decoder = JsonDecoder::default();
    let before = LIVE.load(Ordering::Relaxed);
    assert_eq!(decoder.next(&mut input).unwrap_err().reason, "invalid-json");
    assert_eq!(
        LIVE.load(Ordering::Relaxed),
        before,
        "failed JSON decoder retained an assembly allocation"
    );
    let position = input.position();
    assert_eq!(decoder.next(&mut input).unwrap_err().reason, "invalid-json");
    assert_eq!(input.position(), position);
}
