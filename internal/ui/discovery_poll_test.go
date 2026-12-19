package ui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func TestDiscoveryPollDefersAutomaticRetryButAllowsExplicitRefresh(t *testing.T) {
	m := New(context.Background(), &fakeService{})
	t.Cleanup(m.Close)
	m.Update(sessionsMsg{generation: m.listGeneration, err: context.DeadlineExceeded})

	_ = m.pollWorkspace()
	if m.listBusy {
		t.Fatal("automatic discovery retried immediately after a deadline")
	}
	if cmd := m.loadSessions(); cmd == nil || !m.listBusy {
		t.Fatal("explicit refresh was delayed by the automatic retry interval")
	}
	if cmd := m.loadSessions(); cmd != nil {
		t.Fatal("explicit refresh started a second concurrent discovery")
	}

	m.Update(sessionsMsg{generation: m.listGeneration})
	_ = m.pollWorkspace()
	if !m.listBusy {
		t.Fatal("successful refresh did not resume normal discovery polling")
	}
}

func TestDiscoveryPollBackoffCapsAndResumesAtDueTime(t *testing.T) {
	m := New(context.Background(), &fakeService{})
	t.Cleanup(m.Close)
	now := time.Unix(100, 0)
	for _, seconds := range []int{2, 4, 8, 16, 16} {
		m.discoveryRetry.record(context.DeadlineExceeded, now)
		due := now.Add(time.Duration(seconds) * time.Second)
		if cmd := m.pollDiscovery(due.Add(-time.Nanosecond)); cmd != nil {
			t.Fatalf("automatic retry started before %ds", seconds)
		}
		if !m.discoveryRetry.after.Equal(due) {
			t.Fatalf("retry due after %v, want %ds", m.discoveryRetry.after.Sub(now), seconds)
		}
		now = due
	}
	if cmd := m.pollDiscovery(now); cmd == nil || !m.listBusy {
		t.Fatal("automatic retry did not start when due")
	}
}

func TestDiscoveryPollIgnoresBackoffChangesFromOldGeneration(t *testing.T) {
	m := New(context.Background(), &fakeService{})
	t.Cleanup(m.Close)
	m.Update(sessionsMsg{err: context.DeadlineExceeded})
	prior := m.discoveryRetry
	m.listGeneration++
	m.Update(sessionsMsg{generation: m.listGeneration - 1})
	if m.discoveryRetry != prior || m.listErr == nil {
		t.Fatal("superseded discovery success cleared a current failure")
	}
	m.Update(sessionsMsg{generation: m.listGeneration})
	m.Update(sessionsMsg{generation: m.listGeneration - 1, err: context.DeadlineExceeded})
	if m.discoveryRetry != (discoveryRetry{}) || m.listErr != nil {
		t.Fatal("superseded discovery failure imposed backoff after success")
	}
}

func TestDiscoveryPollKeepsRefreshingTerminalAndShowsStableTimeout(t *testing.T) {
	h, s := newDirectDragHarness(t)
	const notice = "Session list timed out · retrying automatically"
	for _, target := range []string{"first-target", "other-target"} {
		h.send(sessionsMsg{generation: h.m.listGeneration, err: fmt.Errorf("read %s: %w", target, context.DeadlineExceeded)})
		view := ansi.Strip(h.m.View().Content)
		if !strings.Contains(view, notice) || strings.Contains(view, target) {
			t.Fatalf("workspace did not show a stable timeout notice for %s", target)
		}
	}
	h.run(h.m.pollWorkspace())
	if h.m.listBusy {
		t.Fatal("terminal refresh poll bypassed discovery backoff")
	}
	h.until(func() bool { return strings.Contains(directDragWrites(s, "first"), "refresh") })
	if h.m.workspace.err != nil {
		t.Fatal("list timeout was shown as a terminal failure")
	}
}
