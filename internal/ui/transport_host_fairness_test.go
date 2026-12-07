package ui

import (
	"bytes"
	"context"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

type heldHostOutput struct {
	armed                   atomic.Bool
	ready, entered, release chan struct{}
	readyOnce, holdOnce     sync.Once
	raw                     bool
	mu                      sync.Mutex
	written                 bytes.Buffer
}

const hostReadyText = "ASD_HOST_VIEW_READY"
const hostRawOne = "\x1b]2;ASD_PUBLIC_RAW_ONE\x07"
const hostRawTwo = "\x1b]2;ASD_PUBLIC_RAW_TWO\x07"

func (s *heldHostOutput) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte(hostReadyText)) {
		s.readyOnce.Do(func() { close(s.ready) })
	}
	if s.armed.Load() && (!s.raw || bytes.Contains(p, []byte(hostRawOne))) {
		s.holdOnce.Do(func() { close(s.entered); <-s.release })
	}
	s.mu.Lock()
	s.written.Write(p)
	s.mu.Unlock()
	return len(p), nil
}

// Actual pinned Program/renderer and ASD launch form. A physical Write stays
// inside the original call until cleanup; no asynchronous stdout substitute,
// fake early completion, user terminal, clipboard, or Windows claim.
func TestWorkspaceFormProgressesWhileOriginalHostWriteIsBlocked(t *testing.T) {
	if os.Getenv("ASD_V2_HOST_FAIRNESS") != "1" {
		t.Skip("explicit deterministic slow-host regression")
	}
	for _, raw := range []bool{false, true} {
		name := "view"
		if raw {
			name = "raw"
		}
		t.Run(name, func(t *testing.T) {
			m := New(context.Background(), &workspaceFixture{})
			m.width, m.height = 191, 69
			m.openLaunchDialog()
			m.launch.fields[0].SetValue(hostReadyText)
			sink := &heldHostOutput{ready: make(chan struct{}), entered: make(chan struct{}), release: make(chan struct{}), raw: raw}
			p := tea.NewProgram(&hostBudgetModel{m}, tea.WithOutput(m.ObserveHostOutput(sink)), tea.WithInput(nil), tea.WithWindowSize(191, 69), tea.WithoutSignalHandler(), tea.WithEnvironment([]string{"TERM=xterm-256color"}))
			ended := make(chan error, 1)
			go func() { _, err := p.Run(); ended <- err }()
			var releaseOnce sync.Once
			release := func() { releaseOnce.Do(func() { close(sink.release) }) }
			defer func() { release(); p.Kill(); <-ended; m.Close() }()
			select {
			case <-sink.ready:
			case <-time.After(3 * time.Second):
				t.Fatal("actual form frame never reached host")
			}
			sink.armed.Store(true)
			receipts := make(chan time.Duration, 2)
			if raw {
				p.Send(tea.Raw(hostRawOne)())
			} else {
				p.Send(hostBudgetInput{time.Now(), receipts})
				select {
				case <-receipts:
				case <-time.After(time.Second):
					t.Fatal("first edit missing")
				}
			}
			select {
			case <-sink.entered:
			case <-time.After(3 * time.Second):
				t.Fatal("original host Write hold not established")
			}
			sent := make(chan struct{})
			go func() {
				if raw {
					p.Send(tea.Raw(hostRawTwo)())
				}
				for range 2 {
					p.Send(hostBudgetInput{time.Now(), receipts})
				}
				close(sent)
			}()
			for i := range 2 {
				select {
				case delay := <-receipts:
					t.Logf("original %s host Write held; form input %d Update=%s", name, i, delay)
				case <-time.After(250 * time.Millisecond):
					t.Fatal("successive form Update waited for original host Write", i)
				}
			}
			select {
			case <-sent:
			case <-time.After(time.Second):
				t.Fatal("ordered event submission stuck")
			}
			// Release only after the independent form response was observed.
			// Confirm non-replaceable Raw bytes really leave once and in order.
			release()
			if raw {
				until := time.Now().Add(time.Second)
				for {
					sink.mu.Lock()
					wire := sink.written.String()
					sink.mu.Unlock()
					if strings.Contains(wire, hostRawTwo) {
						if strings.Count(wire, hostRawOne) != 1 || strings.Count(wire, hostRawTwo) != 1 || strings.Index(wire, hostRawOne) > strings.Index(wire, hostRawTwo) {
							t.Fatal("raw effects reordered or repeated")
						}
						break
					}
					if time.Now().After(until) {
						t.Fatal("accepted raw output did not finish after original Write returned")
					}
					time.Sleep(time.Millisecond)
				}
			}
		})
	}
}

func TestWorkspaceRawLimitKeepsOriginalWriteAndRejectsUnsentBytes(t *testing.T) {
	if os.Getenv("ASD_V2_HOST_FAIRNESS") != "1" {
		t.Skip("explicit deterministic slow-host regression")
	}
	m := New(context.Background(), &workspaceFixture{})
	m.width, m.height = 191, 69
	m.openLaunchDialog()
	m.launch.fields[0].SetValue(hostReadyText)
	sink := &heldHostOutput{ready: make(chan struct{}), entered: make(chan struct{}), release: make(chan struct{}), raw: true}
	p := tea.NewProgram(&hostBudgetModel{m}, tea.WithOutput(m.ObserveHostOutput(sink)), tea.WithInput(nil), tea.WithWindowSize(191, 69), tea.WithoutSignalHandler(), tea.WithEnvironment([]string{"TERM=xterm-256color"}))
	finished := make(chan struct{})
	var runErr error
	go func() { _, runErr = p.Run(); close(finished) }()
	var once sync.Once
	release := func() { once.Do(func() { close(sink.release) }) }
	defer func() { release(); p.Kill(); <-finished; m.Close() }()
	select {
	case <-sink.ready:
	case <-time.After(3 * time.Second):
		t.Fatal("actual initial form not written")
	}
	sink.armed.Store(true)
	p.Send(tea.Raw(hostRawOne)())
	select {
	case <-sink.entered:
	case <-time.After(time.Second):
		t.Fatal("original raw Write hold missing")
	}
	oversized := "ASD_OVERSIZED_RAW_" + strings.Repeat("p", 512<<10)
	p.Send(tea.Raw(oversized)())
	select {
	case <-finished:
		t.Fatal("Run retired while original host Write still owned bytes")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case <-finished:
		if runErr == nil || !strings.Contains(runErr.Error(), "output limit") {
			t.Fatal("raw overflow did not surface its own error", runErr)
		}
	case <-time.After(time.Second):
		t.Fatal("oversized queued Raw was neither refused nor bounded")
	}
	sink.mu.Lock()
	wire := sink.written.String()
	sink.mu.Unlock()
	if strings.Count(wire, hostRawOne) != 1 || strings.Contains(wire, "ASD_OVERSIZED_RAW_") {
		t.Fatal("original bytes repeated or rejected Raw reached host")
	}
}
