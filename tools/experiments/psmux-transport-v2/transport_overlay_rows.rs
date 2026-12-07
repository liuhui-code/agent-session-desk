// ASD original MIT. Leased popup/float rows; no uncharged intermediate runs.
use crate::capture_text::CaptureText;
use crate::frame_text::Escaped;
use crate::snapshot::Snapshot;
use std::fmt::{self, Write};
struct Color(vt100::Color);
impl fmt::Display for Color {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self.0 {
            vt100::Color::Default => f.write_str("default"),
            vt100::Color::Idx(i) => write!(f, "idx:{i}"),
            vt100::Color::Rgb(r, g, b) => write!(f, "rgb:{r},{g},{b}"),
        }
    }
}
pub fn write(out: &mut CaptureText, screen: &vt100::Screen, rows: u16, cols: u16) {
    let Ok(cells) = Snapshot::capture(screen, rows, cols, true, false) else {
        out.reject_resource();
        return;
    };
    for (i, row) in cells.rows_v2.iter().enumerate() {
        if i != 0 {
            out.push(',');
        }
        out.push_str("{\"runs\":[");
        for (j, run) in row.runs.iter().enumerate() {
            if j != 0 {
                out.push(',');
            }
            let _ = write!(
                out,
                "{{\"text\":\"{}\",\"fg\":\"{}\",\"bg\":\"{}\",\"flags\":{},\"width\":{}",
                Escaped(&run.text),
                Color(run.fg),
                Color(run.bg),
                run.flags,
                run.width
            );
            if run.ul > 1 {
                let _ = write!(out, ",\"ul\":{}", run.ul);
            }
            if run.ulc != vt100::Color::Default {
                let _ = write!(out, ",\"ulc\":\"{}\"", Color(run.ulc));
            }
            out.push('}');
        }
        out.push_str("]}");
    }
}
