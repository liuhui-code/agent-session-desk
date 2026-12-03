package manager_test

import (
	"context"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/manager"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type passiveTerminal struct {
	*terminal
	target session.Session
	reads  int
}

func (p *passiveTerminal) SupportsFormObservation() bool { return true }
func (p *passiveTerminal) ObserveLiveForm(_ context.Context, s session.Session) (session.Preview, error) {
	p.target = s
	p.reads++
	return session.Preview{Text: "controlled visible grid"}, nil
}

func TestPassiveFormObservationDoesNotAccessStoreOrAlterRun(t *testing.T) {
	b := &passiveTerminal{terminal: &terminal{}}
	m := manager.New(b, nil) // any attempt to record/save would fail
	if !m.SupportsFormObservation() {
		t.Fatal("capability missing")
	}
	p, err := m.ObserveLiveForm(context.Background(), observed())
	if err != nil || p.Text != "controlled visible grid" || b.target != observed() || b.reads != 1 || b.starts != 0 || b.stops != 0 {
		t.Fatal("passive contract changed", p, err, b)
	}
	other := manager.New(&terminal{}, nil)
	if other.SupportsFormObservation() {
		t.Fatal("unsupported backend advertised")
	}
	if _, err := other.ObserveLiveForm(context.Background(), observed()); err == nil {
		t.Fatal("unsupported backend observed")
	}
}
