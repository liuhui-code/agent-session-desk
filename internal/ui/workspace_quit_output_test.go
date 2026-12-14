package ui

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/hostclipboard"
)

func TestManagementQuitKeepsHostOutputUntilProgramReturns(t *testing.T) {
	m := New(context.Background(), &workspaceFixture{})
	defer m.Close()
	m.width, m.height = 120, 32
	m.workspace.focused = false
	var sink bytes.Buffer
	writer := m.ObserveHostOutput(&sink)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("management quit did not return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("management quit did not request graceful exit")
	}
	if !m.closed {
		t.Fatal("quit left model consumers active")
	}
	// The renderer still owns the final paint and terminal restoration writes.
	if _, err := io.WriteString(writer, "final terminal restoration"); err != nil {
		t.Fatal("quit closed the renderer output before Program.Run returned", err)
	}
	m.Close() // The caller closes the output only after Program.Run returns.
	if _, err := io.WriteString(writer, "after close"); !errors.Is(err, hostclipboard.ErrOutput) {
		t.Fatal("final Close did not revoke output", err)
	}
	if sink.String() != "final terminal restoration" {
		t.Fatal("output boundary changed valid final bytes", sink.String())
	}
}
