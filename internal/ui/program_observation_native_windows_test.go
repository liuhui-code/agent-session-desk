//go:build windows

package ui

import (
	"context"
	_ "embed"
	"encoding/base64"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

//go:embed testdata/program-native.ps1
var nativeProgramScript string

type programProbeRequest chan programProbeState
type programProbeState struct {
	native               terminal.ProgramObservation
	mark, label, failure string
	text                 string
	items                []session.AttentionItem
	connected, focused   bool
}
type programProbeModel struct{ *Model }

func (m *programProbeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if reply, ok := msg.(programProbeRequest); ok {
		w := m.workspace
		s := programProbeState{native: w.screen.Program, connected: w.conn != nil && !w.busy, focused: w.focused, items: append([]session.AttentionItem(nil), m.attention.items...)}
		for i := 0; i < w.screen.RowCount(); i++ {
			row := w.screen.RowAt(i)
			for j := 0; j < row.RunCount(); j++ {
				s.text += row.RunAt(j).Text
			}
			s.text += "\n"
		}
		if w.err != nil {
			s.failure = w.err.Error()
		}
		if w.active >= 0 && w.active < len(w.tabs) {
			target := w.tabs[w.active].session
			s.mark = m.activityMark(target)
			s.label = m.programLabel(target)
		}
		reply <- s
		return m, nil
	}
	_, cmd := m.Model.Update(msg)
	return m, cmd
}
func TestWindowsNativeProgramSignalsReachSessionState(t *testing.T) {
	binary, bundle := os.Getenv("ASD_PROGRAM_TEST_BINARY"), os.Getenv("ASD_PROGRAM_TEST_BUNDLE")
	if binary == "" && bundle == "" {
		t.Skip("explicit isolated native program runtime required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()
	root := t.TempDir()
	id, _ := session.NewID()
	opts := backend.Options{Binary: binary, TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-prog-" + id[:12]}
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
	var encoded []byte
	for _, u := range utf16.Encode([]rune(nativeProgramScript)) {
		encoded = append(encoded, byte(u), byte(u>>8))
	}
	shell, e := mgr.Start(ctx, session.Launch{Name: "native-program", Executable: filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), Args: []string{"-NoLogo", "-NoProfile", "-EncodedCommand", base64.StdEncoding.EncodeToString(encoded)}, Dir: root, Env: []string{"ASD_PROGRAM_TEST_ROOT=" + root}})
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		c, x := context.WithTimeout(context.Background(), 10*time.Second)
		defer x()
		if e := mgr.Stop(c, shell); e != nil {
			t.Error("owned fixture cleanup", e)
		}
	}()
	model := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat"})
	defer model.Close()
	p := tea.NewProgram(&programProbeModel{model}, tea.WithInput(nil), tea.WithOutput(io.Discard), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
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
			t.Fatal("native UI state request timed out")
			return programProbeState{}
		}
	}
	until := func(name string, check func(programProbeState) bool) programProbeState {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
		var s programProbeState
		for time.Now().Before(deadline) {
			s = state()
			if check(s) {
				return s
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("%s: native=%+v mark=%q label=%q items=%d connected=%t failure=%s fixture=%q", name, s.native, s.mark, s.label, len(s.items), s.connected, s.failure, s.text)
		return s
	}
	phase := func(n string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(root, "phase-"+n+".ready"), nil, 0600); e != nil {
			t.Fatal(e)
		}
	}
	until("original native view connected", func(s programProbeState) bool { return s.connected })
	identity, e := os.ReadFile(filepath.Join(root, "identity.json"))
	if e != nil {
		t.Fatal(e)
	}
	phase("1")
	a := until("explicit working on unchanged screen", func(s programProbeState) bool {
		return s.native.Available && s.native.State == 2 && s.label == "working" && s.mark != ""
	})
	// No new report/output for longer than both quiet and snapshot freshness.
	// The original supervised stream must preserve its applied program report.
	time.Sleep(16 * time.Second)
	quiet := state()
	if quiet.label != "working" || quiet.mark == "" || quiet.native.Revision != a.native.Revision {
		t.Fatal("quiet work expired into idle/unknown", quiet)
	}
	phase("2")
	until("same plain text has real new output", func(s programProbeState) bool { return s.native.Output > a.native.Output && s.native.State == 2 })
	phase("3")
	waiting := until("blocked dominates another working task", func(s programProbeState) bool {
		return s.native.State == 3 && s.label == "waiting" && len(s.items) == 1 && s.items[0].TerminalReported
	})
	background, e := mgr.ObserveProgram(ctx, shell)
	if e != nil || !background.Available || background.State != 3 || background.Occurrence != waiting.native.Occurrence {
		t.Fatal("original-pane read-only format did not match stream evidence", background, e)
	}
	phase("4")
	until("repeat blocked keeps original reminder", func(s programProbeState) bool {
		return s.native.Revision > waiting.native.Revision && len(s.items) == 1 && s.items[0].ID == waiting.items[0].ID && s.native.Occurrence == waiting.native.Occurrence
	})
	phase("5")
	until("resume removes program waiting only", func(s programProbeState) bool {
		return s.native.State == 2 && s.label == "working" && len(s.items) == 0
	})
	phase("6")
	until("explicit idle", func(s programProbeState) bool { return s.native.State == 1 && s.label == "idle" && len(s.items) == 0 })
	phase("7")
	until("new prompt invalidates old tasks", func(s programProbeState) bool {
		return s.native.Source == 1 && s.native.State == 1 && len(s.items) == 0
	})
	next, e := os.ReadFile(filepath.Join(root, "identity.json"))
	if e != nil || string(identity) != string(next) {
		t.Fatal("original fixture identity changed")
	}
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
		t.Fatal("native UI did not quit normally")
	}
	phase("8")
	t.Log("original Session/Run/PowerShell retained; raw counters and program reports reached real Tea UI; quiet working, blocked priority/dedup, resumed and idle/prompt verified; no clipboard APIs")
}
