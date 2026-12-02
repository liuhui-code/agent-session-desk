package terminal

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

// Characterizes the existing decoder's observable contract. host_progress is
// an actual field in the pinned backend, not a fabricated task-state protocol.
func TestPSMuxStatusDiagnosticHostProgressIsNotExposedByScreen(t *testing.T) {
	base := `{"session_name":"asd_test","layout":{"type":"leaf","id":7,"rows":2,"cols":8,"cursor_row":1,"cursor_col":0,"active":true,"rows_v2":[{"runs":[{"text":"shell","width":5}]}]}}`
	frames := base + "\n" + strings.TrimSuffix(base, "}") + `,"host_progress":"3;0"}` + "\n"
	c := &PSMux{scanner: bufio.NewScanner(strings.NewReader(frames)), options: PSMuxOptions{Session: "asd_test", Pane: 7}}
	c.scanner.Split(scanStreamLine)
	a, err := c.readScreen()
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.readScreen()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatal("decoder's progress contract changed; review status diagnosis", a, b)
	}
	t.Log("host_progress=3;0 and no host_progress yield identical Screen; no task state reaches observers")
}
