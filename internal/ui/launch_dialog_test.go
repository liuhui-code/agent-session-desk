package ui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"strings"
	"testing"
)

func TestLaunchDialogCreatesNamedCommandWithoutShellParsing(t *testing.T) {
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
	if len(s.starts) != 1 || s.starts[0].Name != "Custom name" || s.starts[0].Executable != `C:\tools box\codeagent.exe` || len(s.starts[0].Args) != 0 || len(s.starts[0].Env) != 0 {
		t.Fatal(s.starts)
	}
}

func TestLaunchDialogRejectsUnterminatedQuoteBeforeServiceStart(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.run(h.m.openLaunchDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: `codeagent "private`})
	h.send(tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.launch != nil && h.m.launch.err != nil })
	if !strings.Contains(h.m.launch.err.Error(), "unterminated double quote") || strings.Contains(h.m.launch.err.Error(), "private") {
		t.Fatal("parser error lost or echoed input", h.m.launch.err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.starts) != 0 {
		t.Fatal("bad quoting started a session")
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
