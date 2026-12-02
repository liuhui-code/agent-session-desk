package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/keybindings"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRawCtrlVUsesOneOrderedPasteBeforeEnter(t *testing.T) {
	h, s := attentionUIFixture(t)
	var reads atomic.Int32
	gate := make(chan struct{})
	h.m.readClipboard = func(ctx context.Context) (string, error) {
		reads.Add(1)
		select {
		case <-gate:
			return "中文\r\nline two", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	close(gate)
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if reads.Load() != 1 || strings.Join(stream.writes, "|") != "paste:中文\r\nline two|key:Enter" {
		t.Fatalf("reads=%d writes=%q", reads.Load(), stream.writes)
	}
}

func TestHostPasteDoesNotReadClipboardAndPreservesOnePayload(t *testing.T) {
	h, s := attentionUIFixture(t)
	var reads atomic.Int32
	h.m.readClipboard = func(context.Context) (string, error) { reads.Add(1); return "wrong", nil }
	h.send(tea.PasteMsg{Content: "tabs\t中文\r\nline2"})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if reads.Load() != 0 || strings.Join(stream.writes, "|") != "paste:tabs\t中文\r\nline2" {
		t.Fatal(reads.Load(), stream.writes)
	}
	if h.m.View().DisableBracketedPasteMode {
		t.Fatal("outer bracketed paste disabled")
	}
}
func TestClipboardFailureIsLocalAndWriterKeepsFollowingInput(t *testing.T) {
	h, s := attentionUIFixture(t)
	h.m.readClipboard = func(context.Context) (string, error) { return "", context.DeadlineExceeded }
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	if h.m.workspace.conn == nil || h.m.workspace.err != nil || !strings.Contains(h.m.status, "Clipboard paste") {
		t.Fatal("local clipboard error disconnected original terminal", h.m.status)
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEnter})
	h.until(func() bool { return h.m.workspace.pending == 0 })
	s.mu.Lock()
	stream := s.streams["first"]
	s.mu.Unlock()
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if strings.Join(stream.writes, "|") != "key:Enter" {
		t.Fatal(stream.writes)
	}
}
func TestClipboardReadRespectsFocusRepeatAndBinding(t *testing.T) {
	h, _ := attentionUIFixture(t)
	var reads atomic.Int32
	h.m.readClipboard = func(context.Context) (string, error) { reads.Add(1); return "x", nil }
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl, IsRepeat: true})
	h.send(tea.KeyReleaseMsg{Code: 'v', Mod: tea.ModCtrl})
	if reads.Load() != 0 {
		t.Fatal("repeat/release read clipboard")
	}
	h.m.workspace.focused = false
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	if reads.Load() != 0 {
		t.Fatal("management read clipboard")
	}
	h.m.workspace.focused = true
	h.m.workspace.bindings = keybindings.Map{Overrides: map[string]string{"workspace.toggle_sidebar": "ctrl+v"}}
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	if reads.Load() != 0 {
		t.Fatal("custom binding also pasted")
	}
}
func TestClipboardReadCancelledWithOriginalRunNeverPastesToNewRun(t *testing.T) {
	h, s := attentionUIFixture(t)
	started := make(chan struct{})
	gate := make(chan struct{})
	h.m.readClipboard = func(ctx context.Context) (string, error) { close(started); <-gate; return "old clipboard", nil }
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	<-started
	h.m.workspace.disconnect()
	h.m.workspace.active = 1
	h.run(h.m.connectWorkspace())
	close(gate)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, stream := range s.streams {
		stream.mu.Lock()
		if len(stream.writes) != 0 {
			t.Fatal("stale clipboard wrote after original cancellation", stream.writes)
		}
		stream.mu.Unlock()
	}
}

func TestFailedClipboardReadStillDrainsPendingSessionSwitch(t *testing.T) {
	h, _ := attentionUIFixture(t)
	started := make(chan struct{})
	gate := make(chan struct{})
	h.m.readClipboard = func(context.Context) (string, error) { close(started); <-gate; return "", context.DeadlineExceeded }
	h.send(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl})
	<-started
	h.send(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	close(gate)
	h.until(func() bool { return h.m.workspace.active == 1 && h.m.workspace.conn != nil && !h.m.workspace.busy })
}
