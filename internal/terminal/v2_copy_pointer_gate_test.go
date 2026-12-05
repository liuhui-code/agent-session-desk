package terminal_test

import (
	"bufio"
	"context"
	"net"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestCopyKeyboardCapabilityDoesNotGrantUnfundedPointerRelease(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt|wirev2.CopyState|wirev2.CopyInteraction, func(_ net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if _, e := readSyntheticV2(d, r); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	r, e := c.CopyStateCommand(context.Background(), wirev2.CopyCommand{Action: wirev2.CopyPointerUp})
	if e == nil || r.State != terminal.CommandNotSent {
		t.Fatal("keyboard capability admitted a pointer without its release budget", e)
	}
}
