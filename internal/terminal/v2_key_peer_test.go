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

func TestV2KeyBackTabUsesOriginalPolicyAndInputCredit(t *testing.T) {
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing key ACK")
		}
		m, e := d.Next(r)
		if e != nil {
			return e
		}
		var q struct {
			Operation string `json:"operation"`
			Payload   string `json:"payload_b64"`
		}
		if json.Unmarshal(m.Data, &q) != nil || m.Kind != wirev2.Input || q.Operation != "keys" {
			return fmt.Errorf("BackTab did not use original plural key handler")
		}
		text, e := base64.StdEncoding.DecodeString(q.Payload)
		if e != nil || string(text) != "BTab" {
			return fmt.Errorf("BackTab spelling changed")
		}
		var input inputQuery
		if e = json.Unmarshal(m.Data, &input); e != nil {
			return e
		}
		input.Bytes = len(m.Data)
		if e = inputReply(peer, 3, input, "received"); e != nil {
			return e
		}
		if e = inputReply(peer, 4, input, "input_written"); e != nil {
			return e
		}
		if e = inputCredit(peer, 5, input.Seq, uint64(input.Bytes)); e != nil {
			return e
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	result, e := c.SubmitKey(context.Background(), terminal.KeyEvent{Identity: terminal.IdentityTab, Mod: terminal.KeyShift})
	if e != nil || result.State != terminal.InputWritten || result.Sequence != 1 || !result.CreditReturned {
		t.Fatal("key did not complete through native result and retirement credit", result, e)
	}
}

func TestV2KeyMatrixUsesOneOrderedInputPerTransmittedEvent(t *testing.T) {
	cases := v2KeyCases(false)
	c, v := openSyntheticV2Features(t, nil, wirev2.BaseFeatures|wirev2.InputReceipt, func(peer net.Conn, d *wirev2.Decoder, r *bufio.Reader) error {
		if q, e := readSyntheticV2(d, r); e != nil || q.Type != "view_ack" {
			return fmt.Errorf("missing matrix ACK")
		}
		var bytes uint64
		for i, tc := range cases {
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
				return fmt.Errorf("invalid key encoding")
			}
			payload, e := base64.StdEncoding.DecodeString(raw.Payload)
			if e != nil || m.Kind != wirev2.Input || raw.Operation != tc.operation || string(payload) != tc.payload || raw.Seq != uint64(i+1) {
				return fmt.Errorf("key route changed for public case %s", tc.name)
			}
			bytes += uint64(len(m.Data))
			if e = inputReply(peer, uint64(3+i*3), raw.inputQuery, "received"); e != nil {
				return e
			}
			if e = inputReply(peer, uint64(4+i*3), raw.inputQuery, "input_written"); e != nil {
				return e
			}
			if e = inputCredit(peer, uint64(5+i*3), raw.Seq, bytes); e != nil {
				return e
			}
		}
		return untilSyntheticClose(d, r)
	})
	ackInputClient(t, c, v)
	for _, event := range []terminal.KeyEvent{
		{Identity: terminal.IdentityTab, Phase: terminal.KeyRelease}, {Identity: terminal.IdentityShift},
	} {
		result, e := c.SubmitKey(context.Background(), event)
		if e != nil || result.State != terminal.InputNotSent || result.RequestID != 0 {
			t.Fatal("non-transmit event consumed identity", result, e)
		}
	}
	for _, event := range []terminal.KeyEvent{
		{Identity: terminal.IdentityF1 + 12}, {Key: "a", Mod: terminal.KeySuper}, {Identity: terminal.IdentityEnter, Text: "arbitrary"},
	} {
		result, e := c.SubmitKey(context.Background(), event)
		if e == nil || result.State != terminal.InputNotSent || result.RequestID != 0 {
			t.Fatal("unsupported event transmitted", result, e)
		}
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, e := c.SubmitKey(context.Background(), tc.event)
			if e != nil || result.State != terminal.InputWritten || result.Sequence != uint64(i+1) || !result.CreditReturned {
				t.Fatal("key matrix incomplete", result, e)
			}
		})
	}
}
