//go:build !windows

package terminal_test

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Actual -a CLI/registry traversal with controlled peers. These are protocol
// checks on Unix's forced Windows-style registry names, not Windows acceptance.
func TestDefaultPaneEnumerationRequiresCompleteBoundedReplies(t *testing.T) {
	binary := os.Getenv("ASD_LISTING_BACKEND")
	if binary == "" {
		t.Skip("isolated listing runtime required")
	}
	for _, tc := range []struct {
		name, body   string
		format, fail bool
		delay        time.Duration
	}{
		{"ordinary", "public:0: %1 [80x24]\n", false, false, 0},
		{"busy", "ERROR: terminal format pane busy\n", false, true, 0},
		{"format_error_text_is_data", "ERROR: terminal format pane busy\n", true, false, 0},
		{"partial", "PUBLIC_PARTIAL", false, true, 0},
		{"utf8", "\xff\n", false, true, 0},
		{"oversize", strings.Repeat("x", 2*1024*1024+1), false, true, 0},
		{"delayed_complete", "public:0: %1 [80x24]\n", false, false, 700 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			registry := filepath.Join(root, "registry")
			if err := os.Mkdir(registry, 0700); err != nil {
				t.Fatal(err)
			}
			query := "list-panes -s\n"
			args := []string{"-L", "asd_listing_probe", "list-panes", "-a"}
			if tc.format {
				query = "list-panes -s -F \"public\"\n"
				args = append(args, "-F", "public")
			}
			listener, done, base := startListingQueryPeer(t, root, registry, 0, query, func(c net.Conn) { io.WriteString(c, "OK\n"); time.Sleep(tc.delay); io.WriteString(c, tc.body) })
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary, args...)
			cmd.Dir = root
			cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + root, "USERPROFILE=" + root, "TMPDIR=" + root, "PSMUX_DATA_DIR=" + registry, "PSMUX_CONFIG_FILE=" + filepath.Join(root, "empty.conf"), "PSMUX_NO_WARM=1", "PSMUX_ALLOW_NESTING=1"}
			at := time.Now()
			body, err := cmd.CombinedOutput()
			elapsed := time.Since(at)
			listener.Close()
			if e := <-done; e != nil {
				t.Fatal("controlled peer failed", e)
			}
			if (err != nil) != tc.fail {
				t.Fatalf("exit mismatch: failure=%v reply_bytes=%d", err != nil, len(body))
			}
			if !tc.fail && string(body) != tc.body {
				t.Fatal("complete reply changed")
			}
			if tc.fail && strings.Contains(string(body), "PUBLIC_PARTIAL") {
				t.Fatal("partial result exposed")
			}
			if tc.delay != 0 && (elapsed < tc.delay || elapsed > 2*time.Second) {
				t.Fatal("complete slow response deadline changed")
			}
			if _, e := os.Stat(filepath.Join(registry, base+".port")); e != nil {
				t.Fatal("live registry removed")
			}
			t.Logf("controlled_peer=%s failure=%v elapsed_ms=%d", tc.name, tc.fail, elapsed.Milliseconds())
		})
	}
}
