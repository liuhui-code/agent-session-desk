package wirev2_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestViewResyncIsOptionalStrictAndSeparateFromNormalUpdate(t *testing.T) {
	old := wirev2.BaseFeatures | wirev2.LineDelta
	f := old | wirev2.ViewResync
	if !f.Valid() || old.Supports(f) || (wirev2.BaseFeatures | wirev2.ViewResync).Valid() {
		t.Fatal("recovery dependency not enforced")
	}
	offer, e := f.Capability()
	if e != nil {
		t.Fatal(e)
	}
	got, yes, e := wirev2.ParseCapability(offer)
	if e != nil || !yes || got != f {
		t.Fatal("feature roundtrip", e)
	}
	b := viewScope().Binding
	data, e := wirev2.EncodeViewResyncRequest(7, b, 2, 3)
	if e != nil || !strings.Contains(string(data), `"type":"view_resync"`) {
		t.Fatal(e)
	}
	for _, p := range [][2]uint64{{0, 3}, {2, 0}} {
		if _, e = wirev2.EncodeViewResyncRequest(7, b, p[0], p[1]); e == nil {
			t.Fatal("missing abandoned identity")
		}
	}
	for _, kind := range []string{"view_resync_result", "view_update_result", "checkpoint_result"} {
		data = []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":7,"binding":"%x","view_epoch":3,"seq":4}`, kind, b))
		r, e := wirev2.DecodeViewResyncResult(data)
		if (e == nil) != (kind == "view_resync_result") {
			t.Fatal("response kind aliased")
		}
		if e == nil && r.Seq != 4 {
			t.Fatal("result identity lost")
		}
		data = append(data[:len(data)-1], []byte(`,"seq":5}`)...)
		if _, e = wirev2.DecodeViewResyncResult(data); e == nil {
			t.Fatal("duplicate field accepted")
		}
	}
}
