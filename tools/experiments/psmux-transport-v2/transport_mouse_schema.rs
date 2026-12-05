// ASD original MIT. Finite mouse intent, no raw sequence or Win32 record.
use crate::wire_record::Error;
use serde::Deserialize;

#[derive(Clone, Copy, Deserialize, PartialEq, Eq)]
#[serde(rename_all = "kebab-case")]
pub enum Action {
    Press,
    Release,
    Drag,
    Hover,
    WheelUp,
    WheelDown,
}

#[derive(Clone, Copy, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct Raw {
    pub action: Action,
    pub button: u8,
    pub modifiers: u8,
    pub x: u16,
    pub y: u16,
    pub gesture: u64,
}
#[derive(Clone, Copy)]
pub struct Command {
    pub event: Raw,
    pub epoch: u64,
    pub seq: u64,
}

pub fn value<'de, D: serde::Deserializer<'de>>(d: D) -> Result<Option<Raw>, D::Error> {
    Raw::deserialize(d).map(Some)
}
pub fn parse(event: Raw, id: u64, epoch: Option<u64>, seq: Option<u64>) -> Result<Command, Error> {
    let error = || Error::new("input", "mouse-command", 0, 0);
    let (Some(epoch), Some(seq)) = (epoch, seq) else {
        return Err(error());
    };
    if epoch == 0 || seq == 0 || event.x >= 500 || event.y >= 200 || event.modifiers > 7 {
        return Err(error());
    }
    let valid = match event.action {
        Action::Press => event.button <= 2 && event.gesture == id && id != 0,
        Action::Release | Action::Drag => {
            event.button <= 2 && event.gesture > 0 && event.gesture < id
        }
        Action::Hover | Action::WheelUp | Action::WheelDown => {
            event.button == 3 && event.gesture == 0
        }
    };
    if !valid {
        return Err(error());
    }
    Ok(Command { event, epoch, seq })
}
