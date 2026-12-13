package backend

import (
	"context"
	"strings"
	"testing"
)

func TestProgramObservationReadsOnlyOriginalPaneScalars(t *testing.T) {
	b := newFake(t)
	s := startFake(t, b)
	t.Setenv("ASD_TEST_PROGRAM_OBSERVATION", "0|ASD-OBS-1 %7 12 1 5 4 3 3 2 0 100")
	before := len(commandLog(t))
	v, e := b.ObserveProgram(context.Background(), s)
	if e != nil || !v.Available || v.State != 3 || v.Kind != 2 || v.Output != 12 {
		t.Fatal(v, e)
	}
	for _, args := range commandLog(t)[before:] {
		for _, bad := range []string{"capture-pane", "send-keys", "new-session", "resize-window", "copy-mode", "client-attach"} {
			for _, arg := range args {
				if arg == bad {
					t.Fatal("passive observation mutated or read terminal text", args)
				}
			}
		}
	}
}
func TestProgramObservationRejectsMissingChangedAndInvalidEvidence(t *testing.T) {
	for _, mode := range []string{"legacy", "wrong-pane", "dead", "partial", "oversize", "bad-kind", "removed", "old-run", "changed-launch"} {
		t.Run(mode, func(t *testing.T) {
			b := newFake(t)
			s := startFake(t, b)
			raw := "0|ASD-OBS-1 %7 12 1 5 4 3 3 2 0 100"
			switch mode {
			case "legacy":
				raw = "0|"
			case "wrong-pane":
				raw = strings.Replace(raw, "%7", "%8", 1)
			case "dead":
				raw = "1" + raw[1:]
			case "partial":
				raw = "0|ASD-OBS-1 %7 0"
			case "oversize":
				raw += strings.Repeat(" ", 600)
			case "bad-kind":
				raw = strings.Replace(raw, "3 3 2 0", "2 3 2 0", 1)
			case "removed":
				t.Setenv("ASD_TEST_PROGRAM_REMOVED", "1")
			case "old-run":
				s.RunID = strings.Repeat("f", 32)
			case "changed-launch":
				s.Command = "changed"
			}
			t.Setenv("ASD_TEST_PROGRAM_OBSERVATION", raw)
			v, e := b.ObserveProgram(context.Background(), s)
			if e == nil || v.Available {
				t.Fatal("unverified native state escaped", v, e)
			}
		})
	}
}
