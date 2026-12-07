// ASD original MIT. Preserve an existing v2 reservation; otherwise admit the
// entire legacy operation before any native payload/scratch is produced.
use crate::pane::PaneInputSink;
use std::io;
use std::ops::{Deref, DerefMut};
pub struct Guard<'a> { writer: &'a mut dyn PaneInputSink, owned: bool }
impl<'a> Guard<'a> {
    pub fn enter(writer: &'a mut dyn PaneInputSink, bytes: usize) -> io::Result<Self> {
        match writer.reserve_legacy_paste(bytes) {
            Ok(owned) => Ok(Self { writer, owned }),
            Err(error) => {
                crate::input_observation::record(crate::input_observation::Phase::Admission, error.kind());
                Err(error)
            }
        }
    }
}
impl<'a> Deref for Guard<'a> {
    type Target = dyn PaneInputSink + 'a;
    fn deref(&self) -> &Self::Target { self.writer }
}
impl<'a> DerefMut for Guard<'a> {
    fn deref_mut(&mut self) -> &mut Self::Target { self.writer }
}
impl Drop for Guard<'_> {
    fn drop(&mut self) { if self.owned { self.writer.finish_legacy_paste(); } }
}
