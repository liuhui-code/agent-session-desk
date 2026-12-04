package terminal_test

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestV2PasteIsOneOriginalOperationWithNativeResultAndCredit(t *testing.T) {
	text := "public 界🐈\r\nsecond\n\x00\x03"
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing paste ACK")
		}
		m, e := d.Next(r)
		if e != nil {
			return e
		}
		var raw struct {
			inputQuery
			Operation string `json:"operation"`
			Payload   string `json:"payload_b64"`
		}
		if json.Unmarshal(m.Data, &raw) != nil {
			return fmt.Errorf("invalid paste encoding")
		}
		data, e := base64.StdEncoding.DecodeString(raw.Payload)
		if e != nil || m.Kind != wirev2.Input || raw.Operation != "paste" || string(data) != text || raw.Seq != 1 {
			return fmt.Errorf("paste route changed")
		}
		if e = inputReply(peer, 3, raw.inputQuery, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, raw.inputQuery, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, raw.Seq, uint64(len(m.Data))); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	ignored, e := c.SubmitPaste(context.Background(), "")
	if e != nil || ignored.State != terminal.InputNotSent || ignored.RequestID != 0 {
		t.Fatal("empty paste consumed identity", ignored, e)
	}
	ignored, e = c.SubmitPaste(context.Background(), string([]byte{255}))
	if e == nil || ignored.State != terminal.InputNotSent || ignored.RequestID != 0 {
		t.Fatal("invalid paste consumed identity", ignored, e)
	}
	result, e := c.SubmitPaste(context.Background(), text)
	if e != nil || result.State != terminal.InputWritten || result.Sequence != 1 || !result.CreditReturned {
		t.Fatal("paste did not complete", result, e)
	}
}
