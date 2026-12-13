package pet

import (
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

func TestPetAggregatesSessionActivityWithHumanAttentionFirst(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name        string
		total, idle int
		items       []session.AttentionItem
		want        string
	}{
		{"empty", 0, 0, nil, "FREE"},
		{"all-idle", 3, 3, nil, "FREE"},
		{"one-working", 3, 2, nil, "RUN"},
		{"all-working-or-unknown", 3, 0, nil, "RUN"},
		{"waiting-over-running", 3, 2, []session.AttentionItem{liveItem("a", "approval")}, "WAIT"},
		{"waiting-over-idle", 3, 3, []session.AttentionItem{liveItem("b", "question")}, "WAIT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := session.AttentionSnapshot{Items: tc.items, ObservedAt: now, Freshness: session.ObservationFresh,
				Activity: session.SessionActivity{Total: tc.total, Idle: tc.idle, ValidUntil: now.Add(time.Second)}}
			m := projectObservation(view, now)
			if m.Label() != tc.want {
				t.Fatalf("got %s, want %s", m.Label(), tc.want)
			}
		})
	}
}

func TestIdleActivityExpiryDoesNotKeepPetFreeOrRenewObservation(t *testing.T) {
	now := time.Now()
	view := session.AttentionSnapshot{ObservedAt: now, Freshness: session.ObservationFresh,
		Activity: session.SessionActivity{Total: 2, Idle: 2, ValidUntil: now.Add(time.Second)}}
	m := projectObservation(view, now)
	m.Age(now.Add(time.Second))
	if m.Label() != "RUN" || m.observedAt != now {
		t.Fatal("expired idle retained or observation renewed", m)
	}
	if got := projectObservation(view, now.Add(time.Second)).Label(); got != "RUN" {
		t.Fatal(got)
	}
}

func TestRunningCaptionHasGlyphsAndUsesRunningPose(t *testing.T) {
	for _, ch := range "RUN" {
		if glyphs[ch] == ([7]string{}) {
			t.Fatalf("missing glyph %c", ch)
		}
	}
	m := Model{Kind: Running}
	m.Tick()
	if m.Cell() != 0 || m.Label() != "RUN" {
		t.Fatal("running used an idle blink or waiting pose", m)
	}
	for _, dpi := range []int{96, 144, 192, 384} {
		tokens := ui.PetDesignAtDPI(dpi)
		if (len(m.Label())*6-1)*tokens.CaptionScale > tokens.CaptionWidth {
			t.Fatal("running caption overflow", dpi)
		}
	}
}
