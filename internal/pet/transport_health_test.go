package pet

import (
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestObservationSilenceCannotInventTransportFailure(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name string
		view session.AttentionSnapshot
		want string
	}{
		{"bounded-frame-recovery", session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationFresh, Stream: session.StreamObservation{Health: session.StreamSynchronizing}}, "SYNC"},
		{"never-observed", session.AttentionSnapshot{}, "SYNC"},
		{"expired-metadata-with-connected-stream", session.AttentionSnapshot{ObservedAt: now.Add(-session.AttentionFreshFor), Freshness: session.ObservationFresh, Stream: session.StreamObservation{Health: session.StreamConnected}}, "SYNC"},
		{"confirmed-failed-stream", session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationFresh, Stream: session.StreamObservation{Health: session.StreamFailed}}, "LINK"},
		{"temporarily-stale-metadata", session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationStale, Stream: session.StreamObservation{Health: session.StreamConnected}}, "FREE?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := projectObservation(tc.view, now)
			if got := m.Label(); got != tc.want {
				t.Fatalf("projection=%s want=%s", got, tc.want)
			}
			m.Age(now.Add(2 * session.AttentionFreshFor))
			want := "SYNC"
			if tc.view.Stream.Health == session.StreamFailed {
				want = "LINK"
			}
			if got := m.Label(); got != want {
				t.Fatalf("paint aging=%s want=%s", got, want)
			}
			if !m.observedAt.Equal(tc.view.ObservedAt) {
				t.Fatal("paint renewed metadata timestamp")
			}
		})
	}
}

func TestSyncCaptionUsesExistingGeometryAndDoesNotGrantNavigation(t *testing.T) {
	for _, ch := range "SYNC" {
		if glyphs[ch] == ([7]string{}) {
			t.Fatalf("missing caption glyph %c", ch)
		}
	}
	for _, dpi := range []int{96, 144, 192, 384} {
		tokens := ui.PetDesignAtDPI(dpi)
		if (len("SYNC")*6-1)*tokens.CaptionScale > tokens.CaptionWidth {
			t.Fatal("caption overflow", dpi)
		}
	}
	item := liveItem("expired", "question")
	view := session.AttentionSnapshot{Items: []session.AttentionItem{item}, ObservedAt: time.Now().Add(-2 * session.AttentionFreshFor), Freshness: session.ObservationFresh}
	var requests []Activation
	c := NewCompanion(func(a Activation) { requests = append(requests, a) })
	c.Publish(view)
	c.Activate()
	if len(requests) != 1 || requests[0] != (Activation{}) {
		t.Fatal("unavailable metadata granted navigation")
	}
	if m := projectObservation(view, time.Now()); m.Label() != "WAIT?" || m.Count != 1 {
		t.Fatal("unavailable observation hid pending", m)
	}
}
