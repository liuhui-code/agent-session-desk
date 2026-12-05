// ASD original MIT. Encode one semantic intent using the live parser's mode.
use crate::transport_input::mouse::{Action, Raw};
use std::io::{Cursor, Write};
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Tracking {
    None,
    Press,
    PressRelease,
    ButtonMotion,
    AnyMotion,
}
#[derive(Clone, Copy, PartialEq, Eq)]
pub enum Encoding {
    Default,
    Utf8,
    Sgr,
}
pub struct Report {
    bytes: [u8; 32],
    length: usize,
}
impl Report {
    pub fn bytes(&self) -> &[u8] {
        &self.bytes[..self.length]
    }
}
pub fn encode(
    event: Raw,
    tracking: Tracking,
    encoding: Encoding,
) -> Result<Option<Report>, &'static str> {
    if event.x >= 500 || event.y >= 200 || event.modifiers > 7 {
        return Err("mouse-bounds");
    }
    let allowed = match event.action {
        Action::Press | Action::WheelUp | Action::WheelDown => tracking != Tracking::None,
        Action::Release => matches!(
            tracking,
            Tracking::PressRelease | Tracking::ButtonMotion | Tracking::AnyMotion
        ),
        Action::Drag => matches!(tracking, Tracking::ButtonMotion | Tracking::AnyMotion),
        Action::Hover => tracking == Tracking::AnyMotion,
    };
    if !allowed {
        return Ok(None);
    }
    let mut code = match event.action {
        Action::Press | Action::Release => event.button,
        Action::Drag => event.button | 32,
        Action::Hover => 35,
        Action::WheelUp => 64,
        Action::WheelDown => 65,
    };
    if event.modifiers & 1 != 0 {
        code |= 4;
    }
    if event.modifiers & 2 != 0 {
        code |= 8;
    }
    if event.modifiers & 4 != 0 {
        code |= 16;
    }
    let mut report = Report {
        bytes: [0; 32],
        length: 0,
    };
    let mut out = Cursor::new(&mut report.bytes[..]);
    if encoding == Encoding::Sgr {
        write!(
            out,
            "\x1b[<{};{};{}{}",
            code,
            event.x + 1,
            event.y + 1,
            if event.action == Action::Release {
                'm'
            } else {
                'M'
            }
        )
        .map_err(|_| "mouse-encoding")?;
    } else {
        if event.action == Action::Release {
            code = (code & !3) | 3;
        }
        out.write_all(b"\x1b[M").map_err(|_| "mouse-encoding")?;
        for n in [
            u32::from(code) + 32,
            u32::from(event.x) + 33,
            u32::from(event.y) + 33,
        ] {
            if encoding == Encoding::Default {
                // Legacy coordinates stop at 223 (zero based 222), never wrap a byte.
                let b = u8::try_from(n).map_err(|_| "mouse-coordinate-unrepresentable")?;
                out.write_all(&[b]).map_err(|_| "mouse-encoding")?;
            } else {
                let c = char::from_u32(n).ok_or("mouse-coordinate-unrepresentable")?;
                let mut bytes = [0; 4];
                out.write_all(c.encode_utf8(&mut bytes).as_bytes())
                    .map_err(|_| "mouse-encoding")?;
            }
        }
    }
    report.length = out.position() as usize;
    Ok(Some(report))
}
#[cfg(test)]
#[path = "transport_mouse_encoding_tests.rs"]
mod tests;
