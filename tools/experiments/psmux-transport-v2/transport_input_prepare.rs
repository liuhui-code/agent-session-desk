// ASD original MIT. Prepare a mode observation; never write terminal input.
use crate::delivery_ledger::{CompletionWake, Refusal};
use crate::native_mode::{self, Observation, Ticket};
use crate::transport_input::{Input, Operation};
use crate::types::Pane;
use std::sync::Arc;
use std::time::Instant;

pub enum Prepared {
    Ready(Option<Option<u32>>),
    Query(Ticket),
}
pub fn enabled() -> bool {
    cfg!(windows)
}
fn needs(input: &Input) -> bool {
    match input.operation {
        Operation::Resize | Operation::Copy => false,
        Operation::Key | Operation::Keys | Operation::Paste | Operation::Mouse | Operation::Wheel => true,
        Operation::Text => {
            #[cfg(windows)]
            {
                crate::input::named_key_record(input.text.as_bytes()).is_some()
            }
            #[cfg(not(windows))]
            {
                false
            }
        }
    }
}
pub fn prepare(
    p: &mut Pane,
    input: &Input,
    observed: Option<Observation>,
    wake: Arc<dyn CompletionWake>,
) -> Result<Prepared, &'static str> {
    if !enabled() || !needs(input) {
        return Ok(Prepared::Ready(None));
    }
    if let Some(value) = observed {
        if !value.fresh_for(p.child_pid) {
            return Err("mode-stale");
        }
        let value = value.latest(p.mouse_input_cache);
        p.mouse_input_cache = Some((value.at, value.mode));
        return Ok(Prepared::Ready(Some(value.mode)));
    }
    if let Some((at, mode)) = p.mouse_input_cache {
        if at.elapsed() < native_mode::FRESH {
            return Ok(Prepared::Ready(Some(mode)));
        }
    }
    if p.child_pid.is_none() {
        p.child_pid = p.child.process_id();
    }
    let Some(pid) = p.child_pid else {
        p.mouse_input_cache = Some((Instant::now(), None));
        return Ok(Prepared::Ready(Some(None)));
    };
    p.writer
        .query_console_mode(pid, wake)
        .map(Prepared::Query)
        .map_err(|e| match e {
            Refusal::Resource => "native-capacity",
            Refusal::Unavailable => "native-unsupported",
            _ => "input-disabled",
        })
}
