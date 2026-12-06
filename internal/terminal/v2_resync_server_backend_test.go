//go:build !windows

package terminal_test

import (
	"errors"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestNativeResyncServerBoundsRecoveryAndDoesNotCreditStaleACK(t *testing.T) {
	for _, test := range []string{"recovery-limit", "stale-ack"} {
		t.Run(test, func(t *testing.T) {
			f, plain, prior := lineFixture(t, 120, 32)
			ackFirst(t, plain, prior)
			socket, r := endpointSocket(t, f)
			d, b, v, budget := bindEndpointFeatures(t, f, socket, r, resyncFeatures)
			defer v.Release()
			send := func(id uint64, payload []byte, e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
				sendEndpointMessage(t, socket, id, payload)
			}
			ack, e := wirev2.EncodeViewAcknowledgement(2, b.Scope.Binding, 1, 1)
			send(2, ack, e)
			ack, e = wirev2.EncodeViewAcknowledgement(3, b.Scope.Binding, 1, 1)
			send(3, ack, e)
			epoch, seq, id := uint64(1), uint64(1), uint64(4)
			recoveries := 2
			if test == "stale-ack" {
				recoveries = 1
			}
			for i := 0; i < recoveries; i++ {
				data, e := wirev2.EncodeViewResyncRequest(id, b.Scope.Binding, epoch, seq)
				send(id, data, e)
				id++
				m, e := d.Next(r)
				if e != nil {
					t.Fatal(e)
				}
				result, e := wirev2.DecodeViewResyncResult(m.Data)
				if e != nil || result.RequestID != id-1 || result.Binding != b.Scope.Binding || result.Epoch <= epoch || result.Seq <= seq {
					t.Fatal("server recovery result not fresh", e)
				}
				m, e = d.Next(r)
				if e != nil {
					t.Fatal(e)
				}
				next, e := wirev2.DecodeView(m.Data, b.Scope, budget)
				if e != nil {
					t.Fatal(e)
				}
				h := next.Header()
				if h.Delta || h.Epoch != result.Epoch || h.Seq != result.Seq {
					t.Fatal("not a fresh full checkpoint")
				}
				next.Release()
				epoch, seq = h.Epoch, h.Seq
			}
			want := "resync-order"
			if test == "stale-ack" {
				ack, e = wirev2.EncodeViewAcknowledgement(id, b.Scope.Binding, 1, 1)
				send(id, ack, e)
				id++
				data, e := wirev2.EncodeViewUpdateRequest(id, b.Scope.Binding, epoch, seq)
				send(id, data, e)
				want = "update-baseline"
			} else {
				data, e := wirev2.EncodeViewResyncRequest(id, b.Scope.Binding, epoch, seq)
				send(id, data, e)
			}
			m, e := d.Next(r)
			if e != nil {
				t.Fatal("bounded rejection record absent", e)
			}
			failure, yes := wirev2.DecodeEndpointFailure(m.Data)
			var detail *wirev2.Error
			if !yes || !errors.As(failure, &detail) || detail.Reason != want {
				t.Fatal("server failed to enforce recovery/credit contract", failure)
			}
			socket.Close()
			lineWrite(t, f, plain, `printf '\033[1;1HRESYNC_PEER_SURVIVES'`, "RESYNC_PEER_SURVIVES")
		})
	}
}
