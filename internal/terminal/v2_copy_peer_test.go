package terminal_test

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func copyStateReply(peer net.Conn, id uint64, q inputQuery, copy bool, offset uint64) error {
	return writeSyntheticV2(peer, wirev2.Control, id, []byte(fmt.Sprintf(`{"schema":1,"type":"copy_state_result","request_id":%d,"input_seq":%d,"binding":"%x","cols":1,"rows":1,"copy_mode":%t,"scroll_offset":%d}`, q.ID, q.Seq, syntheticV2Scope.Binding, copy, offset)))
}

func TestV2CopyStateEnterAndExitRequireNewBaselinesOnOriginalSequence(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		totalBytes := uint64(0)
		for i := uint64(1); i <= 2; i++ {
			q, e := readInputQuery(d, r)
			if e != nil || q.Seq != i {
				return fmt.Errorf("copy sequence changed")
			}
			copy := i == 1
			offset := uint64(0)
			if copy {
				offset = 3
			}
			message := 3 + (i-1)*4
			if e = copyStateReply(peer, message, q, copy, offset); e != nil {
				return e
			}
			totalBytes += uint64(q.Bytes)
			if e = inputCredit(peer, message+1, i, totalBytes); e != nil {
				return e
			}
			ck, e := readSyntheticV2(d, r)
			if e != nil || ck.Type != "checkpoint" {
				return fmt.Errorf("copy state lacks resync")
			}
			result := []byte(fmt.Sprintf(`{"schema":1,"type":"checkpoint_result","request_id":%d,"binding":"%x","view_epoch":%d,"seq":%d}`, ck.Request, syntheticV2Scope.Binding, i+1, i+1))
			if e = writeSyntheticV2(peer, wirev2.Control, message+2, result); e != nil {
				return e
			}
			screen := strings.Replace(string(syntheticV2View(i+1, "x")), `"view_epoch":1`, fmt.Sprintf(`"view_epoch":%d`, i+1), 1)
			if copy {
				screen = strings.Replace(screen, `"copy_mode":false`, `"copy_mode":true`, 1)
				screen = strings.Replace(screen, `"scroll_offset":0`, `"scroll_offset":3`, 1)
			}
			if e = writeSyntheticV2(peer, wirev2.View, message+3, []byte(screen)); e != nil {
				return e
			}
			if ack, e := readSyntheticV2(d, r); e != nil || ack.Type != "view_ack" {
				return fmt.Errorf("copy snapshot unacknowledged")
			}
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	for _, action := range []wirev2.CopyAction{wirev2.CopyEnter, wirev2.CopyExit} {
		r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: action})
		if e != nil || r.State != terminal.CommandApplied || !r.CreditReturned || r.CopyMode != (action == wirev2.CopyEnter) {
			t.Fatal("copy state not applied", r, e)
		}
		if e = c.Acknowledge(context.Background(), 1, 1); e == nil {
			t.Fatal("obsolete grid reopened")
		}
		if _, e = c.SubmitText(context.Background(), "old-grid"); e == nil {
			t.Fatal("input admitted on obsolete copy grid")
		}
		fresh, e := c.Checkpoint(context.Background())
		if e != nil {
			t.Fatal(e)
		}
		ackInputClient(t, c, fresh)
		fresh.Release()
	}
}
