package wirev2

import (
	"strings"
	"testing"
)

func TestCopyStateResultRejectsMissingUnknownOrInvalidMetadata(t *testing.T) {
	good := `{"schema":1,"type":"copy_state_result","request_id":3,"input_seq":1,"binding":"01010101010101010101010101010101","cols":120,"rows":32,"copy_mode":true,"scroll_offset":6}`
	if r, e := DecodeCopyStateResult([]byte(good)); e != nil || !r.CopyMode || r.ScrollOffset != 6 {
		t.Fatal("valid native result rejected", e)
	}
	for _, pair := range [][2]string{{`"cols":120`, `"cols":501`}, {`"rows":32`, `"rows":0`}, {`"copy_mode":true`, `"copy_mode":null`}, {`"scroll_offset":6`, `"scroll_offset":-1`}, {`"input_seq":1`, `"input_seq":0`}, {`"schema":1`, `"schema":1,"unknown":true`}, {`"copy_mode":true`, `"copy_mode":true,"copy_mode":false`}, {`,"copy_mode":true`, ``}} {
		if _, e := DecodeCopyStateResult([]byte(strings.Replace(good, pair[0], pair[1], 1))); e == nil {
			t.Fatal("bad result accepted")
		}
	}
}

func TestCopyInteractionResultHasOptionalExplicitYankEvidence(t *testing.T) {
	good := `{"schema":1,"type":"copy_state_result","request_id":3,"input_seq":1,"binding":"01010101010101010101010101010101","cols":120,"rows":32,"copy_mode":true,"scroll_offset":6,"yank_event_id":9}`
	result, e := DecodeCopyStateResult([]byte(good))
	if e != nil || !result.HasYank || result.YankEventID != 9 {
		t.Fatal("missing yank evidence", e)
	}
	for _, v := range []string{"null", "-1", "true"} {
		if _, e := DecodeCopyStateResult([]byte(strings.Replace(good, `"yank_event_id":9`, `"yank_event_id":`+v, 1))); e == nil {
			t.Fatal("bad yank evidence accepted")
		}
	}
}
