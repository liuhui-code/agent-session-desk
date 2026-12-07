//go:build !windows

package terminal_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLegacyCheckedFailurePreservesValueAndLongBodyOutlivesExpansion(t *testing.T) {
	binary := os.Getenv("ASD_LEGACY_CHECKED_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated raw checked runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	baseline, baselineErr := ownedRawFormatQuery(t, f, "set-option -g @public_checked ORIGINAL")
	if baselineErr != nil || strings.HasPrefix(string(baseline), "ERROR:") {
		t.Fatal("raw baseline assignment failed", baselineErr)
	}
	readValue := func(name string) string {
		value, e := ownedRawFormatQuery(t, f, fmt.Sprintf("display-message -p '#{%s}'", name))
		if e != nil {
			t.Fatal("raw value observation failed", e)
		}
		return strings.TrimSpace(string(value))
	}
	if readValue("@public_checked") != "ORIGINAL" {
		t.Fatal("original raw value not established")
	}
	root := t.TempDir()
	late := filepath.Join(root, "must-not-exist")
	body, err := ownedRawFormatQuery(t, f, fmt.Sprintf("set-option -gF @public_checked '#(sleep 2.3; printf BAD > %s; printf MUTATED)'", late))
	if err != nil || !strings.HasPrefix(string(body), "ERROR:") {
		t.Fatalf("expired expansion not reported: error=%v bytes=%d", err, len(body))
	}
	if _, err = os.Stat(late); !os.IsNotExist(err) {
		t.Fatal("expired helper side effect survived", err)
	}
	if got := readValue("@public_checked"); got != "ORIGINAL" {
		t.Fatal("failed expansion replaced original value")
	}
	marker := filepath.Join(root, "long-body")
	bodyCount := filepath.Join(root, "body-count")
	body, err = ownedRawFormatQuery(t, f, fmt.Sprintf("run-shell 'printf X >> %s; sleep 2.3; printf %%s #S > %s'", bodyCount, marker))
	if err != nil || strings.HasPrefix(string(body), "ERROR:") {
		t.Fatalf("body inherited format deadline: error=%v bytes=%d", err, len(body))
	}
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != f.options.Session {
		t.Fatalf("long body result missing: error=%v bytes=%d", err, len(data))
	}
	count, countErr := os.ReadFile(bodyCount)
	if countErr != nil || string(count) != "X" {
		t.Fatal("body repeated", countErr)
	}
	for _, condition := range []string{"0", "1"} {
		body, err = ownedRawFormatQuery(t, f, fmt.Sprintf("if-shell -F '#(printf %s)' 'set-option -g @public_decision TRUE' 'set-option -g @public_decision FALSE'", condition))
		if err != nil || strings.HasPrefix(string(body), "ERROR:") {
			t.Fatalf("condition failed: error=%v bytes=%d", err, len(body))
		}
		want := "FALSE"
		if condition == "1" {
			want = "TRUE"
		}
		if got := readValue("@public_decision"); got != want {
			t.Fatal("condition chose wrong branch")
		}
	}
	endpointShellMarker(t, f, `printf '\033[HRAW_CHECKED_ORIGINAL_%s' ALIVE`, "RAW_CHECKED_ORIGINAL_ALIVE")
	t.Log("expired expansion refused; original value and shell retained; 2300ms body completed once after 2s format phase; true/false branches verified")
}
