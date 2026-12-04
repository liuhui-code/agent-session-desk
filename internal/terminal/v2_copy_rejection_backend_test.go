//go:build !windows

package terminal_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2CopyStateNativeRejectsUnselectedStaleAndPartialMutation(t *testing.T) {
	for _, kind := range []string{"unselected", "stale", "partial-checkpoint"} {
		t.Run(kind, func(t *testing.T) {
			f := endpointFixture(t)
			endpointShellMarker(t, f, `ASD_COPY_REJECT_PID=$$; printf '\033[2J\033[HCOPY_REJECT_READY\n'`, "COPY_REJECT_READY")
			conn, reader := endpointSocket(t, f)
			features := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState
			if kind == "unselected" {
				features &^= wirev2.CopyState
			}
			decoder, b, view, _ := bindEndpointFeatures(t, f, conn, reader, features)
			defer view.Release()
			h := view.Header()
			sendEndpointMessage(t, conn, 2, []byte(fmt.Sprintf(`{"schema":1,"type":"view_ack","request_id":2,"binding":"%x","view_epoch":%d,"seq":%d}`, b.Scope.Binding, h.Epoch, h.Seq)))
			epoch := h.Epoch
			if kind == "stale" {
				epoch++
			}
			budget := new(wirev2.ViewBudget)
			input, e := wirev2.NewCopyInput(3, b.Scope.Binding, wirev2.CopyCommand{Action: wirev2.CopyEnter}, epoch, h.Seq, budget)
			if e != nil {
				t.Fatal(e)
			}
			defer input.Release()
			if e = input.AssignSequence(1); e != nil {
				t.Fatal(e)
			}
			data := input.Bytes()
			part := data
			flags := wirev2.First | wirev2.Last
			if kind == "partial-checkpoint" {
				part = data[:len(data)/2]
				flags = wirev2.First
			}
			if e = wirev2.WriteRecord(conn, wirev2.Record{Kind: wirev2.Input, Flags: flags, ID: 3, Total: uint32(len(data)), Data: part}); e != nil {
				t.Fatal(e)
			}
			if kind == "partial-checkpoint" {
				sendEndpointMessage(t, conn, 4, []byte(fmt.Sprintf(`{"schema":1,"type":"ping","request_id":4,"binding":"%x","nonce":411}`, b.Scope.Binding)))
				m, e := decoder.Next(reader)
				if e != nil {
					t.Fatal(e)
				}
				if p, e := wirev2.DecodePong(m.Data); e != nil || p.Nonce != 411 {
					t.Fatal("partial copy blocked control")
				}
				sendEndpointMessage(t, conn, 5, []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint","request_id":5,"binding":"%x"}`, b.Scope.Binding)))
			}
			m, e := decoder.Next(reader)
			if e != nil {
				t.Fatal("missing structural copy refusal", e)
			}
			failure, ok := wirev2.DecodeEndpointFailure(m.Data)
			if !ok || failure == nil {
				t.Fatal("invalid copy request accepted")
			}
			conn.Close()
			if got := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "#{pane_in_mode}"))); got != "0" {
				t.Fatal("rejected command entered copy")
			}
			endpointShellMarker(t, f, `test "$$" = "$ASD_COPY_REJECT_PID" && printf '\033[HCOPY_REJECT_ORIGINAL\n'`, "COPY_REJECT_ORIGINAL")
		})
	}
}
