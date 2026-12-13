package backend

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// Only public, synthetic frames. The ordinary backend's exact transport policy
// is used; the peer cannot launch, resize or send data to any real process.
func TestOrdinaryTerminalSelectionCompatibilityAndHardFailure(t *testing.T) {
	full, _ := (wirev2.BaseFeatures | wirev2.InputReceipt | wirev2.Viewport | wirev2.CopyState).Capability()
	partial, _ := wirev2.BaseFeatures.Capability()
	const compact = "ASD-VIEW-CAPABILITIES 1 compact-v1 2097152\n"
	const legacy = "ERROR: unknown command: ASD-VIEW-CAPABILITIES\n"
	for _, tc := range []struct {
		name          string
		prefer, small bool
		offer         string
		bad           bool
		calls         int
	}{
		{"accepted-profile-old-legacy", true, false, wirev2.CapabilityUnsupported, false, 3},
		{"accepted-profile-old-compact", true, true, wirev2.CapabilityUnsupported, false, 3},
		{"historical-policy-retains-v1", false, true, "", false, 2},
		{"malformed-v2-no-fallback", true, false, "ASD broken\n", true, 1},
		{"partial-v2-no-fallback", true, false, string(partial), true, 1},
		{"bind-failure-no-fallback", true, false, string(full), true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			var mu sync.Mutex
			var trace []string
			var peers []net.Conn
			var wg sync.WaitGroup
			calls := 0
			dial := func(context.Context) (net.Conn, error) {
				a, b := net.Pipe()
				mu.Lock()
				calls++
				peers = append(peers, b)
				mu.Unlock()
				wg.Add(1)
				go func() {
					defer wg.Done()
					defer b.Close()
					_ = b.SetDeadline(time.Now().Add(2 * time.Second))
					r := bufio.NewReader(b)
					auth, e := r.ReadString('\n')
					if e != nil || auth != "AUTH synthetic\n" {
						return
					}
					if _, e = io.WriteString(b, "OK\n"); e != nil {
						return
					}
					command, e := r.ReadString('\n')
					if e != nil {
						return
					}
					command = strings.TrimSpace(command)
					mu.Lock()
					trace = append(trace, command)
					mu.Unlock()
					switch {
					case command == wirev2.CapabilityQuery:
						io.WriteString(b, tc.offer)
						return
					case strings.HasPrefix(command, "ASD-VIEW-CAPABILITIES"):
						if tc.small {
							io.WriteString(b, compact)
						} else {
							io.WriteString(b, legacy)
						}
						return
					case command == "PERSISTENT ASD-TRANSPORT-2":
						io.WriteString(b, "BAD\n")
						return
					case command == "PERSISTENT ASD-VIEW-1":
						io.WriteString(b, "ASD-VIEW compact-v1 2097152\n")
					case command == "PERSISTENT":
					default:
						return
					}
					for range 3 {
						if _, e = r.ReadString('\n'); e != nil {
							return
						}
					}
					frame := `{"session_name":"owned","layout":{"type":"leaf","id":7,"rows":2,"cols":8,"active":true,"rows_v2":[{"runs":[]},{"runs":[]}]}}`
					if tc.small {
						frame = strings.TrimSuffix(frame, "}") + `,"asd_view":"compact-v1"}`
					}
					if _, e = fmt.Fprintln(b, frame); e != nil {
						return
					}
					io.Copy(io.Discard, r)
				}()
				return a, nil
			}
			defer func() {
				mu.Lock()
				for _, peer := range peers {
					peer.Close()
				}
				mu.Unlock()
				wg.Wait()
			}()
			options := terminal.PSMuxOptions{Key: "synthetic", Session: "owned", SessionID: "session", RunID: "run", Pane: 7, Width: 8, Height: 2}
			prepared := 0
			c, e := openTerminalTransport(ctx, dial, options, tc.prefer, func() error { prepared++; return nil })
			wantPrepared := 0
			if tc.name == "bind-failure-no-fallback" {
				wantPrepared = 1
			}
			if prepared != wantPrepared {
				t.Fatal("native binding configured before v2 negotiation", prepared)
			}
			if tc.bad {
				if e == nil || c != nil {
					if c != nil {
						c.Close()
					}
					t.Fatal("hard failure was concealed", e)
				}
			} else {
				if e != nil || c == nil {
					t.Fatal("old runtime fallback failed", e)
				}
				s, e := c.Next(ctx)
				if e != nil {
					c.Close()
					t.Fatal(e)
				}
				s.Release()
				c.Close()
			}
			mu.Lock()
			count := calls
			steps := append([]string(nil), trace...)
			mu.Unlock()
			if count != tc.calls {
				t.Fatal("unexpected retry, bind or fallback", count, steps)
			}
			attaches := 0
			for _, s := range steps {
				if strings.HasPrefix(s, "PERSISTENT") {
					attaches++
				}
			}
			expected := 1
			if tc.bad && tc.calls == 1 {
				expected = 0
			}
			if attaches != expected {
				t.Fatal("view attached more than once or on invalid offer", steps)
			}
		})
	}
}
