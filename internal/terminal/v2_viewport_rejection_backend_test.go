//go:build !windows

package terminal_test

import (
	"fmt"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2ViewportNativeRejectsStaleOrUnselectedMutationWithoutResize(t *testing.T) {
	for _, name := range []string{"stale-baseline", "unselected-feature", "checkpoint-during-assembly"} {
		t.Run(name, func(t *testing.T) {
			f := endpointFixture(t)
			endpointShellMarker(t, f, `ASD_VIEWPORT_GUARD_PID=$$; printf '\033[2J\033[HGUARD_READY\n'`, "GUARD_READY")
			conn, reader := endpointSocket(t, f)
			features := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.Viewport
			if name == "unselected-feature" {
				features &^= wirev2.Viewport
			}
			d, b, first, _ := bindEndpointFeatures(t, f, conn, reader, features)
			defer first.Release()
			h := first.Header()
			sendEndpointMessage(t, conn, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%x","view_epoch":%d,"seq":%d}`, b.Scope.Binding, h.Epoch, h.Seq)))
			epoch := h.Epoch
			if name == "stale-baseline" {
				epoch++
			}
			budget := new(wirev2.ViewBudget)
			input, e := wirev2.NewViewportInput(3, b.Scope.Binding, 191, 69, epoch, h.Seq, budget)
			if e != nil {
				t.Fatal(e)
			}
			defer input.Release()
			if e = input.AssignSequence(1); e != nil {
				t.Fatal(e)
			}
			data := input.Bytes()
			flags := wirev2.First | wirev2.Last
			part := data
			if name == "checkpoint-during-assembly" {
				flags = wirev2.First
				part = data[:len(data)/2]
			}
			if e = wirev2.WriteRecord(conn, wirev2.Record{Kind: wirev2.Input, Flags: flags, ID: 3, Total: uint32(len(data)), Data: part}); e != nil {
				t.Fatal(e)
			}
			if name == "checkpoint-during-assembly" {
				sendEndpointMessage(t, conn, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%x","nonce":934}`, b.Scope.Binding)))
				m, e := d.Next(reader)
				if e != nil {
					t.Fatal(e)
				}
				if pong, e := wirev2.DecodePong(m.Data); e != nil || pong.Nonce != 934 {
					t.Fatal("partial mutation blocked safe control")
				}
				sendEndpointMessage(t, conn, 5, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":5,"binding":"%x"}`, b.Scope.Binding)))
			}
			m, e := d.Next(reader)
			if e != nil {
				t.Fatal("missing native refusal", e)
			}
			if failure, ok := wirev2.DecodeEndpointFailure(m.Data); !ok || failure == nil {
				t.Fatal("unsafe mutation not refused")
			}
			conn.Close()
			dims := string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_width}x#{pane_height}"))
			// No other size client remains; close may recompute the original window but
			// no rejected 191x69 request may become the authority.
			if dims == "191x69\n" {
				t.Fatal("refused mutation resized native pane")
			}
			endpointShellMarker(t, f, `test "$$" = "$ASD_VIEWPORT_GUARD_PID" && printf '\033[HGUARD_ORIGINAL\n'`, "GUARD_ORIGINAL")
		})
	}
}
