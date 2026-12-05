package wirev2_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

const baseCapability = "ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 bounded-control-v1,checkpoint-v1,event-v1,health-v1\n"

func TestCapabilityRejectsIncompleteFeatureSet(t *testing.T) {
	_, _, e := wirev2.ParseCapability([]byte(strings.Replace(baseCapability, ",event-v1", "", 1)))
	if e == nil {
		t.Fatal("incomplete base capabilities granted v2")
	}
}

func TestCapabilityCanonicalMatrixAndFallback(t *testing.T) {
	for _, f := range []wirev2.Features{wirev2.BaseFeatures, wirev2.BaseFeatures | wirev2.InputReceipt, wirev2.BaseFeatures | wirev2.LineDelta, wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.LineDelta, wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.CopyInteraction, wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.CopyState | wirev2.CopyInteraction | wirev2.CopyPointer} {
		line, e := f.Capability()
		if e != nil {
			t.Fatal(e)
		}
		got, supported, e := wirev2.ParseCapability(line)
		if e != nil || !supported || got != f {
			t.Fatal("round trip differs", e)
		}
	}
	if f, ok, e := wirev2.ParseCapability([]byte(wirev2.CapabilityUnsupported)); e != nil || ok || f != 0 {
		t.Fatal("exact unsupported not recognized")
	}
	bad := []string{
		strings.Replace(baseCapability, " 2 ", " 3 ", 1), strings.Replace(baseCapability, "2097152", "8388608", 1), strings.Replace(baseCapability, "65536", "65537", 1),
		strings.TrimSuffix(baseCapability, "\n"), baseCapability + "x", strings.Replace(baseCapability, "\n", "\r\n", 1),
		strings.Replace(baseCapability, "checkpoint-v1,event-v1", "event-v1,checkpoint-v1", 1),
		strings.Replace(baseCapability, "health-v1", "health-v1,health-v1", 1), strings.Replace(baseCapability, "health-v1", "unknown", 1),
		strings.TrimSuffix(baseCapability, "\n") + ",\n", strings.Replace(baseCapability, " 2 ", " 02 ", 1),
		"ASD-TRANSPORT-UNSUPPORTED\n", "ERROR: denied\n", wirev2.CapabilityUnsupported + "x", strings.Repeat("x", 513),
	}
	for i, line := range bad {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if _, ok, e := wirev2.ParseCapability([]byte(line)); e == nil || ok {
				t.Fatal("invalid capabilities accepted")
			}
		})
	}
	for _, f := range []wirev2.Features{0, wirev2.Checkpoint, wirev2.BaseFeatures | (1 << 15)} {
		if _, e := f.Capability(); e == nil {
			t.Fatal("invalid implemented mask formatted")
		}
	}
}
