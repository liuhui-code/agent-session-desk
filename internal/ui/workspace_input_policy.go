package ui

import "github.com/liuhui-code/agent-session-desk/internal/terminal"

func (m *Model) planTerminalKey(event terminal.KeyEvent) (terminal.KeyPlan, error) {
	if c := m.workspace.conn; c != nil {
		policy := c.InputPolicy()
		if policy == nil {
			return terminal.KeyPlan{}, terminal.ErrUnsupportedKey
		}
		return policy.Plan(event)
	}
	// Connecting input retains semantic fields under the existing 64-item bound.
	// Only the future endpoint can judge transport support. Its local rejection
	// must not disconnect, replay or transfer this buffered event to another Run.
	e, class, err := terminal.NormalizeKey(event)
	p := terminal.KeyPlan{Event: e, Class: class}
	if e.Phase == terminal.KeyRelease {
		p.Disposition = terminal.KeyIgnoreRelease
	}
	if class == terminal.ClassModifier {
		p.Disposition = terminal.KeyIgnoreModifier
	}
	return p, err
}
