// ASD original MIT. One producer-owned encoded baseline, never PTY history.
use super::{Count, View};
use crate::capture_text::CaptureText;
use crate::transport_memory::SharedText;
use crate::wire_record::Error;

pub struct Index {
    pub rows: [(u32, u32); 200],
}
impl Default for Index {
    fn default() -> Self {
        Self {
            rows: [(0, 0); 200],
        }
    }
}
struct Baseline {
    text: SharedText,
    index: Index,
    epoch: u64,
    seq: u64,
    geometry: (u16, u16, bool, bool, u64),
}
#[derive(Default)]
pub struct State {
    current: Option<Baseline>,
}
fn bad(reason: &'static str) -> Error {
    Error::new("line-update", reason, 0, 0)
}
impl Index {
    fn row<'a>(&self, text: &'a str, i: usize) -> Result<&'a str, Error> {
        let (a, b) = self.rows[i];
        if a >= b {
            return Err(bad("row-index"));
        }
        text.get(a as usize..b as usize)
            .ok_or_else(|| bad("row-index"))
    }
}
impl State {
    pub fn clear(&mut self) {
        self.current = None;
    }
    pub fn choose(
        &mut self,
        view: &View<'_>,
        full: SharedText,
        index: Index,
        ack: u64,
        update: bool,
    ) -> Result<SharedText, Error> {
        let mut output = full.clone();
        if update {
            let base = self
                .current
                .as_ref()
                .filter(|b| b.seq == ack)
                .ok_or_else(|| bad("unacknowledged-base"))?;
            if base.epoch == view.epoch
                && base.geometry
                    == (
                        view.meta.cols,
                        view.meta.rows,
                        view.meta.alternate,
                        view.meta.copy,
                        view.meta.offset,
                    )
            {
                let mut changed = [false; 200];
                for (i, value) in changed.iter_mut().enumerate().take(view.meta.rows as usize) {
                    *value = base.index.row(&base.text, i)? != index.row(&full, i)?;
                }
                let mut count = Count(0);
                super::json::project(&mut count, view, Some((base.seq, &changed)), None)
                    .map_err(|_| bad("length-overflow"))?;
                if count.0 < full.len() {
                    let mut out = CaptureText::exact(count.0).map_err(|_| bad("resource-limit"))?;
                    super::json::project(&mut out, view, Some((base.seq, &changed)), None)
                        .map_err(|_| bad("resource-limit"))?;
                    let out = out.finish().map_err(|_| bad("resource-limit"))?;
                    if out.len() != count.0 {
                        return Err(bad("length-changed"));
                    }
                    output = out.into_shared().map_err(|_| bad("resource-limit"))?;
                }
            }
        }
        self.current = Some(Baseline {
            text: full,
            index,
            epoch: view.epoch,
            seq: view.seq,
            geometry: (
                view.meta.cols,
                view.meta.rows,
                view.meta.alternate,
                view.meta.copy,
                view.meta.offset,
            ),
        });
        Ok(output)
    }
}
