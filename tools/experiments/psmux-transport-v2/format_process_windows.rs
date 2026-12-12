// ASD original MIT. Included in the fixed Windows process_info module.
// Reuse its genuine-edge selection, but never publish an owned query's table
// into the render cache or start a cache refresh from a format worker.
mod scoped_formats {
    use super::*;
    use std::cell::RefCell;
    thread_local! { static TABLE: RefCell<Option<ProcTable>> = const { RefCell::new(None) }; }
    pub(super) fn clear() { TABLE.with(|slot| slot.borrow_mut().take()); }
    struct Snapshot(isize);
    impl Drop for Snapshot { fn drop(&mut self) { unsafe { CloseHandle(self.0); } } }
    pub(super) fn table() -> Option<ProcTable> {
        if !crate::format_process::check() { return None; }
        if let Some(value) = TABLE.with(|slot| slot.borrow().clone()) { return Some(value); }
        let handle = unsafe { CreateToolhelp32Snapshot(TH32CS_SNAPPROCESS, 0) };
        if handle == INVALID_HANDLE || handle == 0 { return None; }
        let snap = Snapshot(handle);
        let mut rows = crate::format_process::Rows::new()?;
        let mut entry: PROCESSENTRY32W = unsafe { std::mem::zeroed() };
        entry.dw_size = std::mem::size_of::<PROCESSENTRY32W>() as u32;
        let mut more = unsafe { Process32FirstW(snap.0, &mut entry) } != 0;
        while more {
            if !crate::format_process::check() { return None; }
            let end = entry.sz_exe_file.iter().position(|v| *v == 0).unwrap_or(entry.sz_exe_file.len());
            rows.push(entry.th32_process_id, entry.th32_parent_process_id, &entry.sz_exe_file[..end])?;
            more = unsafe { Process32NextW(snap.0, &mut entry) } != 0;
        }
        if std::io::Error::last_os_error().raw_os_error() != Some(windows_sys::Win32::Foundation::ERROR_NO_MORE_FILES as i32) {
            crate::format_budget::fail(crate::format_task::error("native-observation")); return None;
        }
        let value = std::sync::Arc::new(ProcSnapshot::from(rows.into_inner()));
        TABLE.with(|slot| *slot.borrow_mut() = Some(value.clone()));
        Some(value)
    }
}
pub(crate) fn clear_format_snapshot() { scoped_formats::clear(); }
