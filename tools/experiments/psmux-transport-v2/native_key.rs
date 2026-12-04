// ASD original MIT. No host records invented; exact existing API results only.
#[derive(Clone, Copy)]
pub struct Attempt {
    pub called: bool,
    pub success: bool,
    pub records: u32,
}
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Decision {
    Complete,
    Empty,
    Uncertain,
}
impl Attempt {
    pub fn not_called() -> Self {
        Self {
            called: false,
            success: false,
            records: 0,
        }
    }
    pub fn legacy(self) -> bool {
        self.called && self.success && self.records >= 1
    }
    pub fn classify(self) -> Decision {
        if !self.called {
            return if !self.success && self.records == 0 {
                Decision::Empty
            } else {
                Decision::Uncertain
            };
        }
        if !self.success {
            return Decision::Uncertain;
        }
        match self.records {
            2 => Decision::Complete,
            0 => Decision::Empty,
            _ => Decision::Uncertain,
        }
    }
}

// A successful count advances the record slice. Never restart the pair, spin
// on zero, trust a count returned with failure, or issue more than two calls.
pub fn write_pair(mut write: impl FnMut(usize, u32) -> Attempt) -> Attempt {
    let mut used = 0;
    for _ in 0..2 {
        let result = write(used as usize, 2 - used);
        if !result.called || !result.success || result.records > 2 - used {
            return Attempt {
                called: true,
                success: false,
                records: used,
            };
        }
        used += result.records;
        if used == 2 || result.records == 0 {
            return Attempt {
                called: true,
                success: true,
                records: used,
            };
        }
    }
    Attempt {
        called: true,
        success: false,
        records: used,
    }
}

pub const MAX_FALLBACK: usize = 128;
#[derive(Clone, Copy)]
pub enum Key {
    Character(char),
    Enter,
}
pub struct Job {
    pub pid: u32,
    pub key: Key,
    pub ctrl: bool,
    pub alt: bool,
    pub shift: bool,
    fallback: [u8; MAX_FALLBACK],
    length: usize,
}
impl Job {
    pub fn new(
        pid: u32,
        key: Key,
        ctrl: bool,
        alt: bool,
        shift: bool,
        fallback: &[u8],
    ) -> Option<Self> {
        if fallback.len() > MAX_FALLBACK {
            return None;
        }
        let mut bytes = [0; MAX_FALLBACK];
        bytes[..fallback.len()].copy_from_slice(fallback);
        Some(Self {
            pid,
            key,
            ctrl,
            alt,
            shift,
            fallback: bytes,
            length: fallback.len(),
        })
    }
    pub fn fallback(&self) -> &[u8] {
        &self.fallback[..self.length]
    }
}
pub struct Queued {
    pub job: Job,
    pub receipt: crate::delivery_ledger::Reporter,
}
pub enum Admission {
    Unsupported,
    Refused,
}
// true means this path took responsibility, not that the API wrote input.
pub fn dispatch(
    writer: &mut dyn crate::pane::PaneInputSink,
    job: Job,
    direct: impl FnOnce() -> bool,
) -> bool {
    match writer.queue_native_key(job) {
        Ok(()) => true,
        Err(Admission::Unsupported) => direct(),
        Err(Admission::Refused) => true,
    }
}
#[cfg(test)]
#[path = "native_key_tests.rs"]
mod tests;
