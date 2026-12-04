//go:build !windows

package terminal_test

import (
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestEndpointEventCustodyTimeoutIsIndependentOfPongAndOriginalShell(t *testing.T) {
	f := endpointFixture(t)
	p := subscribedEventPeer(t, f)
	defer p.conn.Close()
	peer := subscribedEventPeer(t, f)
	defer peer.conn.Close()
	eventShellCommand(t, f, "printf '"+eventOSC("public acknowledgement deadline")+"'")
	p.event(t, 1, "public acknowledgement deadline")
	peer.event(t, 1, "public acknowledgement deadline")
	peer.receipt(t, "event_received", 1)
	peer.receipt(t, "event_consumed", 1)
	peer.ping(t)
	start := time.Now()
	for i := 0; i < 20; i++ {
		p.ping(t)
		time.Sleep(100 * time.Millisecond)
	}
	m, e := p.decoder.NextControl(p.reader)
	if e != nil {
		t.Fatal("event acknowledgement deadline lost terminal cause", e)
	}
	cause, ok := wirev2.DecodeEndpointFailure(m.Data)
	if !ok || !strings.Contains(cause.Error(), "peer-endpoint: event-receive-timeout") {
		t.Fatal("event custody timeout collapsed into idle/probe/view error", cause)
	}
	peer.ping(t)
	endpointShellMarker(t, f, `printf '\033[HEVENT_TIMEOUT_SHELL_KEPT\n'`, "EVENT_TIMEOUT_SHELL_KEPT")
	t.Logf("event custody deadline observed after %s; pongs did not renew it; peer and original shell kept", time.Since(start))
}
