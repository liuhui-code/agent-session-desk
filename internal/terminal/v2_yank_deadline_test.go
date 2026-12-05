package terminal

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"
)

func TestConfirmedYankCannotWaitForeverForItsMissingEvent(t *testing.T) {
	c := new(PSMuxV2View)
	now := time.Now()
	op := &v2Operation{id: 7, copyInteraction: true}
	c.reserveOriginLocked(7)
	if e := c.confirmYankLocked(op, wirev2.CopyStateReply{HasYank: true, YankEventID: 9}); e != nil {
		t.Fatal(e)
	}
	next, e := c.yankDeadlineLocked(now, now.Add(time.Hour))
	if e != nil || next.After(now.Add(31*time.Second)) {
		t.Fatal("missing finite source deadline", e)
	}
	if _, e = c.yankDeadlineLocked(now.Add(31*time.Second), now.Add(time.Hour)); e == nil {
		t.Fatal("missing source never expired")
	}
	c.inputs.copyInteraction = true
	if yes, e := c.admitYankLocked(wirev2.ClipboardHeader{RequestID: 7, EventID: 9}); e != nil || !yes {
		t.Fatal("matching event did not retire source wait", e)
	}
	if _, e = c.yankDeadlineLocked(now.Add(time.Hour), now.Add(2*time.Hour)); e != nil {
		t.Fatal("old source deadline re-fired", e)
	}
}

func TestYankOriginsHaveFiniteSlotsAndNonYankResultsReturnThem(t *testing.T) {
	c := new(PSMuxV2View)
	for n := uint64(1); n <= 64; n++ {
		if !c.originCapacityLocked() {
			t.Fatal("early capacity")
		}
		c.reserveOriginLocked(n)
	}
	if c.originCapacityLocked() {
		t.Fatal("unbounded origin registry")
	}
	for n := uint64(1); n <= 64; n++ {
		if e := c.confirmYankLocked(&v2Operation{id: n, copyInteraction: true}, wirev2.CopyStateReply{HasYank: true}); e != nil {
			t.Fatal(e)
		}
	}
	if !c.originCapacityLocked() {
		t.Fatal("non-yank commands retained permissions")
	}
	c.reserveOriginLocked(65)
	if e := c.rejectOriginLocked(65); e != nil {
		t.Fatal(e)
	}
	if c.originLocked(65) != nil {
		t.Fatal("rejected original request retained slot")
	}
}
