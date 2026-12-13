package wirev2_test

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

func TestNativeProgramObservationSurvivesTypedView(t *testing.T) {
	data := smallView()
	for key, value := range map[string]any{"output_seq": uint64(7), "bell_seq": uint64(2), "program_revision": uint64(4), "program_occurrence": uint64(3), "program_state": 3, "program_source": 3, "program_kind": 1, "program_incomplete": false, "output_age_ms": uint64(100)} {
		data = editView(data, key, value)
	}
	v, e := wirev2.DecodeView(data, viewScope(), new(wirev2.ViewBudget))
	if e != nil {
		t.Fatal("native state was lost at view boundary", e)
	}
	defer v.Release()
	if got := v.Header().Program; !got.Available || got.Output != 7 || got.Bell != 2 || got.State != 3 || got.Occurrence != 3 || got.Kind != 1 {
		t.Fatal("native program observation changed", got)
	}
}
