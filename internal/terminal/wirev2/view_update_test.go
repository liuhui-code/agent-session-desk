package wirev2_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestViewUpdateControlKeepsExplicitCheckpointContract(t *testing.T) {
	s := viewScope()
	update, err := wirev2.EncodeViewUpdateRequest(7, s.Binding, 2, 5)
	if err != nil || !strings.Contains(string(update), `"type":"view_update"`) || !strings.Contains(string(update), `"seq":5`) {
		t.Fatal("update encoding", err)
	}
	checkpoint, err := wirev2.EncodeCheckpointRequest(7, s.Binding)
	if err != nil || strings.Contains(string(checkpoint), "view_epoch") || !strings.Contains(string(checkpoint), `"type":"checkpoint"`) {
		t.Fatal("checkpoint semantics changed", err)
	}
	for _, values := range [][2]uint64{{0, 5}, {2, 0}} {
		if _, err := wirev2.EncodeViewUpdateRequest(7, s.Binding, values[0], values[1]); err == nil {
			t.Fatal("empty base accepted")
		}
	}
	for _, kind := range []string{"checkpoint_result", "view_update_result"} {
		data := []byte(fmt.Sprintf(`{"schema":1,"type":"%s","request_id":7,"view_epoch":2,"seq":6,"binding":"%x"}`, kind, s.Binding))
		_, a := wirev2.DecodeCheckpointResult(data)
		_, b := wirev2.DecodeViewUpdateResult(data)
		if (a == nil) != (kind == "checkpoint_result") || (b == nil) != (kind == "view_update_result") {
			t.Fatal("result kinds conflated")
		}
		if _, err := wirev2.DecodeViewUpdateResult(append(data[:len(data)-1], []byte(`,"unexpected":true}`)...)); err == nil {
			t.Fatal("unknown result field accepted")
		}
	}
}
