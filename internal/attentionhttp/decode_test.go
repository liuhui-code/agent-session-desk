package attentionhttp

import (
	"context"
	"strings"
	"testing"
)

func TestConfiguredEnvelopeAndSSEEventNames(t *testing.T) {
	l, db, _ := fixture(t)
	l.config.Fields.EventType = ""
	l.config.Fields.EventData = "/wrapper/payload"
	l.config.Fields.RequestID = "/request/key"
	l.config.Fields.EndRequestID = "/request/key"
	l.config.Fields.SessionID = "/owner"
	data := []byte(`{"wrapper":{"payload":{"request":{"key":"q-custom"},"owner":"native-a"}}}`)
	for _, name := range []string{"permission.asked", "question.asked", "question.rejected"} {
		if e := l.accept(context.Background(), name, data); e != nil {
			t.Fatal(e)
		}
	}
	rows, e := db.PendingAttention(context.Background())
	if e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
}
func TestSSEMultilineAndOversizeFailClosed(t *testing.T) {
	for _, tc := range []struct {
		input string
		name  string
		data  string
		bad   bool
	}{
		{": keepalive\nevent: question.asked\ndata: {\ndata: \"x\":1}\n\n", "question.asked", "{\n\"x\":1}", false},
		{"data: " + strings.Repeat("x", 33000) + "\n\n", "", "", true},
	} {
		out := make(chan streamEvent, 4)
		readSSE(context.Background(), strings.NewReader(tc.input), out)
		got, ok := <-out
		if !ok || (got.err != nil) != tc.bad || got.name != tc.name || string(got.data) != tc.data {
			t.Fatal(got, ok)
		}
	}
}
func TestConfigRejectsAmbiguousAndWritableEndpoints(t *testing.T) {
	l, _, _ := fixture(t)
	for _, mutate := range []func(*Config){
		func(c *Config) { c.CompleteSnapshot = false },
		func(c *Config) { c.EventsURL = "file:///tmp/event" },
		func(c *Config) { c.PendingURL = "http://different-host/question" },
		func(c *Config) { c.Fields.RequestID = "id" },
	} {
		c := l.config
		mutate(&c)
		if _, e := New(c, l.bindings, l.sink, nil); e == nil {
			t.Fatal("invalid config accepted", c)
		}
	}
}
