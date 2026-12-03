//go:build !windows

package terminal_test

import (
	"context"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type probeAuditConn struct {
	net.Conn
	allowed *bool
	writes  *int
}

func (c *probeAuditConn) Write(p []byte) (int, error) {
	if !strings.HasPrefix(string(p), "AUTH ") && string(p) != wirev2.CapabilityQuery+"\n" && string(p) != capabilityQueryForTest+"\n" {
		*c.allowed = false
	}
	*c.writes++
	return c.Conn.Write(p)
}
func TestTransportProbeActualBackendsPreserveOriginalShell(t *testing.T) {
	for _, tc := range []struct {
		name, env string
		want      terminal.PSMuxProtocol
	}{
		{"legacy", "ASD_LEGACY_PROBE_BACKEND", terminal.PSMuxLegacy},
		{"compact", "ASD_COMPACT_PROBE_BACKEND", terminal.PSMuxCompact},
		{"bounded-candidate", "ASD_WRITER_BACKEND", terminal.PSMuxCompact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binary := os.Getenv(tc.env)
			if binary == "" {
				t.Skip("set " + tc.env + " to isolated backend executable")
			}
			t.Setenv("ASD_WRITER_BACKEND", binary)
			f := ownedWriterFixture(t)
			ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
			defer stop()
			live, e := terminal.DialPSMux(ctx, f.dial, f.options)
			if e != nil {
				t.Fatal(e)
			}
			defer live.Close()
			identity := func(prefix string) string {
				for {
					frame, e := live.Next(ctx)
					if e != nil {
						t.Fatal("owned identity unavailable", e)
					}
					for _, row := range frame.Rows {
						var line strings.Builder
						for _, r := range row.Runs {
							line.WriteString(r.Text)
						}
						if !strings.HasPrefix(line.String(), prefix) {
							continue
						}
						parts := strings.Split(strings.TrimSpace(strings.TrimPrefix(line.String(), prefix)), ":")
						if len(parts) != 2 || parts[1] != "owned_probe" {
							t.Fatal("owned non-exported identity missing")
						}
						pid, e := strconv.Atoi(parts[0])
						if e != nil || pid <= 0 {
							t.Fatal("owned shell PID invalid")
						}
						return parts[0]
					}
				}
			}
			send := func(s string) {
				if e := live.SendText(ctx, s); e != nil {
					t.Fatal(e)
				}
				if e := live.SendKey(ctx, "Enter"); e != nil {
					t.Fatal(e)
				}
			}
			send("ASD_PROBE_OWNER=owned_probe; printf '\\033[2J\\033[HPROBE_BEFORE:%s:%s\\n' \"$$\" \"$ASD_PROBE_OWNER\"")
			beforePID := identity("PROBE_BEFORE:")
			before := string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}:#{pane_width}:#{pane_height}"))
			calls, writes := 0, 0
			allowed := true
			dial := func(ctx context.Context) (net.Conn, error) {
				calls++
				c, e := f.dial(ctx)
				if e != nil {
					return nil, e
				}
				return &probeAuditConn{c, &allowed, &writes}, nil
			}
			offer, e := terminal.ProbePSMuxTransport(ctx, dial, f.options)
			if e != nil || offer.Protocol != tc.want {
				t.Fatal("native offer mismatch", e)
			}
			if calls != 2 || writes != 4 || !allowed {
				t.Fatal("probe attached, wrote input or reused a query connection")
			}
			after := string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}:#{pane_width}:#{pane_height}"))
			if before != after {
				t.Fatal("probe changed pane identity or geometry")
			}
			send("printf '\\033[2J\\033[HPROBE_AFTER:%s:%s\\n' \"$$\" \"$ASD_PROBE_OWNER\"")
			if identity("PROBE_AFTER:") != beforePID {
				t.Fatal("probe replaced original shell")
			}
			t.Logf("native protocol=%d query-connections=%d auth/query-writes=%d original-shell-and-geometry-retained=true", offer.Protocol, calls, writes)
		})
	}
}
