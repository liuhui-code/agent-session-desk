package ui

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type acpTerminalCopied struct{ err error }

func (m *acpTerminalModel) copySuggestion() tea.Cmd {
	if m.copying || !m.validCandidate() {
		return nil
	}
	m.copying = true
	ctx, text, copyText := m.ctx, m.candidate.text, m.copyText
	return func() tea.Msg { return acpTerminalCopied{err: copyText(ctx, text)} }
}

// A tmux pane cannot assume its terminal forwards OSC 52. The managed macOS
// editor requests the system pasteboard only when the user explicitly copies.
func copyACPTerminalText(ctx context.Context, text string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/pbcopy")
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}
