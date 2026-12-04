package terminal_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestProducerReplyFailuresHaveDistinctSafeReasonsAndRevokeInput(t *testing.T) {
	for _, tc := range []struct{ record, want string }{
		{"ASD-VIEW-ERROR resource-limit", "resource budget exhausted"},
		{"ASD-VIEW-ERROR reply-timeout", "reply wait expired"},
		{"ASD-VIEW-ERROR reply-ended", "reply producer ended"},
		{"ASD-VIEW-ERROR input-write-failed", "input write failed"},
		{"ASD-VIEW-ERROR input-queue-limit", "input queue budget exhausted"},
		{"ASD-VIEW-ERROR input-queue-timeout", "input queue wait expired"},
		{"ASD-VIEW-ERROR input-target-changed", "input target changed"},
		{"ASD-VIEW-ERROR input-write-failed private-fixture-suffix", "invalid terminal view error"},
		{"ASD-VIEW-ERROR resource-limit private-fixture-suffix", "invalid terminal view error"},
	} {
		t.Run(tc.record, func(t *testing.T) {
			live, peer := compactStreamingPeer(t)
			fmt.Fprintln(peer, tc.record)
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			_, err := live.Next(ctx)
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private-fixture-suffix") {
				t.Fatalf("unsafe or ambiguous producer error: %v", err)
			}
			if err = live.SendText(ctx, "not-replayed"); err == nil {
				t.Fatal("failed view retained input authority")
			}
		})
	}
}
