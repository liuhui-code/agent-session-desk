//go:build !windows

package terminal_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Actual CLI with an isolated protocol peer; no real terminal or user registry.
func TestListingCLIRefusesIncompleteOrUnboundedReplies(t *testing.T) {
	binary := os.Getenv("ASD_LISTING_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated listing runtime required")
	}
	cases := []struct {
		name    string
		write   func(net.Conn)
		want    string
		failure bool
		servers int
	}{
		{"multiline", func(c net.Conn) { io.WriteString(c, "OK\nERROR: literal\n界🐈\n") }, "ERROR: literal\n界🐈\n", false, 1},
		{"auth_only", func(c net.Conn) { io.WriteString(c, "OK\n") }, "", true, 1},
		{"partial", func(c net.Conn) { io.WriteString(c, "OK\nPUBLIC_PARTIAL") }, "", true, 1},
		{"invalid_utf8", func(c net.Conn) { c.Write([]byte("OK\n\xff\n")) }, "", true, 1},
		{"auth_error", func(c net.Conn) { io.WriteString(c, "ERROR: PRIVATE_FIXTURE_KEY\n") }, "", true, 1},
		{"oversize", func(c net.Conn) { io.WriteString(c, "OK\n"); io.WriteString(c, strings.Repeat("x", 2*1024*1024+1)) }, "", true, 1},
		{"stall", func(c net.Conn) { io.WriteString(c, "OK\nPUBLIC_PARTIAL"); time.Sleep(3300 * time.Millisecond) }, "", true, 1},
		{"total_deadline", func(c net.Conn) { time.Sleep(2300 * time.Millisecond); io.WriteString(c, "OK\nPUBLIC_COMPLETE\n") }, "", true, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			registry := filepath.Join(root, "registry")
			if err := os.Mkdir(registry, 0700); err != nil {
				t.Fatal(err)
			}
			var listeners []net.Listener
			var waits []chan error
			var bases []string
			for i := 0; i < tc.servers; i++ {
				listener, done, base := startListingPeer(t, root, registry, i, tc.write)
				listeners = append(listeners, listener)
				waits = append(waits, done)
				bases = append(bases, base)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary, "-L", "asd_listing_probe", "list-sessions", "-F", "public")
			cmd.Dir = root
			cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + root, "USERPROFILE=" + root, "TMPDIR=" + root, "PSMUX_DATA_DIR=" + registry,
				"PSMUX_CONFIG_FILE=" + filepath.Join(root, "empty.conf"), "PSMUX_NO_WARM=1", "PSMUX_ALLOW_NESTING=1"}
			at := time.Now()
			output, err := cmd.CombinedOutput()
			elapsed := time.Since(at)
			for _, listener := range listeners {
				listener.Close()
			}
			for _, done := range waits {
				if e := <-done; e != nil {
					t.Fatal("controlled peer failed", e)
				}
			}
			if (err != nil) != tc.failure {
				t.Fatalf("exit mismatch: failure=%v bytes=%d elapsed=%s", err != nil, len(output), elapsed)
			}
			if !tc.failure && string(output) != tc.want {
				t.Fatalf("complete result mismatch: bytes=%d", len(output))
			}
			if tc.failure && (strings.Contains(string(output), "PRIVATE_FIXTURE_KEY") || strings.Contains(string(output), "PUBLIC_PARTIAL")) {
				t.Fatal("error exposed response body")
			}
			if tc.name == "stall" && (elapsed < 2900*time.Millisecond || elapsed > 4500*time.Millisecond) {
				t.Fatalf("total deadline not enforced: %s", elapsed)
			}
			if tc.name == "total_deadline" && (elapsed < 3900*time.Millisecond || elapsed > 5500*time.Millisecond) {
				t.Fatalf("enumeration total deadline not enforced: %s", elapsed)
			}
			for _, base := range bases {
				if _, e := os.Stat(filepath.Join(registry, base+".port")); e != nil {
					t.Fatal("I/O failure reaped a live registry", e)
				}
			}
			t.Logf("controlled_peer=%s exit_failure=%v elapsed_ms=%d registry_retained=true", tc.name, tc.failure, elapsed.Milliseconds())
		})
	}
}

func startListingPeer(t *testing.T, root, registry string, index int, write func(net.Conn)) (net.Listener, chan error, string) {
	return startListingQueryPeer(t, root, registry, index, "list-sessions -F \"public\"\n", write)
}

func startListingQueryPeer(t *testing.T, root, registry string, index int, query string, write func(net.Conn)) (net.Listener, chan error, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	base := fmt.Sprintf("asd_listing_probe__public%d", index)
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	for path, body := range map[string]string{filepath.Join(registry, base+".port"): port, registry + "\\" + base + ".key": "public\n", filepath.Join(root, "empty.conf"): ""} {
		if err = os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan error, 1)
	go func() {
		// Existing CLI discovery can probe without AUTH before the actual request.
		for probes := 0; probes < 4; probes++ {
			c, e := listener.Accept()
			if e != nil {
				done <- e
				return
			}
			c.SetDeadline(time.Now().Add(5 * time.Second))
			request, e := io.ReadAll(io.LimitReader(c, 1024))
			if e == nil && len(request) == 0 {
				c.Close()
				continue
			}
			if e == nil && string(request) != "AUTH public\n"+query {
				e = fmt.Errorf("public request framing mismatch: bytes=%d", len(request))
			}
			if e == nil {
				write(c)
			}
			c.Close()
			done <- e
			return
		}
		done <- io.ErrNoProgress
	}()
	return listener, done, base
}
