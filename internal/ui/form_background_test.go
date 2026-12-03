package ui

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/formwatch"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type passiveFormFixture struct {
	*attentionFixture
	text    string
	calls   atomic.Int32
	cleared atomic.Bool
	targets []string
}

func (s *passiveFormFixture) SupportsFormObservation() bool { return true }
func (s *passiveFormFixture) ObserveLiveForm(_ context.Context, target session.Session) (session.Preview, error) {
	s.calls.Add(1)
	s.targets = append(s.targets, target.ID)
	if target.ID != sampleSessions()[1].ID || s.cleared.Load() {
		return session.Preview{}, nil
	}
	return session.Preview{Text: s.text}, nil
}

func passiveModel(t *testing.T) (*Model, *passiveFormFixture) {
	t.Helper()
	s := &passiveFormFixture{attentionFixture: &attentionFixture{}}
	m := testModel(t, s)
	m.workspace.conn = &workspaceStream{closed: make(chan struct{})}
	m.workspace.streamSource = m.sessions[0]
	return m, s
}

func TestPassiveFormWorkerHasBoundedFairReadsAndInputPriority(t *testing.T) {
	m, s := passiveModel(t)
	for i := 2; i < 5; i++ {
		next := m.sessions[1]
		next.ID = fmt.Sprintf("session-%d", i)
		next.RunID = next.ID + "-run"
		next.BackendID = next.ID + "-pane"
		m.sessions = append(m.sessions, next)
	}
	first := map[string]bool{}
	for range 4 {
		start := len(s.targets)
		cmd := m.sampleForms()
		if cmd == nil || m.sampleForms() != nil {
			t.Fatal("worker missing or unbounded concurrent sampling")
		}
		r := cmd().(formReceipt)
		if len(s.targets)-start > 2 || len(r.samples) > 2 {
			t.Fatal("unbounded read/receipt")
		}
		first[s.targets[start]] = true
		m.acceptFormReceipt(r)
	}
	if len(first) != 4 {
		t.Fatal("some peers never received the full-deadline slot", first)
	}
	m.workspace.pending = 1
	if m.sampleForms() != nil {
		t.Fatal("passive reads competed with accepted input")
	}
	m.workspace.pending = 0
	m.attaching = true
	if m.sampleForms() != nil {
		t.Fatal("auxiliary attach sampled")
	}
}

func TestPassiveFormReceiptRejectsOldViewRunDuplicateAndExpired(t *testing.T) {
	m, _ := passiveModel(t)
	obs := formwatch.ScanVisible(realCodexVisible(t, "question"))
	if !obs.Found {
		t.Fatal("fixture not recognized")
	}
	s := m.sessions[1]
	now := time.Now()
	r := formReceipt{generation: 1, workspace: m.workspace.generation, samples: []formSample{{source: s, observation: obs, at: now}}}
	m.attention.sampling = formSampling{busy: true, generation: 1}
	m.workspace.generation++
	m.acceptFormReceipt(r)
	if m.attention.sampling.busy || len(m.attention.forms.Items(m.sessions)) != 0 {
		t.Fatal("old view receipt escaped")
	}
	r.workspace = m.workspace.generation
	r.samples[0].source.RunID = "old-run"
	m.attention.sampling.busy = true
	m.acceptFormReceipt(r)
	if len(m.attention.forms.Items(m.sessions)) != 0 {
		t.Fatal("old Run observed")
	}
	r.samples[0].source = s
	r.samples[0].at = now.Add(-session.AttentionFreshFor)
	m.attention.sampling.busy = true
	m.acceptFormReceipt(r)
	if len(m.attention.forms.Items(m.sessions)) != 0 {
		t.Fatal("expired receipt observed")
	}
	// A duplicate completion cannot advance stability for a finished worker.
	r.samples[0].at = now.Add(-time.Second)
	m.attention.sampling.busy = true
	m.acceptFormReceipt(r)
	r.samples[0].at = now
	m.acceptFormReceipt(r)
	if len(m.attention.items) != 0 {
		t.Fatal("duplicate worker callback became a stable form")
	}
	m.attention.sampling.busy = true
	m.acceptFormReceipt(r)
	if len(m.attention.items) != 1 || m.attention.items[0].Source.RunID != s.RunID {
		t.Fatal("new valid observation missed")
	}
}

func realCodexVisible(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../formwatch/testdata/codex-0.173.0-" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Layout struct {
			Rows []terminal.Row `json:"rows_v2"`
		} `json:"layout"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	var text strings.Builder
	for _, row := range f.Layout.Rows {
		for _, r := range row.Runs {
			text.WriteString(r.Text)
		}
		text.WriteByte('\n')
	}
	return text.String()
}

func TestUnopenedBackgroundCodexFormIsObservedWithoutSwitchingOrInput(t *testing.T) {
	h, base := attentionUIFixture(t)
	s := &passiveFormFixture{attentionFixture: base, text: realCodexVisible(t, "question")}
	h.m.service = s
	active, conn := h.m.workspace.active, h.m.workspace.conn
	h.until(func() bool { return len(h.m.attention.items) == 1 })
	item := h.m.attention.items[0]
	if !item.Inferred || item.Source.ID != sampleSessions()[1].ID || h.m.workspace.active != active || h.m.workspace.conn != conn {
		t.Fatal("background observation changed focus or target", item)
	}
	if s.calls.Load() < 2 {
		t.Fatal("transient frame became pending")
	}
	s.cleared.Store(true)
	h.until(func() bool { return len(h.m.attention.items) == 0 })
	base.mu.Lock()
	defer base.mu.Unlock()
	for _, stream := range base.streams {
		stream.mu.Lock()
		defer stream.mu.Unlock()
		for _, w := range stream.writes {
			if strings.HasPrefix(w, "text:") || strings.HasPrefix(w, "key:") || strings.HasPrefix(w, "paste:") {
				t.Fatal("observation answered a form", w)
			}
		}
	}
}
