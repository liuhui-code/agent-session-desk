package backend

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type rangeCapturer interface {
	CaptureRange(context.Context, session.Session, int, int) (session.Preview, error)
}

func TestRangeCaptureTargetsOriginalAndBoundsTheRequestedRows(t *testing.T) {
	b := newFake(t)
	s := startFake(t, b)
	before := len(commandLog(t))
	c, ok := any(b).(rangeCapturer)
	if !ok {
		t.Fatal("backend does not support bounded range capture")
	}
	p, err := c.CaptureRange(context.Background(), s, -5, 2)
	if err != nil || p.Text != "fixture output\n" {
		t.Fatalf("range capture: %+v %v", p, err)
	}
	captures := 0
	for _, args := range commandLog(t)[before:] {
		for _, a := range args {
			switch a {
			case "resize-window", "send-keys", "paste-buffer", "select-pane", "attach-session", "new-session", "kill-session":
				t.Fatalf("range read mutated terminal: %v", args)
			}
			if a == "capture-pane" {
				captures++
				if !hasArgPair(args, "-t", s.BackendID+":.%7") || !hasArgPair(args, "-S", "-5") || !hasArgPair(args, "-E", "2") {
					t.Fatalf("wrong target/range: %v", args)
				}
			}
		}
	}
	if captures != 1 {
		t.Fatalf("captures=%d", captures)
	}
}

func TestRangeCaptureRejectsInvalidBoundsBeforeAnyBackendCommand(t *testing.T) {
	b := newFake(t)
	s := startFake(t, b)
	before := len(commandLog(t))
	for _, p := range [][2]int{{-2001, -1}, {0, 2000}, {-2000, 0}, {2, 1}, {int(^uint(0) >> 1), int(^uint(0) >> 1)}} {
		if _, err := b.CaptureRange(context.Background(), s, p[0], p[1]); err == nil {
			t.Fatalf("accepted invalid range %v", p)
		}
	}
	if len(commandLog(t)) != before {
		t.Fatal("invalid range touched backend")
	}
}

func TestRangeCaptureDiscardsChangedOriginalAndHonorsByteBudget(t *testing.T) {
	for _, mode := range []string{"stale-run", "changed-command", "changed-metadata", "removed-pane", "oversize", "too-many-rows", "backend-failure"} {
		t.Run(mode, func(t *testing.T) {
			b := newFake(t)
			s := startFake(t, b)
			switch mode {
			case "stale-run":
				s.RunID = strings.Repeat("f", 32)
			case "changed-command":
				s.Command += ".different"
			case "changed-metadata":
				raw, err := os.ReadFile(os.Getenv("ASD_TEST_BACKEND_STATE"))
				if err != nil {
					t.Fatal(err)
				}
				var state fakeState
				if err = json.Unmarshal(raw, &state); err != nil {
					t.Fatal(err)
				}
				r, err := decodeRecord(state.Name, state.Metadata)
				if err != nil {
					t.Fatal(err)
				}
				r.PaneID = "%8"
				changed, err := encodeRecord(r)
				if err != nil {
					t.Fatal(err)
				}
				t.Setenv("ASD_TEST_METADATA_AFTER_CAPTURE", changed)
			case "removed-pane":
				t.Setenv("ASD_TEST_PANE_REMOVED_DURING_CAPTURE", "1")
			case "oversize", "too-many-rows":
				text := strings.Repeat("中文", MaxPreviewBytes)
				if mode == "too-many-rows" {
					text = "one\ntwo\nthree\n"
				}
				p := filepath.Join(t.TempDir(), "text")
				if err := os.WriteFile(p, []byte(text), 0600); err != nil {
					t.Fatal(err)
				}
				t.Setenv("ASD_TEST_CAPTURE_FILE", p)
			case "backend-failure":
				t.Setenv("ASD_TEST_BACKEND_FAIL", "capture-pane")
			}
			p, err := b.CaptureRange(context.Background(), s, 0, 1)
			if mode == "oversize" {
				if err != nil || !p.Truncated || len(p.Text) > MaxPreviewBytes || !utf8.ValidString(p.Text) {
					t.Fatalf("invalid byte bound: %d %+v %v", len(p.Text), p.Truncated, err)
				}
				return
			}
			if err == nil || p.Text != "" {
				t.Fatalf("unverified range escaped: %+v %v", p, err)
			}
		})
	}
}
