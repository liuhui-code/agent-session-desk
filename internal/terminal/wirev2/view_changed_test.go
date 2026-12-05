package wirev2_test

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"strings"
	"testing"
)

func TestViewChangedHasCanonicalBoundedIdentityWithoutRequestOrText(t *testing.T) {
	valid := `{"schema":1,"type":"view_changed","binding":"01000000000000000000000000000000","view_epoch":2,"seq":3}`
	v, err := wirev2.DecodeViewChanged([]byte(valid))
	if err != nil || v.Binding[0] != 1 || v.Epoch != 2 || v.Seq != 3 {
		t.Fatal(v, err)
	}
	for _, bad := range []string{
		strings.Replace(valid, `"seq":3`, `"seq":0`, 1),
		strings.Replace(valid, `"view_epoch":2`, `"view_epoch":0`, 1),
		strings.Replace(valid, `"schema":1`, `"schema":2`, 1),
		strings.Replace(valid, `"type":"view_changed"`, `"type":"checkpoint_result"`, 1),
		strings.Replace(valid, `"seq":3`, `"seq":3,"seq":4`, 1),
		strings.Replace(valid, `"seq":3`, `"seq":3,"request_id":7`, 1),
		strings.Replace(valid, `"seq":3`, `"seq":3,"text":"private"`, 1),
		strings.Replace(valid, `"seq":3`, `"seq":18446744073709551616`, 1),
		strings.Replace(valid, `01000000000000000000000000000000`, `00000000000000000000000000000000`, 1),
		strings.Replace(valid, `,"seq":3`, ``, 1),
		valid[:len(valid)-1], valid + `{}`,
	} {
		if got, err := wirev2.DecodeViewChanged([]byte(bad)); err == nil || got != (wirev2.ViewChanged{}) {
			t.Fatal("invalid notification accepted", got, err)
		}
	}
	f := wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.ViewNotify
	line, err := f.Capability()
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := wirev2.ParseCapability(line)
	if err != nil || !ok || got != f {
		t.Fatal("notify not explicitly round-tripped", got, ok, err)
	}
}
