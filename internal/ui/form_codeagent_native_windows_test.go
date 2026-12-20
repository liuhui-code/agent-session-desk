//go:build windows

package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/store"
)

func TestWindowsCodeAgentQuestionThroughNativeTerminal(t *testing.T) {
	bundle := os.Getenv("ASD_PROGRAM_TEST_BUNDLE")
	if bundle == "" {
		t.Skip("explicit isolated native runtime required")
	}
	fixture, err := os.ReadFile("../formwatch/testdata/codeagent-question-synthetic.txt")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	root := t.TempDir()
	id, err := session.NewID()
	if err != nil {
		t.Fatal(err)
	}
	opts := backend.Options{TerminalBundle: bundle, RuntimeDir: filepath.Join(root, "runtime"), Namespace: "asd-question-" + id[:12]}
	b, err := backend.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	kind, location, err := backend.Location(opts)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, filepath.Join(root, "metadata.sqlite3"), strings.ToLower(kind+":"+location))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mgr := manager.New(b, db)
	if err = os.WriteFile(filepath.Join(root, "question.txt"), fixture, 0600); err != nil {
		t.Fatal(err)
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s, err := mgr.Start(ctx, session.Launch{Name: "Synthetic question", Executable: program, Dir: root,
		Args: []string{"-test.run=^TestWindowsCodeAgentQuestionFixtureProcess$"}, Env: []string{"ASD_SYNTHETIC_QUESTION_DIR=" + root}})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		stopCtx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		if err := mgr.Stop(stopCtx, s); err != nil {
			t.Error("owned fixture cleanup", err)
		}
	}()
	observations := make(chan session.AttentionSnapshot, 16)
	m := NewWithOptions(ctx, mgr, Options{SidebarMode: "flat", AttentionObserver: func(view session.AttentionSnapshot) {
		select {
		case observations <- view:
		default:
		}
	}})
	defer m.Close()
	p := tea.NewProgram(m, tea.WithInput(nil), tea.WithOutput(m.ObserveHostOutput(io.Discard)), tea.WithWindowSize(120, 32), tea.WithEnvironment([]string{"TERM=xterm-256color"}), tea.WithoutSignalHandler())
	ended := make(chan error, 1)
	go func() { _, err := p.Run(); ended <- err }()
	defer func() { p.Kill(); <-ended }()
	wait := func(check func(session.AttentionSnapshot) bool) {
		t.Helper()
		for {
			select {
			case view := <-observations:
				if check(view) {
					return
				}
			case <-ctx.Done():
				t.Fatal("native question observation deadline")
			}
		}
	}
	wait(func(view session.AttentionSnapshot) bool {
		return len(view.Items) == 1 && view.Items[0].Inferred && view.Items[0].Kind == "question" && sameRun(view.Items[0].Source, s)
	})
	if err := os.WriteFile(filepath.Join(root, "completed"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	wait(func(view session.AttentionSnapshot) bool {
		return len(view.Items) == 0 && sameRun(view.Stream.Source, s)
	})
}

func TestWindowsCodeAgentQuestionFixtureProcess(t *testing.T) {
	root := os.Getenv("ASD_SYNTHETIC_QUESTION_DIR")
	if root == "" {
		t.Skip("fixture child process only")
	}
	fixture, err := os.ReadFile(filepath.Join(root, "question.txt"))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(os.Stdout, strings.ReplaceAll(string(fixture), "\n", "\r\n"))
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(root, "completed")); err == nil {
			fmt.Fprint(os.Stdout, "\x1b[2J\x1b[H│ > Anything I can assist you with? │\r\n")
			time.Sleep(time.Until(deadline)) // Keep the original Run alive while the UI sees the new prompt.
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
}
