//go:build !windows

package terminal_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativeListingCLIWaitsForCompleteDelayedFormat(t *testing.T) {
	binary := os.Getenv("ASD_LISTING_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated listing runtime required")
	}
	server := os.Getenv("ASD_LISTING_SERVER_BACKEND")
	if server == "" {
		server = binary
	}
	t.Setenv("ASD_WRITER_BACKEND", server)
	f := ownedWriterFixture(t)
	// The forced Unix backend uses Windows-style registry path strings. Only
	// mirror this owned port filename for read_dir; original key/PID/port and
	// the real socket remain unchanged. This is not Windows filesystem proof.
	port, err := os.ReadFile(f.registry + "\\asd_writer_probe__" + f.options.Session + ".port")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(f.registry, 0700); err != nil {
		t.Fatal(err)
	}
	mirror := filepath.Join(f.registry, "asd_writer_probe__"+f.options.Session+".port")
	if err = os.WriteFile(mirror, port, 0600); err != nil {
		t.Fatal(err)
	}
	baselineBytes, err := f.client(binary, "list-sessions", "-F", "LISTING_READY")
	if err != nil {
		t.Fatal("owned listing baseline failed", err)
	}
	baseline := string(baselineBytes)
	if strings.TrimSpace(baseline) != "LISTING_READY" {
		t.Fatal("owned enumeration fixture not established")
	}
	count := filepath.Join(t.TempDir(), "count")
	format := fmt.Sprintf("#(printf X >> %s; sleep 0.7; printf PUBLIC_LISTING)|#{session_name}", count)
	at := time.Now()
	body, err := f.client(binary, "list-sessions", "-F", format)
	elapsed := time.Since(at)
	if err != nil || strings.TrimSpace(string(body)) != "PUBLIC_LISTING|"+f.options.Session {
		t.Fatalf("delayed listing became empty/partial: error=%v bytes=%d elapsed_ms=%d", err, len(body), elapsed.Milliseconds())
	}
	data, err := os.ReadFile(count)
	if err != nil || string(data) != "X" {
		t.Fatal("listing helper repeated", err)
	}
	if elapsed < 650*time.Millisecond || elapsed > 3*time.Second {
		t.Fatalf("unexpected bounded listing time %s", elapsed)
	}
	endpointShellMarker(t, f, `printf '\033[HLISTING_ORIGINAL_%s' ALIVE`, "LISTING_ORIGINAL_ALIVE")
	t.Logf("native_cli_delay_ms=700 complete_result=true elapsed_ms=%d helper_executions=1", elapsed.Milliseconds())
}
