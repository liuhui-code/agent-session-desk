package ui

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestReliableClipboardActualGoWireAndTeaOutputDeduplicate(t *testing.T) {
	for _, userYank := range []bool{false, true} {
		name := "program"
		if userYank {
			name = "user-yank"
		}
		t.Run(name, func(t *testing.T) { reliableClipboardActualGoWireAndTeaOutput(t, userYank) })
	}
}
func reliableClipboardActualGoWireAndTeaOutput(t *testing.T, userYank bool) {
	service := &uiV2Service{clipboard: !userYank, copy: userYank, yank: userYank, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	m := New(context.Background(), service)
	out := &clipboardOutput{wake: make(chan struct{}, 1)}
	program := tea.NewProgram(m, tea.WithOutput(m.ObserveHostOutput(out)), tea.WithInput(nil), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	done := make(chan error, 1)
	go func() { _, e := program.Run(); done <- e }()
	defer func() {
		program.Kill()
		<-done
		m.Close()
		deadline := time.Now().Add(time.Second)
		for {
			service.mu.Lock()
			used := uint64(0)
			for _, b := range service.budgets {
				used += b.Used()
			}
			service.mu.Unlock()
			if used == 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Error("clipboard lifecycle leaked budget", used)
				break
			}
			time.Sleep(time.Millisecond)
		}
	}()

	wait := time.NewTimer(3 * time.Second)
	defer wait.Stop()
	sent := false
	for {
		service.mu.Lock()
		consumed, subscribed := false, false
		for _, r := range service.receipts {
			consumed = consumed || r == "event_consumed"
			subscribed = subscribed || r == "subscribed"
		}
		service.mu.Unlock()
		if userYank && subscribed && !sent {
			program.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
			sent = true
		}
		if consumed {
			break
		}
		select {
		case <-wait.C:
			t.Fatal("reliable event did not reach physical output and consumed receipt")
		case <-out.wake:
		case <-time.After(time.Millisecond):
		}
	}
	out.Lock()
	data := out.buffer.String()
	out.Unlock()
	payload := "public reliable 中文"
	if userYank {
		payload = "public user yank 中文"
	}
	wanted := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(payload)) + "\x07"
	service.mu.Lock()
	seen := append([]uiV2Input(nil), service.seen...)
	service.mu.Unlock()
	if userYank && (len(seen) != 1 || seen[0].operation != "copy:key" || seen[0].text != "Enter") {
		t.Fatal("yank escaped copy route", seen)
	}
	if strings.Count(data, wanted) != 1 {
		t.Fatal("event not delivered exactly once to output", strings.Count(data, wanted))
	}
}

func TestReliableClaimRejectedBeforeCommandStillReleasesOnClose(t *testing.T) {
	service := &uiV2Service{clipboard: true, workspaceFixture: &workspaceFixture{fakeService: fakeService{list: func(context.Context) ([]session.Session, error) { return sampleSessions(), nil }}}, t: t, budgets: make(map[string]*wirev2.ViewBudget)}
	h := newWorkspaceHarness(t, service)
	h.until(func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy })
	h.m.ObserveHostOutput(&clipboardOutput{wake: make(chan struct{}, 1)})
	// Fetch an intent but prevent output admission after the current target
	// claims it. Never run the returned completion command (quit race).
	cmd := h.m.readWorkspaceClipboard()
	if cmd == nil {
		t.Fatal("no reliable reader")
	}
	msg := cmd()
	h.m.clipboard.output.Close()
	completion, _ := h.m.workspaceClipboardEvent(msg)
	r := h.m.clipboard.inflight
	if completion == nil || r == nil || r.intent == nil || r.ticket != nil {
		t.Fatal("missing rejected pre-output claim")
	}
	h.m.Close()
	service.mu.Lock()
	b := service.budgets["first-run"]
	service.mu.Unlock()
	deadline := time.Now().Add(time.Second)
	for b.Used() != 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if b.Used() != 0 {
		t.Fatal("claimed but unexecuted completion leaked", b.Used())
	}
}
