package cli_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/cli"
)

func TestReadRangeAcceptsExplicitBoundsBeforeBackendLookup(t *testing.T) {
	root := t.TempDir()
	var out, stderr bytes.Buffer
	args := []string{"--backend", filepath.Join(root, "missing"), "--runtime-dir", filepath.Join(root, "runtime"), "--state-dir", filepath.Join(root, "state"), "read", "--start-line", "-200", "--end-line", "20", strings.Repeat("1", 32)}
	code := cli.Run(context.Background(), args, nil, &out, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), "backend:") {
		t.Fatalf("valid range did not reach backend lookup: %d %s", code, &stderr)
	}
	if _, err := os.Stat(filepath.Join(root, "state")); !os.IsNotExist(err) {
		t.Fatal("failed lookup wrote state")
	}
}

func TestReadRangeRejectsMalformedRequestsWithoutStateOrRuntimeEffects(t *testing.T) {
	for _, bounds := range [][]string{{"--start-line", "-10"}, {"--end-line", "10"}, {"--start-line", "-1", "--end-line", "1", "--lines", "60"}, {"--start-line", "2", "--end-line", "1"}, {"--start-line", "-2001", "--end-line", "-1"}, {"--start-line", "0", "--end-line", "2000"}, {"--start-line", "-2000", "--end-line", "0"}, {"--start-line", "-", "--end-line", "0"}} {
		root := t.TempDir()
		var out, stderr bytes.Buffer
		args := []string{"--backend", filepath.Join(root, "missing"), "--runtime-dir", filepath.Join(root, "runtime"), "--state-dir", filepath.Join(root, "state"), "read"}
		args = append(args, bounds...)
		args = append(args, strings.Repeat("1", 32))
		if code := cli.Run(context.Background(), args, nil, &out, &stderr); code == 0 || strings.Contains(stderr.String(), "find tmux backend") || strings.Contains(stderr.String(), "find psmux backend") {
			t.Fatalf("invalid range reached backend: %v %d %s", bounds, code, &stderr)
		}
		for _, name := range []string{"runtime", "state"} {
			if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
				t.Fatalf("invalid range touched %s", name)
			}
		}
	}
}
