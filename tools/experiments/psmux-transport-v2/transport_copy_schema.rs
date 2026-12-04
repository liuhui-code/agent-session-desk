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
}

#[cfg(test)]
#[path = "transport_copy_schema_tests.rs"]
mod tests;
#[derive(Clone, Copy)]
pub struct Copy {
    pub action: Action,
    pub epoch: u64,
    pub seq: u64,
}
pub fn parse(
    action: &str,
    dx: Option<i64>,
    dy: Option<i64>,
    lines: Option<u64>,
    up: Option<bool>,
    forward: Option<bool>,
) -> Result<Action, Error> {
    let bad = || Error::new("input", "copy-command", 0, 0);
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
