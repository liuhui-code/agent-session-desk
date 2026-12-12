use super::*;
use std::time::Duration;
#[test]
fn sequential_observations_reuse_one_job_workspace_without_enlarging_cap() {
    let budget = crate::format_budget::Scope::enter().unwrap();
    for _ in 0..4 {
        let _native = Scope::enter(Instant::now() + Duration::from_secs(1)).unwrap();
        assert_eq!(name(&[b'A' as u16, 0xd800]).unwrap(), "a�");
    }
    assert!(!active());
    assert_eq!(budget.finish("public".into()).unwrap(), "public");
}
#[test]
fn full_process_table_refuses_before_another_row_or_name_is_produced() {
    let budget = crate::format_budget::Scope::enter().unwrap();
    let _native = Scope::enter(Instant::now() + Duration::from_secs(1)).unwrap();
    let mut rows = Rows::new().unwrap();
    for pid in 0..ROWS { rows.push(pid as u32, 0, &[65; UNITS]).unwrap(); }
    let (value, largest) = crate::wire_json::allocation_probe::measure(|| rows.push(9999, 0, &[65; UNITS]));
    assert!(value.is_none()); assert_eq!(largest, 0);
    assert_eq!(rows.into_inner().len(), ROWS);
    assert_eq!(budget.finish(String::new()).unwrap_err().reason, "resource-limit");
}
#[test]
fn invalid_or_expanding_process_name_is_bounded_and_not_truncated() {
    let budget = crate::format_budget::Scope::enter().unwrap();
    let _native = Scope::enter(Instant::now() + Duration::from_secs(1)).unwrap();
    // U+0130 lowercases into i + combining dot, so byte/UTF16 counts differ.
    assert!(name(&[0x130; NAME]).is_none());
    assert_eq!(budget.finish(String::new()).unwrap_err().reason, "resource-limit");
}
#[test]
fn expired_native_scope_unwinds_without_retaining_a_thread_local_observer() {
    let budget = crate::format_budget::Scope::enter().unwrap();
    assert!(Scope::enter(Instant::now() - Duration::from_secs(1)).is_err());
    assert!(!active());
    assert_eq!(budget.finish(String::new()).unwrap_err().reason, "job-timeout");
}
#[test]
fn native_utf16_read_never_floor_allocates_an_odd_byte_count() {
    for bytes in [0, 1, 3, u16::MAX] { assert!(utf16_length(bytes).is_none()); }
    assert_eq!(utf16_length(2), Some(1));
    assert_eq!(utf16_length(65534), Some(32767));
}
#[test]
fn full_windows_entry_unicode_name_is_preserved_without_a_512_byte_assumption() {
    let budget = crate::format_budget::Scope::enter().unwrap();
    let _native = Scope::enter(Instant::now() + Duration::from_secs(1)).unwrap();
    let units = [0x754c; 260]; // Actual PROCESSENTRY32W field width.
    let value = name(&units).expect("valid multi-byte process name must fit");
    assert_eq!(value, "界".repeat(260));
    assert_eq!(budget.finish("public".into()).unwrap(), "public");
}

#[test]
fn pinned_lowercase_mapping_fits_three_utf8_bytes_per_utf16_unit() {
    // Exhaust the pinned Rust Unicode mapping, not only ASCII string width.
    for value in 0..=0x10ffff {
        if let Some(ch) = char::from_u32(value) {
            let bytes: usize = ch.to_lowercase().map(char::len_utf8).sum();
            assert!(bytes <= 3 * ch.len_utf16(), "scalar U+{:04X} exceeded the quote", value);
        }
    }
}

#[test]
fn process_names_preserve_whole_string_contextual_casing() {
    let budget = crate::format_budget::Scope::enter().unwrap();
    let _native = Scope::enter(Instant::now() + Duration::from_secs(1)).unwrap();
    let units: Vec<_> = "ΟΣ-1.EXE".encode_utf16().collect();
    let value = name(&units).unwrap();
    assert_eq!(value, "ος-1.exe");
    assert_eq!(value.capacity(), value.len());
    assert_eq!(budget.finish("public".into()).unwrap(), "public");
}
