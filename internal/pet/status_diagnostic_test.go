package pet

import (
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"testing"
)

// Metadata unavailability is SYNC; only confirmed stream failure projects LINK.
func TestPetStatusDiagnosticSeparatesObservationFromTransportFailure(t *testing.T) {
	for _, tc := range []struct {
		known bool
		want  string
	}{{true, "FREE"}, {false, "SYNC"}, {true, "FREE"}} {
		m := project(nil, tc.known)
		if m.Label() != tc.want || m.Count != 0 {
			t.Fatal(m, tc.want)
		}
		t.Logf("empty pending, known=%t -> %s", tc.known, m.Label())
	}
	a, b := liveItem("a", "approval"), liveItem("b", "question")
	b.TerminalAvailable = false
	m := project([]session.AttentionItem{a, b}, true)
	if m.Label() != "WAIT?" || m.Kind != Approval || m.Count != 2 {
		t.Fatal(m)
	}
	t.Log("one unreachable pending keeps reachable WAIT and count=2, with uncertainty")
}
