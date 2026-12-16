package attentionhttp

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

type Sink interface {
	Attention(context.Context, string) (session.AttentionItem, error)
	PendingAttention(context.Context) ([]session.AttentionItem, error)
	ReportAttention(context.Context, session.AgentCredential, session.AttentionEvent) (session.AttentionItem, error)
}
type Listener struct {
	config                   Config
	bindings                 []Binding
	sink                     Sink
	client                   *http.Client
	retry, refresh, lifetime time.Duration
}

func New(c Config, bindings []Binding, sink Sink, client *http.Client) (*Listener, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	if len(bindings) == 0 || len(bindings) > 128 || sink == nil {
		return nil, fmt.Errorf("HTTP attention requires 1..128 explicit Run bindings and a sink")
	}
	seen := map[string]bool{}
	for _, b := range bindings {
		if !validExternal(b.AgentSession) || b.Credential.Validate() != nil || seen[b.AgentSession] {
			return nil, fmt.Errorf("invalid or duplicate HTTP attention binding")
		}
		seen[b.AgentSession] = true
	}
	if client == nil {
		client = &http.Client{Transport: &http.Transport{Proxy: nil, ResponseHeaderTimeout: 5 * time.Second, MaxConnsPerHost: 2, MaxIdleConns: 2, IdleConnTimeout: 30 * time.Second}}
	}
	copyClient := *client
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Listener{c, append([]Binding(nil), bindings...), sink, &copyClient, time.Second, 10 * time.Second, 60 * time.Second}, nil
}
func (l *Listener) get(ctx context.Context, address string, stream bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP attention request")
	}
	req.Header.Set("Accept", "application/json")
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP attention read unavailable")
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP attention read returned status %d", resp.StatusCode)
	}
	if stream {
		media, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		if media != "text/event-stream" {
			resp.Body.Close()
			return nil, fmt.Errorf("HTTP attention subscription must be SSE")
		}
	}
	return resp, nil
}

// Run owns one subscription and bounded reconnect worker for the entire server.
// health reports source availability, never a request's resolution or CLI ready.
func (l *Listener) Run(ctx context.Context, health func(bool)) {
	report := func(ok bool) {
		if health != nil {
			health(ok)
		}
	}
	defer l.client.CloseIdleConnections()
	var nextFallback time.Time
	for ctx.Err() == nil {
		report(false)
		if !l.connected(ctx, report) && ctx.Err() == nil && !time.Now().Before(nextFallback) {
			// An unavailable SSE endpoint must not hide a readable pending list.
			// Keep this serialized with normal reconciliation, and throttle even
			// failed GETs so the one-second reconnect loop cannot amplify reads.
			_ = l.calibrate(ctx)
			nextFallback = time.Now().Add(l.refresh)
		}
		report(false)
		timer := time.NewTimer(l.retry)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
func (l *Listener) calibrate(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return l.reconcile(ctx)
}
func (l *Listener) connected(parent context.Context, report func(bool)) (subscribed bool) {
	ctx, cancel := context.WithTimeout(parent, l.lifetime)
	defer cancel()
	resp, err := l.get(ctx, l.config.EventsURL, true)
	if err != nil {
		return
	}
	subscribed = true
	defer resp.Body.Close()
	events := make(chan streamEvent, 64)
	done := make(chan struct{})
	go func() { defer close(done); readSSE(ctx, resp.Body, events) }()
	defer func() { cancel(); resp.Body.Close(); <-done }()
	// Subscribe before reading the snapshot. The reader buffers a bounded prefix
	// during GET, and overflow ends the connection so the next GET repairs gaps.
	err = l.calibrate(ctx)
	report(err == nil)
	tick := time.NewTicker(l.refresh)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			report(l.calibrate(ctx) == nil)
		case e, ok := <-events:
			if !ok || e.err != nil {
				return
			}
			r, state, decodeErr := l.decodeEvent(e.name, e.data)
			if decodeErr != nil {
				return
			}
			if state == "" {
				continue
			}
			if _, bound := l.binding(r.Session); !bound {
				continue
			}
			if err = l.apply(ctx, r, state); err != nil {
				return
			}
			// A later snapshot also removes an asked event already settled while the
			// initial snapshot was in flight. No replay cursor is assumed.
			report(l.calibrate(ctx) == nil)
		}
	}
}
