//go:build windows

package ui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"encoding/base64"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

func TestWindowsOrdinaryPowerShellQuietDotAndOutputActivity(t *testing.T) {
	bundle := os.Getenv("ASD_PROGRAM_TEST_BUNDLE")
	if bundle == "" {
		t.Skip("explicit isolated native bundle required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	root := t.TempDir()
	id, _ := session.NewID()
	opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-quiet-" + id[:12]}
	b, e := backend.New(opts)
	if e != nil {
		t.Fatal(e)
	}
	kind, location, e := backend.Location(opts)
	if e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	mgr := manager.New(b, db)
	script := `function global:prompt { "Q> " }; "QUIET_PUBLIC_2718"`
	var bytes []byte
	for _, u := range utf16.Encode([]rune(script)) {
		bytes = append(bytes, byte(u), byte(u>>8))
	}
	source, e := mgr.Start(ctx, session.Launch{Name: "ordinary-quiet", Executable: filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), Args: []string{"-NoLogo", "-NoProfile", "-NoExit", "-EncodedCommand", base64.StdEncoding.EncodeToString(bytes)}, Dir: root})
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 10*time.Second)
		defer x()
		if e := mgr.Stop(c, source); e != nil {
			t.Error("owned quiet fixture cleanup", e)
		}
	}()
	m := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat"})
	defer m.Close()
	p := tea.NewProgram(&programProbeModel{m}, tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	ended := make(chan error, 1)
	go func() { _, e := p.Run(); ended <- e }()
	normal := false
	defer func() {
		if !normal {
			p.Kill()
			<-ended
		}
	}()
	state := func() programProbeState {
		t.Helper()
		q := make(programProbeRequest, 1)
		p.Send(q)
		select {
		case s := <-q:
			return s
		case <-time.After(time.Second):
			t.Fatal("quiet UI probe timed out")
			return programProbeState{}
		}
	}
	until := func(name string, check func(programProbeState) bool) programProbeState {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		var s programProbeState
		for time.Now().Before(deadline) {
			s = state()
			if check(s) {
				return s
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("%s: native=%+v label=%q mark=%q connected=%t failure=%s", name, s.native, s.label, s.mark, s.connected, s.failure)
		return s
	}
	quiet := until("ordinary PowerShell quiet uses dot without native idle", func(s programProbeState) bool {
		return s.connected && strings.Contains(s.text, "QUIET_PUBLIC_2718") && s.native.Available && s.native.State == 0 && s.label == "quiet" && s.mark == m.tokens.activityIdle
	})
	p.Send(tea.PasteMsg{Content: `"QUIET_OUTPUT_3141"`})
	p.Send(tea.KeyPressMsg{Code: tea.KeyEnter})
	until("new ordinary output spins", func(s programProbeState) bool {
		return s.native.Output > quiet.native.Output && s.label == "output" && s.mark != m.tokens.activityIdle && strings.Contains(s.text, "QUIET_OUTPUT_3141")
	})
	until("quiet returns to neutral dot", func(s programProbeState) bool {
		return s.native.State == 0 && s.label == "quiet" && s.mark == m.tokens.activityIdle && len(s.items) == 0
	})
	p.Send(tea.KeyPressMsg{Code: tea.KeyF6})
	until("management focus", func(s programProbeState) bool { return !s.focused })
	p.Send(tea.KeyPressMsg{Code: 'q', Text: "q"})
	select {
	case e := <-ended:
		normal = true
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("quiet UI did not quit normally")
	}
	t.Log("actual ordinary PowerShell, no OSC status/hook: output -> quiet dot -> new output activity -> quiet dot; native program State remained unknown; original Session/Run retained; no clipboard APIs")
}
