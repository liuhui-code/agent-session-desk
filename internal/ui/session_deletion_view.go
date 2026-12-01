// Confirmation interaction/layout adapted from Agent Deck, Copyright (c) 2025
// Ashesh Goplani. SPDX-License-Identifier: MIT
// Source: confirm_dialog.go at 80494e527393b7ead00da30018e6ee7e60e9d7a0.
// Modified: whole-Session deletion review, default cancel, input drain and
// one-shot result handling; retain project files and Agent history.
package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func (m *Model) sessionDeletionBox() (string, bool) {
	d, t := m.sessionDeletion, m.tokens.confirm
	outer, width := m.groupRemovalWidths()
	title := t.titlePrefix + "Delete session?"
	warning := "Loading deletion preview…"
	details := "No action is allowed until the original target is verified"
	action := "Delete"
	if d.review != nil {
		v := d.review.Target
		warning = "Delete this app Session:\n\n" + strings.Repeat(" ", t.nameIndent) + t.nameOpen + label(v.Title) + t.nameClose
		effect := "No backend terminal found (Agent state not inferred)"
		if d.review.StopRequired {
			action = "Stop and delete"
			effect = "Stop the original terminal/program; unsaved work may be lost"
		}
		details = "Session: " + label(v.ID) + "\nLatest Run: " + label(v.RunID) + "\nProgram: " + label(v.Command) + "\n" + t.bullet + effect + "\n" + t.bullet + "Close this Session's tabs; remove from sessions/recovery\n" + t.bullet + "Invalidate app credentials and pending reminders\n" + t.bullet + fmt.Sprintf("Keep %d app history record(s) and saved output, marked Deleted", d.review.Runs) + "\n" + t.bullet + "Keep project files and Agent conversation history"
	}
	button := func(text string, focused, destructive bool) string {
		style, prefix := m.styles.confirmCancel, t.idlePrefix
		if destructive {
			style = m.styles.confirmDelete
		}
		if focused {
			prefix = t.focusedPrefix
			if destructive {
				style = m.styles.confirmDeleteFocused
			} else {
				style = m.styles.confirmCancelFocused
			}
		}
		return style.Render(prefix + text)
	}
	buttons := lipgloss.JoinHorizontal(lipgloss.Top, button(action, d.focus == 0, true), strings.Repeat(" ", t.buttonGap), button("Cancel", d.focus == 1, false))
	if lipgloss.Width(buttons) > width {
		buttons = lipgloss.JoinVertical(lipgloss.Left, button(action, d.focus == 0, true), button("Cancel", d.focus == 1, false))
	}
	hint := strings.Join([]string{"y Confirm", "n Cancel", "←/→ Select", "Enter", "Esc"}, m.tokens.footer.inlineSeparator)
	if d.busy {
		hint = "Verifying, stopping if needed, and committing deletion…"
	} else if d.submitted {
		hint = "Esc Back and refresh to verify"
	}
	errLine := ""
	if d.err != nil {
		errLine = m.styles.confirmError.Width(width).Render(label(d.err.Error()))
	}
	content := lipgloss.JoinVertical(lipgloss.Left, m.styles.confirmTitle.Width(width).Render(title), m.styles.confirmWarning.Width(width).Render(warning), m.styles.confirmDetails.Width(width).Render(details), errLine, buttons, m.styles.confirmHint.Width(width).Render(hint))
	box := m.styles.confirmBox.Width(outer).Render(content)
	bw, bh := lipgloss.Size(box)
	return box, width > 0 && bw <= m.width && bh <= m.height
}

func (m *Model) renderSessionDeletion() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	box, fits := m.sessionDeletionBox()
	if !fits {
		outer, width := m.groupRemovalWidths()
		hint := "Esc Cancel"
		if m.sessionDeletion.busy {
			hint = "Deleting; wait for the result"
		} else if m.sessionDeletion.submitted {
			hint = "Outcome unknown" + m.tokens.footer.inlineSeparator + "Esc Back and refresh to verify"
		}
		compact := m.styles.confirmDetails.Render("Enlarge the window to review the complete message") + "\n" + m.styles.confirmHint.Render(hint)
		box = m.styles.confirmBox.Width(outer).Render(fitFrame(compact, width, max(0, m.height-m.styles.confirmBox.GetVerticalFrameSize())))
	}
	bw, bh := lipgloss.Size(box)
	return overlayLaunchDialog(fitFrame("", m.width, m.height), box, max(0, (m.width-bw)/2), max(0, (m.height-bh)/2), m.width, m.height)
}
