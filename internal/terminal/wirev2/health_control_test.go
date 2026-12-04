package wirev2_test

import (
	"bytes"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"strings"
	"testing"
)

func TestHealthControlRequiresExactScopeRequestAndNonce(t *testing.T) {
	key := [16]byte{1}
	data, e := wirev2.EncodePing(3, key, 7)
	if e != nil || !bytes.Contains(data, []byte(`"nonce":7`)) {
		t.Fatal("ping encoding failed")
	}
	if _, e = wirev2.EncodePing(3, key, 0); e == nil {
		t.Fatal("zero nonce accepted")
	}
	valid := `{"schema":1,"type":"pong","request_id":3,"binding":"01000000000000000000000000000000","nonce":7}`
	p, e := wirev2.DecodePong([]byte(valid))
	if e != nil || p.Binding != key || p.Nonce != 7 || p.RequestID != 3 {
		t.Fatal("valid pong rejected")
	}
	for _, bad := range []string{
		strings.Replace(valid, `"nonce":7`, `"nonce":0`, 1),
		strings.Replace(valid, `"nonce":7`, `"nonce":null`, 1),
		strings.Replace(valid, `"nonce":7`, `"nonce":7,"nonce":8`, 1),
		strings.Replace(valid, `"nonce":7`, `"nonce":7,"view_epoch":1`, 1),
		strings.Replace(valid, `"nonce":7`, `"nonce":7.0`, 1),
		strings.Replace(valid, `"request_id":3`, `"request_id":0`, 1),
		strings.Replace(valid, `"binding":"01000000000000000000000000000000",`, "", 1),
		strings.Replace(valid, `01000000000000000000000000000000`, `00000000000000000000000000000000`, 1),
	} {
		if p, e := wirev2.DecodePong([]byte(bad)); e == nil || p != (wirev2.Pong{}) {
			t.Fatal("invalid pong retained state")
		}
	}
}
