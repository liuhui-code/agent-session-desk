//go:build windows

package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsNativeDeleteRevokesAltAndReusesNumber(t *testing.T) {
	bundle, fixture := os.Getenv("ASD_NATIVE_MESSAGING_BUNDLE"), os.Getenv("ASD_NATIVE_MESSAGING_FIXTURE")
	if bundle == "" || fixture == "" {
		t.Skip("explicit isolated runtime and fixture required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	root := t.TempDir()
	id, _ := session.NewID()
	opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-del-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	kind, location, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "state", "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if e != nil {
		t.Fatal(e)
	}
	mgr := manager.New(b, db)
	var originals []session.Session
	var h *workspaceHarness
	defer func() {
		if h != nil {
			h.m.Close()
		}
		rows, err := b.List(context.Background())
		if err != nil {
			t.Error(err)
		}
		for _, v := range originals {
			for _, row := range rows {
				if sameRun(v, row) {
					c, x := context.WithTimeout(context.Background(), 15*time.Second)
					err = mgr.Stop(c, row)
					x()
					if err != nil {
						t.Error(err)
					}
				}
			}
		}
		db.Close()
	}()
	for i := 1; i <= 3; i++ {
		v, err := mgr.Start(ctx, session.Launch{Name: fmt.Sprintf("tab_%d", i), Executable: fixture, Dir: root})
		if err != nil {
			t.Fatal(err)
		}
		originals = append(originals, v)
	}
	h = newWorkspaceHarness(t, mgr)
	until := func(check func() bool) {
		t.Helper()
		timer := time.NewTimer(25 * time.Second)
		defer timer.Stop()
		for !check() {
			select {
			case msg := <-h.messages:
				h.send(msg)
			case <-timer.C:
				t.Fatalf("native timeout: status=%s err=%v", h.m.status, h.m.workspace.err)
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
		}
	}
	ready := func() bool { return h.m.workspace.conn != nil && !h.m.workspace.busy && h.m.workspace.pending == 0 }
	until(ready)
	for _, key := range []rune{'2', '3', '1'} {
		h.send(tea.KeyPressMsg{Code: key, Mod: tea.ModAlt})
		until(ready)
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyF6})
	for i, v := range h.m.sessions {
		if v.ID == originals[1].ID {
			h.m.cursor = i
		}
	}
	h.send(tea.KeyPressMsg{Code: tea.KeyDelete})
	until(func() bool { return h.m.sessionDeletion != nil && !h.m.sessionDeletion.loading })
	if d := h.m.sessionDeletion; d.err != nil || d.review == nil {
		t.Fatalf("native preview failed: %v", d.err)
	}
	h.send(tea.KeyPressMsg{Code: 'y', Text: "y"})
	until(func() bool { return h.m.sessionDeletion == nil || !h.m.sessionDeletion.busy })
	if d := h.m.sessionDeletion; d != nil {
		t.Fatalf("native deletion did not commit: %v", d.err)
	}
	until(func() bool { return len(h.m.sessions) == 2 && !h.m.listBusy && ready() })
	for _, key := range []rune{'1', '2', '3', 'j', 'k', 'p'} {
		h.send(tea.KeyPressMsg{Code: key, Mod: tea.ModAlt})
		until(ready)
		if h.m.workspace.tabs[h.m.workspace.active].session.ID == originals[1].ID {
			t.Fatalf("deleted original reachable via Alt+%c", key)
		}
	}
	deleted, err := mgr.DeletedSessions(ctx, []string{originals[1].ID})
	if err != nil || len(deleted) != 1 {
		t.Fatal("native deletion receipt absent", deleted, err)
	}
	h.run(h.m.openLaunchDialog())
	until(func() bool { return h.m.launch != nil })
	if got := h.m.launch.fields[0].Value(); got != "tab_2" {
		t.Fatalf("native deleted number not reused: %s", got)
	}
	t.Log("three native originals; middle Delete committed, Alt 1/2/3/J/K/P excludes deleted original; form reuses tab_2")
}
