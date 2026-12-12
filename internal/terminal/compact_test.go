package terminal_test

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
)

type compactConnectionTrace struct {
	call  int
	steps []string
}

func compactOrderedTraces(t *testing.T, transcript <-chan compactConnectionTrace) [2][]string {
	t.Helper()
	var traces [2][]string
	for range traces {
		trace := <-transcript
		if trace.call < 1 || trace.call > len(traces) || traces[trace.call-1] != nil {
			t.Fatal("duplicate or unexpected compact connection identity", trace.call)
		}
		traces[trace.call-1] = trace.steps
	}
	return traces
}

func compactPeer(t *testing.T, capability string, ack string, frame string) (func(context.Context) (net.Conn, error), <-chan compactConnectionTrace) {
	t.Helper()
	transcript := make(chan compactConnectionTrace, 2)
	var mu sync.Mutex
	calls := 0
	var peers []net.Conn
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, p := range peers {
			p.Close()
		}
	})
	return func(ctx context.Context) (net.Conn, error) {
		a, b := net.Pipe()
		mu.Lock()
		calls++
		call := calls
		peers = append(peers, b)
		mu.Unlock()
		go func() {
			defer b.Close()
			var steps []string
			defer func() { transcript <- compactConnectionTrace{call, steps} }()
			r := bufio.NewReader(b)
			read := func() string {
				line, _ := r.ReadString('\n')
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "AUTH ") {
					steps = append(steps, "AUTH")
				} else {
					steps = append(steps, line)
				}
				return line
			}
			if !strings.HasPrefix(read(), "AUTH ") {
				return
			}
			fmt.Fprintln(b, "OK")
			command := read()
			if call == 1 {
				if command != capabilityQueryForTest {
					return
				}
				io.WriteString(b, capability)
				return
			}
			if ack != "" {
				if command != "PERSISTENT ASD-VIEW-1" {
					return
				}
				io.WriteString(b, ack)
			} else if command != "PERSISTENT" {
				return
			}
			for range 3 {
				if read() == "" {
					return
				}
			}
			io.WriteString(b, frame+"\n")
			// Keep the view alive through Next. The client closes it explicitly.
			for {
				if _, err := r.ReadByte(); err != nil {
					return
				}
			}
		}()
		return a, nil
	}, transcript
}

func TestDialPSMuxNegotiatesViewBeforeAttachAndFirstFrame(t *testing.T) {
	frame := strings.TrimSuffix(firstFrame, "}") + `,"asd_view":"compact-v1"}`
	dial, transcript := compactPeer(t, "ASD-VIEW-CAPABILITIES 1 compact-v1 2097152\n", "ASD-VIEW compact-v1 2097152\n", frame)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c, err := terminal.DialPSMux(ctx, dial, terminal.PSMuxOptions{Key: "synthetic", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if err != nil {
		t.Fatal("negotiated first frame unavailable", err)
	}
	if _, err = c.Next(ctx); err != nil {
		t.Fatal(err)
	}
	c.Close()
	traces := compactOrderedTraces(t, transcript)
	first, second := traces[0], traces[1]
	if strings.Join(first, "|") != "AUTH|"+capabilityQueryForTest {
		t.Fatal(first)
	}
	if strings.Join(second, "|") != "AUTH|PERSISTENT ASD-VIEW-1|client-attach|client-size 8 2|dump-state" {
		t.Fatal(second)
	}
}

func TestDialPSMuxOldBackendUsesSeparateLegacyConnection(t *testing.T) {
	dial, transcript := compactPeer(t, "ERROR: unknown command: ASD-VIEW-CAPABILITIES\n", "", firstFrame)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c, err := terminal.DialPSMux(ctx, dial, terminal.PSMuxOptions{Key: "synthetic", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Next(ctx); err != nil {
		t.Fatal(err)
	}
	c.Close()
	traces := compactOrderedTraces(t, transcript)
	a, b := traces[0], traces[1]
	if strings.Join(a, "|") != "AUTH|"+capabilityQueryForTest || strings.Join(b, "|") != "AUTH|PERSISTENT|client-attach|client-size 8 2|dump-state" {
		t.Fatal(a, b)
	}
}
func TestDialPSMuxInvalidCapabilityNeverAttachesOrFallsBack(t *testing.T) {
	for _, reply := range []string{"ASD-VIEW-CAPABILITIES 2 compact-v1 2097152\n", "ASD-VIEW-CAPABILITIES 1 compact-v1 8388608\n", "ASD-VIEW-CAPABILITIES 1 compact-v1 2097152", "ERROR: denied\n", strings.Repeat("x", 300) + "\n"} {
		t.Run(fmt.Sprint(len(reply)), func(t *testing.T) {
			dial, transcript := compactPeer(t, reply, "", firstFrame)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			c, err := terminal.DialPSMux(ctx, dial, terminal.PSMuxOptions{Key: "synthetic", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
			if c != nil || err == nil {
				t.Fatal("invalid capability granted a view", c, err)
			}
			trace := <-transcript
			if trace.call != 1 {
				t.Fatal("invalid capability opened another connection", trace.call)
			}
			a := trace.steps
			if strings.Join(a, "|") != "AUTH|"+capabilityQueryForTest {
				t.Fatal(a)
			}
			select {
			case extra := <-transcript:
				t.Fatal("unexpected retry", extra)
			default:
			}
		})
	}
}
func TestDialPSMuxRejectsBadAckAndUnnegotiatedFirstFrame(t *testing.T) {
	for _, tc := range []struct{ ack, frame string }{
		{"ASD-VIEW compact-v2 2097152\n", firstFrame},
		{"ASD-VIEW compact-v1 2097152", firstFrame},
		{"ASD-VIEW compact-v1 2097152\n", firstFrame},
		{"ASD-VIEW compact-v1 2097152\n", `ASD-VIEW-ERROR frame-limit 3000000 2097152`},
	} {
		t.Run(fmt.Sprint(len(tc.ack), len(tc.frame)), func(t *testing.T) {
			dial, _ := compactPeer(t, compactCapabilityForTest, tc.ack, tc.frame)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			c, err := terminal.DialPSMux(ctx, dial, terminal.PSMuxOptions{Key: "synthetic", Session: "asd_test", Pane: 7, Width: 8, Height: 2})
			if c != nil || err == nil {
				t.Fatal("invalid compact constructor granted authority", c, err)
			}
		})
	}
}

const compactCapabilityForTest = "ASD-VIEW-CAPABILITIES 1 compact-v1 2097152\n"

const capabilityQueryForTest = "ASD-VIEW-CAPABILITIES ; display-message -p ASD-VIEW-UNSUPPORTED"

func TestCompactTracesUseConnectionIdentityWhenCompletionIsReversed(t *testing.T) {
	transcript := make(chan compactConnectionTrace, 2)
	transcript <- compactConnectionTrace{2, []string{"legacy"}}
	transcript <- compactConnectionTrace{1, []string{"probe"}}
	traces := compactOrderedTraces(t, transcript)
	if strings.Join(traces[0], "|") != "probe" || strings.Join(traces[1], "|") != "legacy" {
		t.Fatal(traces)
	}
}
