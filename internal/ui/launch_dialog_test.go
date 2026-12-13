package ui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"strings"
	"testing"
)

func TestLaunchDialogCreatesNamedTerminalWithFirstShellCommand(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	h.send(tea.PasteMsg{Content: "Custom name"})
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: `"C:\tools box\codeagent.exe"`})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch == nil })
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 || s.starts[0].Name != "Custom name" || firstCommandText(t, s.starts[0]) != `"C:\tools box\codeagent.exe"` {
		t.Fatal(s.starts)
	}
}

func TestLaunchDialogLetsShellReportSyntaxErrorsAfterCreation(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: `codeagent "unfinished`})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch == nil })
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 || firstCommandText(t, s.starts[0]) != `codeagent "unfinished` {
		t.Fatal("syntax error was prevalidated instead of sent to shell", s.starts)
	}
}
func TestLaunchDialogRejectsMultilineAndCancelDoesNotStart(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: "codex\ncodeagent"})
	if h.m.launch.err == nil || h.m.launch.fields[1].Value() != "" {
		t.Fatal("multiline command entered")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 0 {
		t.Fatal("cancel started terminal")
	}
}
func TestLaunchDialogDoesNotRetryUncertainCreation(t *testing.T) {
	h, s := attentionUIFixture(t)
	s.startErr = fmt.Errorf("synthetic failure")
	s.startResult = sampleSessions()[0]
	s.startResult.ID = "created-id"
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch != nil && h.m.launch.uncertain })
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	if !strings.Contains(h.m.View().Content, "created-id") {
		t.Fatal("uncertain identity hidden")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 1 {
		t.Fatal("uncertain creation retried")
	}
}
