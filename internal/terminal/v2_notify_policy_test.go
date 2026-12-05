package terminal

import (
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
	"time"
)

func TestViewNotificationsCoalesceWithoutHealthOrPendingCaptureEvidence(t *testing.T) {
	at := time.Now().Add(-4 * time.Second)
	c := &PSMuxV2View{scope: wirev2.ViewScope{Binding: [16]byte{1}}, epoch: 2, seq: 3, viewNotifications: true, viewWake: make(chan struct{}, 1), lastControl: at, responses: 7}
	message := func(epoch, seq uint64) []byte {
		return []byte(fmt.Sprintf(`{"schema":1,"type":"view_changed","binding":"%x","view_epoch":%d,"seq":%d}`, c.scope.Binding, epoch, seq))
	}
	for range 200 {
		if err := c.acceptControl(message(2, 3)); err != nil {
			t.Fatal(err)
		}
	}
	if len(c.viewWake) != 1 || c.responses != 7 || c.lastControl != at {
		t.Fatal("notifications grew queue or invented control progress")
	}
	<-c.viewWake
	c.pendingView = &v2Operation{}
	if err := c.acceptControl(message(2, 3)); err != nil || len(c.viewWake) != 0 {
		t.Fatal("old hint behind capture queued another view", err)
	}
	c.pendingView = nil
	if err := c.acceptControl(message(1, 2)); err != nil || len(c.viewWake) != 0 {
		t.Fatal("old baseline hint rebuilt current view", err)
	}
}

func TestViewNotificationMustBeNegotiatedAndCannotAdvanceIdentity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		enabled    bool
		binding    [16]byte
		epoch, seq uint64
	}{
		{"unnegotiated", false, [16]byte{1}, 2, 3},
		{"foreign", true, [16]byte{2}, 2, 3},
		{"future-epoch", true, [16]byte{1}, 3, 3},
		{"future-seq", true, [16]byte{1}, 2, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &PSMuxV2View{scope: wirev2.ViewScope{Binding: [16]byte{1}}, epoch: 2, seq: 3, viewNotifications: tc.enabled, viewWake: make(chan struct{}, 1)}
			data := []byte(fmt.Sprintf(`{"schema":1,"type":"view_changed","binding":"%x","view_epoch":%d,"seq":%d}`, tc.binding, tc.epoch, tc.seq))
			if err := c.acceptControl(data); err == nil || !c.closed || len(c.viewWake) != 0 || c.seq != 3 || c.epoch != 2 {
				t.Fatal("invalid notification gained authority", err)
			}
		})
	}
}
