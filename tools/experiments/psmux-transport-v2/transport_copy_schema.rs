// ASD original MIT. Finite copy state vocabulary; no key/command evaluation.
use crate::wire_record::Error;
#[derive(Clone, Copy)]
pub enum Action {
    Enter,
    Exit,
    Move(i16, i16),
    Anchor,
    Clear,
    Rectangle,
    SelectLine,
    Scroll(usize, bool),
    Page(bool),
    Search(bool),
    SearchNext,
    SearchPrevious,
    Text,
    Key,
    Pointer(u8, i16, i16),
    DragBegin(i16, i16, i16, i16),
}

#[cfg(test)]
#[path = "transport_copy_schema_tests.rs"]
mod tests;
#[derive(Clone, Copy)]
pub struct Copy {
    pub action: Action,
    pub epoch: u64,
    pub seq: u64,
    pub gesture: u64,
}
pub fn parse(
    action: &str,
    dx: Option<i64>,
    dy: Option<i64>,
    lines: Option<u64>,
    up: Option<bool>,
    forward: Option<bool>,
    x: Option<i64>,
    y: Option<i64>,
) -> Result<Action, Error> {
    let bad = || Error::new("input", "copy-command", 0, 0);
    if x.is_some() || y.is_some() {
        let (Some(x), Some(y)) = (x, y) else {
            return Err(bad());
        };
        if !(-500..500).contains(&x)
            || !(-200..200).contains(&y)
            || lines.is_some()
            || up.is_some()
            || forward.is_some()
        {
            return Err(bad());
        }
        return match (action, dx, dy) {
            ("pointer-down", None, None) if x >= 0 && y >= 0 => {
                Ok(Action::Pointer(0, x as i16, y as i16))
            }
            ("pointer-drag", None, None) => Ok(Action::Pointer(1, x as i16, y as i16)),
            ("pointer-up", None, None) => Ok(Action::Pointer(2, x as i16, y as i16)),
            ("pointer-cancel", None, None) if x == 0 && y == 0 => Ok(Action::Pointer(3, 0, 0)),
            ("drag-begin", Some(ax), Some(ay))
                if (0..500).contains(&ax) && (0..200).contains(&ay) =>
            {
                Ok(Action::DragBegin(ax as i16, ay as i16, x as i16, y as i16))
            }
            _ => Err(bad()),
        };
    }
    match (action, dx, dy, lines, up, forward) {
        ("move", Some(x), Some(y), None, None, None)
            if (-500..=500).contains(&x) && (-200..=200).contains(&y) =>
        {
            Ok(Action::Move(x as i16, y as i16))
        }
        ("scroll", None, None, Some(n), Some(up), None) if n > 0 && n <= 200 => {
            Ok(Action::Scroll(n as usize, up))
        }
        ("page", None, None, None, Some(up), None) => Ok(Action::Page(up)),
        ("search", None, None, None, None, Some(forward)) => Ok(Action::Search(forward)),
        (a, None, None, None, None, None) => match a {
            "text" => Ok(Action::Text),
            "key" => Ok(Action::Key),
            "enter" => Ok(Action::Enter),
            "exit" => Ok(Action::Exit),
            "anchor" => Ok(Action::Anchor),
            "clear" => Ok(Action::Clear),
            "rectangle" => Ok(Action::Rectangle),
            "select-line" => Ok(Action::SelectLine),
            "search-next" => Ok(Action::SearchNext),
            "search-previous" => Ok(Action::SearchPrevious),
            _ => Err(bad()),
        },
        _ => Err(bad()),
    }
}

impl Action {
    pub fn pointer(self) -> bool {
        matches!(self, Self::Pointer(..) | Self::DragBegin(..))
    }
    pub fn interaction(self) -> bool {
        matches!(
            self,
            Self::Text | Self::Key | Self::Pointer(..) | Self::DragBegin(..)
        )
    }
    pub fn payload(self) -> bool {
        matches!(self, Self::Search(_) | Self::Text | Self::Key)
    }
}
