package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/liuhui-code/agent-session-desk/internal/pathsuggest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGroupDirectoryWorkerStaysSerialAndDropsCancelledOwner(t *testing.T) {
	h := newWorkspaceHarness(t, newGroupedFixture())
	h.until(func() bool { return h.m.workspace.conn != nil })
	gate := make(chan struct{})
	var once sync.Once
	release := func() { once.Do(func() { close(gate) }) }
	t.Cleanup(release)
	started := make(chan struct{}, 1)
	var calls atomic.Int32
	h.m.workspace.directories.scan = func(context.Context, string) pathsuggest.Completion {
		if calls.Add(1) == 1 {
			started <- struct{}{}
			<-gate
			return pathsuggest.Completion{Paths: []string{"/stale"}}
		}
		return pathsuggest.Completion{Paths: []string{"/new/child"}}
	}
	h.m.groupIntent = &groupDialog{}
	h.run(h.m.openGroupDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.until(func() bool { return h.m.groupDialog.paths.ready })
	h.send(tea.PasteMsg{Content: "/old"})
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("scan didn't start")
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyEscape})
	if h.m.groupDialog != nil {
		t.Fatal("group cancel trapped")
	}
	h.m.groupIntent = &groupDialog{}
	h.run(h.m.openGroupDialog())
	h.send(tea.KeyPressMsg{Code: tea.KeyTab})
	h.send(tea.PasteMsg{Content: "/new"})
	if calls.Load() != 1 {
		t.Fatal("second uninterruptible scan overlapped first")
	}
	p := h.m.groupDialog.paths
	release()
	h.until(func() bool { return p.ready && h.m.workspace.directories.running == nil })
	if calls.Load() != 2 || h.m.groupDialog.inputs[1].Value() != "/new" || len(p.matches) != 1 || p.matches[0] != "/new/child" {
		t.Fatal("old owner affected new group", p.matches, calls.Load())
	}
}
