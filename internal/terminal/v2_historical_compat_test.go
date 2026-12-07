//go:build !windows

package terminal_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestFixedRuntimeWithHistoricalAndCurrentGoClients(t *testing.T) {
	historical := os.Getenv("ASD_V2_HISTORICAL_GO_CLIENT")
	if historical == "" {
		t.Skip("requires fixed Alpha5 Go probe plus both source-built native runtimes")
	}
	if !filepath.IsAbs(historical) {
		t.Fatal("explicit absolute historical client required")
	}
	for _, role := range []string{"ASD_V2_FIXED_RUNTIME", "ASD_V2_ALPHA5_RUNTIME"} {
		t.Run(role, func(t *testing.T) {
			binary := os.Getenv(role)
			if binary == "" {
				t.Fatal("missing frozen runtime role")
			}
			t.Setenv("ASD_WRITER_BACKEND", binary)
			f := ownedWriterFixture(t)
			endpointShellMarker(t, f, `ASD_COMPAT_PID=$$; printf '\033[HCOMPAT_BASE'`, "COMPAT_BASE")
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			offer, err := terminal.ProbePSMuxTransport(ctx, f.dial, f.options)
			if err != nil {
				t.Fatal(err)
			}
			if role == "ASD_V2_FIXED_RUNTIME" && (!offer.Features.Supports(wirev2.Features(16383)) || offer.Protocol != terminal.PSMuxV2) {
				t.Fatal("fixed candidate did not expose full negotiated features", offer)
			}
			if role == "ASD_V2_ALPHA5_RUNTIME" && offer.Protocol == terminal.PSMuxV2 {
				t.Fatal("historical runtime falsely offered v2")
			}
			var v2 *terminal.PSMuxV2View
			if role == "ASD_V2_FIXED_RUNTIME" {
				v, first := openLineCore(t, f)
				v2 = v
				defer v.Close()
				ackFirst(t, v, first)
				first.Release()
			}
			// The explicit v1 API remains compatible on the candidate. Ordinary
			// Backend.OpenTerminal selection has its own profile/identity tests.
			current, err := terminal.DialPSMux(ctx, f.dial, f.options)
			if err != nil {
				t.Fatal("current client fallback failed", err)
			}
			if _, err = current.Next(ctx); err != nil {
				t.Fatal(err)
			}
			if err = current.SendText(ctx, "printf '\\033[HCURRENT_GO_ONCE'\r"); err != nil {
				t.Fatal(err)
			}
			waitPublicMarker(t, f, "CURRENT_GO_ONCE")
			current.Close()
			socket, err := f.dial(ctx)
			if err != nil {
				t.Fatal(err)
			}
			address := socket.RemoteAddr().String()
			socket.Close()
			if _, _, err := net.SplitHostPort(address); err != nil {
				t.Fatal("actual endpoint unavailable")
			}
			input, _ := json.Marshal(struct {
				Address string
				Options terminal.PSMuxOptions
			}{address, f.options})
			command := exec.CommandContext(ctx, historical)
			command.Dir = t.TempDir()
			command.Stdin = bytes.NewReader(input)
			command.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + command.Dir, "USERPROFILE=" + command.Dir}
			output, err := command.Output()
			if err != nil {
				t.Fatal("historical Go failed", err)
			} // never log input, auth or terminal bytes
			var receipt struct {
				Schema  int
				Rows    int
				Written bool
			}
			if json.Unmarshal(output, &receipt) != nil || receipt.Schema != 1 || !receipt.Written || receipt.Rows == 0 {
				t.Fatal("historical receipt invalid")
			}
			waitPublicMarker(t, f, "HISTORICAL_GO_ONCE")
			if v2 != nil {
				lineWrite(t, f, v2, `test "$$" = "$ASD_COMPAT_PID" && printf '\033[HCOMPAT_ORIGINAL_KEPT'`, "COMPAT_ORIGINAL_KEPT")
			}
			t.Log("historical Alpha5 and current Go fallback succeeded; original pane retained; native Unix, not Windows package execution")
		})
	}
}
