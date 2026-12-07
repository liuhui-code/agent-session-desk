package ui

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

type failingHostOutput struct {
	ready    chan struct{}
	attempts atomic.Int32
	short    bool
}

var errPublicHostWrite = errors.New("ASD controlled original host write failure")

func (w *failingHostOutput) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte(hostReadyText)) {
		select {
		case <-w.ready:
		default:
			close(w.ready)
		}
	}
	if bytes.Contains(p, []byte(hostRawOne)) {
		w.attempts.Add(1)
		if w.short {
			return len(p) - 1, nil
		}
		return 0, errPublicHostWrite
	}
	return len(p), nil
}

// Error and partial original writes terminate rather than replaying terminal
// side effects. This uses an isolated memory sink, never a user's terminal.
func TestWorkspaceHostWriteFailureKeepsFirstCauseAndDoesNotReplay(t *testing.T) {
	if os.Getenv("ASD_V2_HOST_FAIRNESS") != "1" {
		t.Skip("explicit controlled host output regression")
	}
	for _, short := range []bool{false, true} {
		name := "error"
		if short {
			name = "short"
		}
		t.Run(name, func(t *testing.T) {
			m := New(context.Background(), &workspaceFixture{})
			m.width, m.height = 191, 69
			m.openLaunchDialog()
			m.launch.fields[0].SetValue(hostReadyText)
			sink := &failingHostOutput{ready: make(chan struct{}), short: short}
			p := tea.NewProgram(&hostBudgetModel{m}, tea.WithOutput(sink), tea.WithInput(nil), tea.WithWindowSize(191, 69), tea.WithoutSignalHandler(), tea.WithEnvironment([]string{"TERM=xterm-256color"}))
			done := make(chan struct{})
			var runErr error
			go func() { _, runErr = p.Run(); close(done) }()
			defer func() { p.Kill(); <-done; m.Close() }()
			select {
			case <-sink.ready:
			case <-time.After(3 * time.Second):
				t.Fatal("initial frame not written")
			}
			p.Send(tea.Raw(hostRawOne)())
			select {
			case <-done:
				want := errPublicHostWrite
				if short {
					want = io.ErrShortWrite
				}
				if !errors.Is(runErr, want) || strings.Contains(runErr.Error(), "output limit") {
					t.Fatal("original cause lost", runErr)
				}
				if sink.attempts.Load() != 1 {
					t.Fatal("original side effect replayed", sink.attempts.Load())
				}
			case <-time.After(time.Second):
				t.Fatal("failed original output was ignored or shutdown did not join")
			}
		})
	}
}
