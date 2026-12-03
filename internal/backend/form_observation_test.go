package backend

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiveFormCaptureReadsOnlyOriginalVisibleGrid(t *testing.T) {
	b := newFake(t)
	s := startFake(t, b)
	text := "fixture output\n" + strings.Repeat("\n", 31)
	path := filepath.Join(t.TempDir(), "grid")
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASD_TEST_CAPTURE_FILE", path)
	before := len(commandLog(t))
	p, err := b.ObserveLiveForm(context.Background(), s)
	if err != nil || p.Text != text || p.Truncated {
		t.Fatal(p, err)
	}
	commands := commandLog(t)[before:]
	if len(commands) != 5 {
		t.Fatal("unexpected observation work", len(commands))
	}
	for _, args := range commands {
		read := false
		for _, a := range args {
			if a == "display-message" || a == "capture-pane" || a == "show-options" {
				read = true
			}
			for _, bad := range []string{"dump-state", "client-attach", "new-session", "send-keys", "resize-window", "copy-mode"} {
				if a == bad {
					t.Fatal("passive observation mutated state/read history", args)
				}
			}
		}
		if !read {
			t.Fatal("non-read command", args)
		}
		if strings.Contains(strings.Join(args, " "), "capture-pane") && (!hasArgPair(args, "-t", s.BackendID+":.%7") || !hasArgPair(args, "-S", "0") || !hasArgPair(args, "-E", "31")) {
			t.Fatal("capture not original pane", args)
		}
	}
}

func TestLiveFormCaptureRejectsIncompleteAndChangedEvidence(t *testing.T) {
	for _, mode := range []string{"oversize", "rows", "short-grid", "stale-run", "removed", "changed-geometry", "bad-geometry", "backend-error"} {
		t.Run(mode, func(t *testing.T) {
			b := newFake(t)
			s := startFake(t, b)
			switch mode {
			case "oversize", "rows":
				text := strings.Repeat("x", 17000)
				if mode == "rows" {
					text = strings.Repeat("x\n", 33)
				}
				p := filepath.Join(t.TempDir(), "capture")
				if err := os.WriteFile(p, []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
				t.Setenv("ASD_TEST_CAPTURE_FILE", p)
			case "stale-run":
				s.RunID = strings.Repeat("f", 32)
			case "removed":
				t.Setenv("ASD_TEST_PANE_REMOVED_DURING_CAPTURE", "1")
			case "changed-geometry":
				t.Setenv("ASD_TEST_FORM_GEOMETRY_AFTER_CAPTURE", "%7|0|120|31")
			case "bad-geometry":
				t.Setenv("ASD_TEST_FORM_GEOMETRY", "%7|0|120|201")
			case "backend-error":
				t.Setenv("ASD_TEST_BACKEND_FAIL", "capture-pane")
			}
			p, err := b.ObserveLiveForm(context.Background(), s)
			if mode == "oversize" {
				if err != nil || !p.Truncated || p.Text != "" {
					t.Fatal("partial output escaped", p, err)
				}
				return
			}
			if err == nil || p.Text != "" {
				t.Fatal("unverified observation escaped", p, err)
			}
		})
	}
}
