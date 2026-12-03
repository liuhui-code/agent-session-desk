package terminal_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

type transportReply struct {
	auth, reply string
	wait        <-chan struct{}
	queried     chan<- struct{}
}

func transportProbePeer(t *testing.T, replies ...transportReply) (func(context.Context) (net.Conn, error), func() []string) {
	t.Helper()
	var mu sync.Mutex
	var transcript []string
	var peers []net.Conn
	calls := 0
	t.Cleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, p := range peers {
			p.Close()
		}
	})
	dial := func(context.Context) (net.Conn, error) {
		mu.Lock()
		call := calls
		calls++
		mu.Unlock()
		if call >= len(replies) {
			return nil, errors.New("unexpected synthetic dial")
		}
		a, b := net.Pipe()
		mu.Lock()
		peers = append(peers, b)
		mu.Unlock()
		reply := replies[call]
		go func() {
			defer b.Close()
			r := bufio.NewReader(b)
			auth, e := r.ReadString('\n')
			if e != nil {
				return
			}
			if auth != "AUTH synthetic\n" {
				return
			}
			mu.Lock()
			transcript = append(transcript, "AUTH")
			mu.Unlock()
			if _, e = io.WriteString(b, reply.auth); e != nil || reply.auth != "OK\n" {
				return
			}
			query, e := r.ReadString('\n')
			if e != nil {
				return
			}
			mu.Lock()
			transcript = append(transcript, strings.TrimSuffix(query, "\n"))
			mu.Unlock()
			if reply.queried != nil {
				reply.queried <- struct{}{}
			}
			if reply.wait != nil {
				<-reply.wait
			}
			_, _ = io.WriteString(b, reply.reply)
		}()
		return a, nil
	}
	return dial, func() []string { mu.Lock(); defer mu.Unlock(); return append([]string(nil), transcript...) }
}
func probeOptions() terminal.PSMuxOptions {
	return terminal.PSMuxOptions{Key: "synthetic", Session: "owned", Width: 120, Height: 32, Pane: 0}
}
func TestTransportProbeUsesExactFallbackWithoutAttach(t *testing.T) {
	v2, _ := wirev2.BaseFeatures.Capability()
	for _, tc := range []struct {
		name    string
		replies []transportReply
		want    terminal.PSMuxProtocol
		queries []string
	}{
		{"v2", []transportReply{{auth: "OK\n", reply: string(v2)}}, terminal.PSMuxV2, []string{"AUTH", wirev2.CapabilityQuery}},
		{"compact", []transportReply{{auth: "OK\n", reply: wirev2.CapabilityUnsupported}, {auth: "OK\n", reply: compactCapabilityForTest}}, terminal.PSMuxCompact, []string{"AUTH", wirev2.CapabilityQuery, "AUTH", capabilityQueryForTest}},
		{"legacy", []transportReply{{auth: "OK\n", reply: wirev2.CapabilityUnsupported}, {auth: "OK\n", reply: "ERROR: unknown command: ASD-VIEW-CAPABILITIES\n"}}, terminal.PSMuxLegacy, []string{"AUTH", wirev2.CapabilityQuery, "AUTH", capabilityQueryForTest}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dial, steps := transportProbePeer(t, tc.replies...)
			offer, e := terminal.ProbePSMuxTransport(context.Background(), dial, probeOptions())
			if e != nil || offer.Protocol != tc.want {
				t.Fatal("offer mismatch", e)
			}
			if !reflect.DeepEqual(steps(), tc.queries) {
				t.Fatal("unexpected query, attach or input", steps())
			}
		})
	}
}
func TestTransportProbeDamageAndAuthNeverFallBack(t *testing.T) {
	for _, tc := range []transportReply{{auth: "NO private-key-or-path\n"}, {auth: "OK\n", reply: "ASD-TRANSPORT-UNSUPPORTED\n"}, {auth: "OK\n", reply: "ERROR: private-key-or-path\n"}, {auth: "OK\n", reply: strings.TrimSuffix(wirev2.CapabilityUnsupported, "\n")}, {auth: "OK\n", reply: strings.Repeat("x", 513) + "\n"}} {
		dial, steps := transportProbePeer(t, tc)
		_, e := terminal.ProbePSMuxTransport(context.Background(), dial, probeOptions())
		if e == nil {
			t.Fatal("bad peer accepted")
		}
		if len(steps()) > 2 {
			t.Fatal("failed query caused fallback")
		}
		for _, s := range []string{fmt.Sprint(e), fmt.Sprintf("%+v", e), fmt.Sprintf("%#v", e)} {
			if strings.Contains(s, "private-key-or-path") {
				t.Fatal("diagnostic leaked peer text")
			}
		}
	}
}
func TestTransportProbeCancellationAndContextBoundedRead(t *testing.T) {
	for _, deadline := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		if deadline {
			ctx, cancel = context.WithTimeout(context.Background(), 40*time.Millisecond)
		}
		queried := make(chan struct{}, 1)
		dial, steps := transportProbePeer(t, transportReply{auth: "OK\n", wait: ctx.Done(), queried: queried})
		if !deadline {
			go func() { <-queried; cancel() }()
		}
		start := time.Now()
		_, e := terminal.ProbePSMuxTransport(ctx, dial, probeOptions())
		cancel()
		if e == nil || time.Since(start) > time.Second || len(steps()) > 2 || (!deadline && len(steps()) != 2) {
			t.Fatal("cancel/timeout fell back or exceeded budget", e)
		}
		if !deadline && !errors.Is(e, context.Canceled) {
			t.Fatal("cancellation cause lost", e)
		}
		if deadline && !errors.Is(e, context.DeadlineExceeded) {
			var p *wirev2.Error
			if !errors.As(e, &p) || p.Reason != "timeout" {
				t.Fatal("deadline classification lost", e)
			}
		}
	}
}
func TestSafeFailureFactoryKeepsCauseWithoutDiagnosticPayload(t *testing.T) {
	cause := errors.New("private-key-or-path")
	e := wirev2.NewFailure("capability-reply-read", "read-failed", 512, 3, cause)
	if !errors.Is(e, cause) {
		t.Fatal("typed cause lost")
	}
	data, _ := json.Marshal(e)
	if strings.Contains(fmt.Sprintf("%+v %#v %s", e, e, data), "private-key-or-path") {
		t.Fatal("failure factory exposed cause")
	}
}

func TestTransportProbeFailureDoesNotClaimLegacyOffer(t *testing.T) {
	dial, _ := transportProbePeer(t, transportReply{auth: "DENIED\n"})
	offer, e := terminal.ProbePSMuxTransport(context.Background(), dial, probeOptions())
	if e == nil || offer.Protocol == terminal.PSMuxLegacy {
		t.Fatal("failed discovery returned a legacy offer")
	}
}

func TestTransportProbeBoundsAuthBeforeDial(t *testing.T) {
	opts := probeOptions()
	opts.Key = strings.Repeat("k", wirev2.MaxCapabilityBytes)
	dialed := false
	dial := func(context.Context) (net.Conn, error) { dialed = true; return nil, errors.New("synthetic") }
	if _, e := terminal.ProbePSMuxTransport(context.Background(), dial, opts); e == nil || dialed {
		t.Fatal("oversized auth reached endpoint")
	}
}

func TestTransportProbeReportsStageAndActualBytesWithoutInventingDeclaredLength(t *testing.T) {
	dial, _ := transportProbePeer(t, transportReply{auth: "DENIED\n"})
	_, e := terminal.ProbePSMuxTransport(context.Background(), dial, probeOptions())
	var p *wirev2.Error
	if !errors.As(e, &p) || p.Phase != "capability-auth-read" || p.Read != 7 || p.Declared != 0 {
		t.Fatalf("LF record has no declared length: %v", e)
	}
}
