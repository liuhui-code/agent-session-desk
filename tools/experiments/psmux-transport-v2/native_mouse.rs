// ASD original MIT. Finite original mouse calls; never synthesize a second route.
pub const MAX_SEQUENCE: usize = 32;
#[derive(Clone, Copy)]
pub struct Attempt {
    pub called: bool,
    pub success: bool,
    pub records: u32,
}
impl Attempt {
    pub fn not_called() -> Self {
        Self { called: false, success: false, records: 0 }
    }
    // The pinned legacy helper only interpreted the API's BOOL.
    pub fn legacy(self) -> bool { self.called && self.success }
    pub fn complete(self, expected: u32) -> bool {
        expected != 0 && self.called && self.success && self.records == expected
    }
}
pub enum Input {
    Record { col: i16, row: i16, buttons: u32, flags: u32 },
    Sequence { bytes: [u8; MAX_SEQUENCE], length: usize },
}
pub struct Job { pub pid: u32, pub input: Input }
impl Job {
    pub fn record(pid: u32, col: i16, row: i16, buttons: u32, flags: u32) -> Option<Self> {
        (pid != 0).then_some(Self { pid, input: Input::Record { col, row, buttons, flags } })
    }
    pub fn sequence(pid: u32, data: &[u8]) -> Option<Self> {
        if pid == 0 || data.len() > MAX_SEQUENCE || !data.starts_with(b"\x1b[<")
            || !matches!(data.last(), Some(b'M' | b'm')) { return None; }
        let text = std::str::from_utf8(&data[3..data.len()-1]).ok()?;
        let mut fields = text.split(';');
        let button = fields.next()?.parse::<u8>().ok()?;
        let col = fields.next()?.parse::<u16>().ok()?;
        let row = fields.next()?.parse::<u16>().ok()?;
        if fields.next().is_some() || col == 0 || row == 0 { return None; }
        let _ = button;
        let mut bytes = [0; MAX_SEQUENCE]; bytes[..data.len()].copy_from_slice(data);
        Some(Self { pid, input: Input::Sequence { bytes, length: data.len() } })
    }
    pub fn expected(&self) -> u32 {
        match &self.input { Input::Record { .. } => 1, Input::Sequence { length, .. } => *length as u32 }
    }
    pub fn sequence_bytes(&self) -> Option<&[u8]> {
        match &self.input { Input::Sequence { bytes, length } => Some(&bytes[..*length]), _ => None }
    }
}
#[cfg(test)]
#[path = "native_mouse_tests.rs"]
mod tests;

pub struct Queued {
    pub job: Job,
    pub receipt: crate::delivery_ledger::Reporter,
}
pub fn dispatch(writer: &mut dyn crate::pane::PaneInputSink, job: Job, direct: impl FnOnce() -> bool) -> bool {
    match writer.queue_native_mouse(job) {
        Ok(()) => true,
        Err(crate::native_key::Admission::Unsupported) => direct(),
        Err(crate::native_key::Admission::Refused) => false,
    }
}
