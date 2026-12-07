// Adapted fixed psmux control wire spelling; ASD capacity integration.
// MIT License
//
// Copyright (c) 2025 Godwin Sam Josh
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
use crate::types::ControlNotification;
use std::fmt::{self, Write};

pub struct Notification<'a>(pub &'a ControlNotification);
impl fmt::Display for Notification<'_> {
    fn fmt(&self, out: &mut fmt::Formatter<'_>) -> fmt::Result {
        let notif = self.0;
        match notif {
            ControlNotification::Output { pane_id, data } => {
                write!(out, "%output %{} {}", pane_id, Octal(data))
            }
            ControlNotification::WindowAdd { window_id } => {
                write!(out, "%window-add @{}", window_id)
            }
            ControlNotification::WindowClose { window_id } => {
                write!(out, "%window-close @{}", window_id)
            }
            ControlNotification::WindowRenamed { window_id, name } => {
                write!(out, "%window-renamed @{} {}", window_id, name)
            }
            ControlNotification::WindowPaneChanged { window_id, pane_id } => {
                write!(out, "%window-pane-changed @{} %{}", window_id, pane_id)
            }
            ControlNotification::LayoutChange { window_id, layout } => {
                // tmux sends: %layout-change @WID layout visible_layout flags
                // visible_layout and flags mirror layout and empty flags for now
                write!(out, "%layout-change @{} {} {} *", window_id, layout, layout)
            }
            ControlNotification::SessionChanged { session_id, name } => {
                write!(out, "%session-changed ${} {}", session_id, name)
            }
            ControlNotification::SessionRenamed { name } => {
                write!(out, "%session-renamed {}", name)
            }
            ControlNotification::SessionWindowChanged {
                session_id,
                window_id,
            } => {
                write!(
                    out,
                    "%session-window-changed ${} @{}",
                    session_id, window_id
                )
            }
            ControlNotification::SessionsChanged => out.write_str("%sessions-changed"),
            ControlNotification::PaneModeChanged { pane_id } => {
                write!(out, "%pane-mode-changed %{}", pane_id)
            }
            ControlNotification::ClientDetached { client } => {
                write!(out, "%client-detached {}", client)
            }
            ControlNotification::Continue { pane_id } => {
                write!(out, "%continue %{}", pane_id)
            }
            ControlNotification::Pause { pane_id } => {
                write!(out, "%pause %{}", pane_id)
            }
            ControlNotification::ExtendedOutput {
                pane_id,
                age_ms,
                data,
            } => {
                write!(
                    out,
                    "%extended-output %{} {} : {}",
                    pane_id,
                    age_ms,
                    Octal(data)
                )
            }
            ControlNotification::SubscriptionChanged {
                name,
                session_id,
                window_id,
                window_index,
                pane_id,
                value,
            } => {
                write!(
                    out,
                    "%subscription-changed {} ${} @{} {} %{} : {}",
                    name, session_id, window_id, window_index, pane_id, value
                )
            }
            ControlNotification::Exit { reason } => {
                if let Some(r) = reason {
                    write!(out, "%exit {}", r)
                } else {
                    out.write_str("%exit")
                }
            }
            ControlNotification::PasteBufferChanged { name } => {
                write!(out, "%paste-buffer-changed {}", name)
            }
            ControlNotification::PasteBufferDeleted { name } => {
                write!(out, "%paste-buffer-deleted {}", name)
            }
            ControlNotification::ClientSessionChanged {
                client,
                session_id,
                name,
            } => {
                write!(
                    out,
                    "%client-session-changed {} ${} {}",
                    client, session_id, name
                )
            }
            ControlNotification::Message { text } => {
                write!(out, "%message {}", text)
            }
        }
    }
}
struct Octal<'a>(&'a str);
impl fmt::Display for Octal<'_> {
    fn fmt(&self, out: &mut fmt::Formatter<'_>) -> fmt::Result {
        for b in self.0.bytes() {
            match b {
                b'\\' => out.write_str("\\134")?,
                0x20..=0x7e => out.write_char(b as char)?,
                b'\t' => out.write_char('\t')?,
                _ => write!(out, "\\{:03o}", b)?,
            }
        }
        Ok(())
    }
}

// Borrow the original PTY batch; never clone its data for each client.
pub struct Output<'a> {
    pub pane: usize,
    pub age: Option<u64>,
    pub data: &'a str,
}
impl fmt::Display for Output<'_> {
    fn fmt(&self, out: &mut fmt::Formatter<'_>) -> fmt::Result {
        if let Some(age) = self.age {
            write!(
                out,
                "%extended-output %{} {} : {}",
                self.pane,
                age,
                Octal(self.data)
            )
        } else {
            write!(out, "%output %{} {}", self.pane, Octal(self.data))
        }
    }
}
