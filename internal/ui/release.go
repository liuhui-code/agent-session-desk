package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/release"
	"github.com/liuhui-code/agent-session-desk/internal/updater"
	"time"
)

// Hosts supply managed-install actions; zero actions still permit release checks.
type UpdateActions struct {
	Check       func(context.Context) (release.Info, error)
	Inspect     func(context.Context) (updater.Review, error)
	Download    func(context.Context, string) error
	Discard     func(context.Context) error
	Unavailable string
}
type releaseState struct {
	actions                                 UpdateActions
	open, busy, confirm, declared, selected bool
	generation, view                        uint64
	cancel                                  context.CancelFunc
	info                                    release.Info
	review, request                         updater.Review
	message                                 string
	ready                                   bool
	operation                               string
	cancelled                               bool
}
type releaseResult struct {
	generation, view uint64
	info             release.Info
	review           updater.Review
	err, inspectErr  error
}

func (m *Model) checkRelease() tea.Cmd { return m.navigateWorkspace(workspaceUpdate) }
func (m *Model) openUpdates() tea.Cmd {
	d := &m.releaseUI
	d.open = true
	d.view++
	d.confirm = false
	d.message = ""
	m.workspace.focused = false
	if d.busy {
		d.message = "Operation in progress; Esc Back · C Cancel"
		return nil
	}
	return m.updateOperation("check")
}
func (m *Model) updateOperation(action string) tea.Cmd {
	d := &m.releaseUI
	if d.busy {
		return nil
	}
	d.busy = true
	d.ready = false
	d.operation, d.cancelled = action, false
	d.confirm = false
	d.review = updater.Review{}
	d.generation++
	parent := m.ctx
	var ctx context.Context
	var cancel context.CancelFunc
	if action == "download" {
		ctx, cancel = updater.WithDownloadTimeout(parent)
	} else {
		ctx, cancel = context.WithTimeout(parent, 2*time.Minute)
	}
	d.cancel = cancel
	generation, view, actions, info := d.generation, d.view, d.actions, d.info
	d.message = "Checking releases and installation…"
	if action == "download" {
		d.message = "Downloading and verifying…"
	}
	if action == "discard" {
		d.message = "Discarding staged download…"
	}
	return func() tea.Msg {
		defer cancel()
		r := releaseResult{generation: generation, view: view, info: info}
		switch action {
		case "check":
			check := actions.Check
			if check == nil {
				check = release.Check
			}
			short, stop := context.WithTimeout(ctx, 5*time.Second)
			r.info, r.err = check(short)
			stop()
		case "download":
			if actions.Download != nil {
				r.err = actions.Download(ctx, info.Tag)
			}
		case "discard":
			if actions.Discard != nil {
				r.err = actions.Discard(ctx)
			}
		}
		if actions.Inspect != nil {
			// A timed-out/cancelled transfer must not turn a healthy installation
			// into an inspection error merely by reusing its expired context.
			inspect, stop := context.WithTimeout(parent, 5*time.Second)
			r.review, r.inspectErr = actions.Inspect(inspect)
			stop()
		}
		return r
	}
}
func (m *Model) releaseEvent(msg tea.Msg) (tea.Cmd, bool) {
	d := &m.releaseUI
	if r, ok := msg.(releaseResult); ok {
		if r.generation != d.generation || !d.busy {
			return nil, true
		}
		d.busy = false
		d.cancel = nil
		if !d.open || (r.view != d.view && d.operation != "download") {
			return nil, true
		}
		if d.cancelled {
			d.message = "Operation cancelled; R to inspect staged state · X to discard"
			return nil, true
		}
		d.info, d.review = r.info, r.review
		d.ready = d.actions.Inspect != nil && r.inspectErr == nil
		d.message = "Select a published release to download; no background updates"
		if r.err != nil {
			d.message = "Update operation failed: " + label(r.err.Error())
		}
		if r.inspectErr != nil {
			d.review = updater.Review{}
			inspection := "Installation not ready: " + label(r.inspectErr.Error()) + " · use update status / repair"
			if r.err != nil {
				d.message += " · " + inspection
			} else {
				d.message = inspection
			}
		}
		if d.actions.Inspect == nil {
			d.message = d.actions.Unavailable
			if d.message == "" {
				d.message = "Program updates require a managed Windows portable installation"
			}
		}
		return nil, true
	}
	if !d.open {
		return nil, false
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(0, msg.Width), max(0, msg.Height)
		return nil, true
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "esc" {
			if d.confirm {
				d.confirm = false
				return nil, true
			}
			d.open = false
			d.view++
			if d.cancel != nil && d.operation != "download" {
				d.cancelled = true
				d.cancel()
			}
			return m.connectWorkspace(), true
		}
		if (key == "c" || key == "C") && d.busy && d.cancel != nil {
			d.cancelled = true
			d.cancel()
			d.message = "Cancelling operation…"
			return nil, true
		}
		if d.busy || msg.IsRepeat {
			return nil, true
		}
		if d.confirm {
			switch key {
			case "tab", "left", "right":
				d.selected = !d.selected
			case "space":
				d.declared = !d.declared
			case "enter":
				if !m.updateConsentVisible() {
					d.message = "Enlarge window to review the complete update confirmation"
					return nil, true
				}
				if !d.selected {
					d.confirm = false
					return nil, true
				}
				if !d.declared {
					d.message = "Confirm other workbenches using this installation are closed"
					return nil, true
				}
				if m.preferences.busy || m.groupOrder != nil || m.sessionOrder != nil || m.workspace.pending > 0 || m.workspace.busy {
					d.message = "Finish input and saved settings before restarting"
					return nil, true
				}
				d.request = d.review
				m.Close()
				return tea.Quit, true
			}
			return nil, true
		}
		switch key {
		case "r", "R", "U":
			return m.updateOperation("check"), true
		case "d", "D":
			if d.ready && d.actions.Download != nil && d.info.Tag != "" && d.review.PlanID == "" {
				return m.updateOperation("download"), true
			}
		case "x", "X":
			if d.actions.Discard != nil {
				return m.updateOperation("discard"), true
			}
		case "enter":
			if d.review.PlanID != "" {
				d.confirm = true
				d.selected = false
				d.declared = false
			}
		}
		return nil, true
	case tea.KeyReleaseMsg, tea.PasteMsg, tea.MouseClickMsg, tea.MouseReleaseMsg, tea.MouseMotionMsg, tea.MouseWheelMsg:
		return nil, true
	case AttentionActivate, GlobalActivate, WorkbenchActivate:
		if m.attentionFocus != nil {
			m.attentionFocus()
		}
		return nil, true
	}
	return nil, false
}

// Only a completed, explicit UI shutdown can authorize the post-UI phase.
func (m *Model) UpdateRequest() updater.Review {
	if m.closed {
		return m.releaseUI.request
	}
	return updater.Review{}
}
