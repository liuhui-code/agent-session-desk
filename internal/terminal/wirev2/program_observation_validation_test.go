package wirev2_test

import (
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

func nativeProgramFrame() []byte {
	data := smallView()
	for k, v := range map[string]any{"output_seq": 7, "bell_seq": 2, "program_revision": 4, "program_occurrence": 3, "program_state": 3, "program_source": 3, "program_kind": 1, "program_incomplete": false, "output_age_ms": 10} {
		data = editView(data, k, v)
	}
	return data
}
func TestNativeProgramMetadataRejectsPartialAndInvalidWithoutRetainedOwners(t *testing.T) {
	for _, key := range []string{"output_seq", "bell_seq", "program_revision", "program_occurrence", "program_state", "program_source", "program_kind", "program_incomplete", "output_age_ms"} {
		t.Run("missing-"+key, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeView(editView(nativeProgramFrame(), key, nil), viewScope(), b)
			if v != nil {
				v.Release()
			}
			if e == nil || b.Used() != 0 {
				t.Fatal("partial observation accepted or retained memory", e, b.Used())
			}
		})
	}
	for _, tc := range []struct {
		name, key string
		value     any
	}{
		{"negative", "output_seq", -1}, {"string-counter", "output_seq", "7"}, {"enum", "program_state", 7}, {"source", "program_source", 4}, {"kind", "program_kind", 4}, {"source-less", "program_source", 0}, {"occurrence-zero", "program_occurrence", 0}, {"future-occurrence", "program_occurrence", 5}, {"invalid-shell-state", "program_source", 1}, {"invalid-pause-source", "program_state", 6}, {"invalid-bool", "program_incomplete", 1}, {"negative-age", "output_age_ms", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := new(wirev2.ViewBudget)
			v, e := wirev2.DecodeView(editView(nativeProgramFrame(), tc.key, tc.value), viewScope(), b)
			if v != nil {
				v.Release()
			}
			if e == nil || b.Used() != 0 {
				t.Fatal("invalid observation accepted or retained owner", e, b.Used())
			}
		})
	}
	b := new(wirev2.ViewBudget)
	v, e := wirev2.DecodeView(smallView(), viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	if v.Header().Program.Available {
		t.Fatal("legacy absence fabricated native idle")
	}
	v.Release()
	if b.Used() != 0 {
		t.Fatal("legacy owner leak")
	}
}
func TestLineDeltaKeepsNativeProgramMetadataWithoutChangingRows(t *testing.T) {
	b := new(wirev2.ViewBudget)
	base, e := wirev2.DecodeView(nativeProgramFrame(), viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	defer base.Release()
	delta := deltaView(nativeProgramFrame(), 2, 1, `[]`)
	delta = editView(delta, "program_state", 1)
	delta = editView(delta, "program_kind", 0)
	delta = editView(delta, "program_revision", 5)
	delta = editView(delta, "program_occurrence", 5)
	patch, e := wirev2.DecodeView(delta, viewScope(), b)
	if e != nil {
		t.Fatal(e)
	}
	defer patch.Release()
	next, e := wirev2.ApplyLineDelta(base, patch)
	if e != nil {
		t.Fatal(e)
	}
	defer next.Release()
	if o := next.Header().Program; !o.Available || o.State != 1 || o.Revision != 5 || o.Output != 7 {
		t.Fatal("delta lost state-only update", o)
	}
	if base.Header().Program.State != 3 {
		t.Fatal("old immutable waiting state mutated")
	}
}
