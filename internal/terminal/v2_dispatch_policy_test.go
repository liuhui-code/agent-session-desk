package terminal

import (
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"
)

func TestV2CompletedResponseKeepsOwnerUntilOriginalWriteReturns(t *testing.T) {
	c := new(PSMuxV2View)
	op := &v2Operation{slot: 0, finished: true, consumed: true, dequeued: true, started: true}
	c.ops[0] = op
	c.releaseLocked(op)
	if c.ops[0] != op {
		t.Fatal("completed response released still-executing write owner")
	}
	op.writeEnded = true
	c.releaseLocked(op)
	if c.ops[0] != nil {
		t.Fatal("completed write owner did not retire")
	}
}

func TestV2MatchedControlAtSameClockTickPreventsProbeMiss(t *testing.T) {
	now := time.Now()
	c := &PSMuxV2View{healthState: "ready", healthWake: make(chan struct{}, 1), lastControl: now, responses: 1}
	op := &v2Operation{slot: 0, kind: v2Probe, id: 3, nonce: 3, automatic: true, consumed: true, dequeued: true, started: true, written: true, writeEnded: true, issuedAt: now, evidence: 1, done: make(chan struct{})}
	c.ops[0] = op
	c.probe = op
	c.controlEvidenceLocked(now)
	if e := c.expireProbeLocked(op, now.Add(5*time.Second)); e != nil || c.probeMisses != 0 || c.healthState != "ready" {
		t.Fatal("matched evidence was lost because its timestamp shared a clock tick")
	}
}

func TestV2UnsentRequestCannotAcquireResponseEvidence(t *testing.T) {
	for _, kind := range []v2OpKind{v2Probe, v2Checkpoint} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			c := &PSMuxV2View{scope: wirev2.ViewScope{Binding: [16]byte{1}}, seq: 1, epoch: 1, healthState: "ready", healthWake: make(chan struct{}, 1)}
			op := &v2Operation{slot: 0, id: 3, nonce: 3, kind: kind, done: make(chan struct{})}
			c.ops[0] = op
			var data []byte
			if kind == v2Probe {
				data = []byte(`{"schema":1,"type":"pong","request_id":3,"binding":"01000000000000000000000000000000","nonce":3}`)
			} else {
				c.pendingView = op
				data = []byte(`{"schema":1,"type":"checkpoint_result","request_id":3,"binding":"01000000000000000000000000000000","view_epoch":1,"seq":2}`)
			}
			if e := c.acceptControl(data); e == nil {
				t.Fatal("queued but unsent request accepted response evidence")
			}
			if c.responses != 0 || op.expected.Seq != 0 || op.value != nil {
				t.Fatal("rejected response acquired delivery evidence")
			}
			if !c.closed || c.firstErr == nil || !op.finished || op.err == nil || c.ops[0] != op {
				t.Fatal("protocol refusal did not fail the request while retaining its unretired owner")
			}
		})
	}
}
