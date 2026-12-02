package ui

import (
	"errors"
	"reflect"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Characterizes today's failure projection; not acceptance of LINK flapping.
// Revise this diagnostic when a separate freshness/connection policy is accepted.
func TestAttentionStatusDiagnosticSingleFailedRefreshChangesKnownWithoutStreamFailure(t *testing.T) {
	h, _ := attentionUIFixture(t)
	w := h.m.workspace
	conn, source, active := w.conn, w.streamSource, w.active
	var observed []bool
	h.m.attentionObserver = func(items []session.AttentionItem, known bool) {
		observed = append(observed, known)
		if len(items) != 0 {
			t.Fatal("synthetic empty observation gained pending items")
		}
	}
	for _, err := range []error{nil, errors.New("synthetic refresh failure"), nil} {
		h.send(sessionsMsg{generation: h.m.listGeneration, sessions: sampleSessions(), err: err})
		if w.conn != conn || w.err != nil || w.active != active || !sameRun(w.streamSource, source) || w.streamSource.BackendID != source.BackendID {
			t.Fatal("diagnostic changed original stream identity", w.err)
		}
	}
	if !reflect.DeepEqual(observed, []bool{true, false, true}) {
		t.Fatal(observed)
	}
	t.Log("observer known: true -> false -> true; original terminal connection, source and active tab unchanged")
}
