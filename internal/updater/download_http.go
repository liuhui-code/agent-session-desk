package updater

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func assetHost(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" {
		return false
	}
	switch u.Host {
	case "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	}
	return false
}
func (c Client) client(binary bool) *http.Client {
	h := http.Client{}
	if c.HTTP != nil {
		h = *c.HTTP
	}
	h.Jar = nil
	if h.Transport == nil {
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.DisableCompression = true
		h.Transport = t
	}
	if binary {
		h.CheckRedirect = func(r *http.Request, via []*http.Request) error {
			if len(via) > 3 || !assetHost(r.URL) {
				return fmt.Errorf("asset redirect refused")
			}
			return nil
		}
	} else {
		h.CheckRedirect = func(*http.Request, []*http.Request) error { return fmt.Errorf("metadata redirect refused") }
	}
	return &h
}
func canonicalDownload(stage, address string) bool {
	if stage == "metadata" {
		return strings.HasPrefix(address, apiURL) && tagPattern.MatchString(strings.TrimPrefix(address, apiURL))
	}
	leaf := "asd-update.json"
	if stage == "program" {
		leaf = "asd-windows-amd64.exe"
	} else if stage != "manifest" {
		return false
	}
	rest := strings.TrimPrefix(address, repoURL)
	tag, tail, ok := strings.Cut(rest, "/")
	return strings.HasPrefix(address, repoURL) && ok && tagPattern.MatchString(tag) && tail == leaf
}
func retryDelay(header string, attempt int, p downloadPolicy) (time.Duration, bool) {
	delay := min(p.backoff*time.Duration(1<<uint(attempt-1)), p.maxBackoff)
	if header != "" {
		seconds, err := strconv.ParseInt(header, 10, 64)
		if errors.Is(err, strconv.ErrRange) {
			return 0, false
		}
		wait := time.Duration(0)
		if err == nil && seconds >= 0 {
			if seconds > int64(p.maxBackoff/time.Second) {
				return 0, false
			}
			wait = time.Duration(seconds) * time.Second
		} else if date, err := http.ParseTime(header); err == nil {
			wait = time.Until(date)
		}
		if wait > p.maxBackoff {
			return 0, false
		}
		delay = max(delay, wait)
	}
	return delay, true
}
func waitDownloadRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
func (c Client) get(ctx context.Context, address, stage string, expected int64) (*downloadBody, error) {
	if !canonicalDownload(stage, address) {
		return nil, failure(stage, "headers", "unavailable", "canonical URL refused", 1, 0, nil)
	}
	p := c.policy()
	ctx, cancelTotal := context.WithTimeoutCause(ctx, p.total, errDownloadTotal)
	start, _ := url.Parse(address)
	binary := stage != "metadata"
	h := c.client(binary)
	guard := h.CheckRedirect
	owned := c.HTTP == nil || c.HTTP.Transport == nil
	cleanup := func() {
		cancelTotal()
		if owned {
			h.CloseIdleConnections()
		}
	}
	handedOff := false
	defer func() {
		if !handedOff {
			cleanup()
		}
	}()
	for attempt := 1; attempt <= 3; attempt++ {
		if ctx.Err() != nil {
			return nil, requestFailure(ctx, stage, "headers", start.Hostname(), attempt, ctx.Err())
		}
		host := start.Hostname()
		refused := false
		h.CheckRedirect = func(r *http.Request, via []*http.Request) error {
			if err := guard(r, via); err != nil {
				refused = true
				return err
			}
			host = r.URL.Hostname()
			return nil
		}
		attemptCtx, cancel := context.WithCancelCause(ctx)
		timer := time.AfterFunc(p.headers, func() { cancel(errDownloadHeaders) })
		req, err := http.NewRequestWithContext(attemptCtx, "GET", address, nil)
		if err != nil {
			timer.Stop()
			cancel(context.Canceled)
			return nil, failure(stage, "headers", host, "request refused", attempt, 0, nil)
		}
		req.Header.Set("User-Agent", "agent-session-desk")
		req.Header.Set("Accept", "application/vnd.github+json")
		if binary {
			req.Header.Set("Accept", "application/octet-stream")
		}
		res, err := h.Do(req)
		timer.Stop()
		if err != nil {
			var e *DownloadError
			if refused {
				e = failure(stage, "headers", host, "redirect refused", attempt, 0, nil)
			} else {
				e = requestFailure(attemptCtx, stage, "headers", host, attempt, err)
			}
			cancel(context.Canceled)
			if res != nil {
				res.Body.Close()
			}
			return nil, e
		}
		if res.StatusCode == 200 {
			handedOff = true
			return watchDownloadBody(attemptCtx, cancel, res.Body, stage, host, attempt, expected, p.idle, cleanup), nil
		}
		status, after := res.StatusCode, res.Header.Get("Retry-After")
		cancel(context.Canceled)
		res.Body.Close()
		e := failure(stage, "headers", host, "HTTP response", attempt, status, nil)
		delay, retry := retryDelay(after, attempt, p)
		if attempt == 3 || !retry || (status != 502 && status != 503 && status != 504) {
			return nil, e
		}
		if err := waitDownloadRetry(ctx, delay); err != nil {
			return nil, requestFailure(ctx, stage, "headers", host, attempt, err)
		}
	}
	return nil, failure(stage, "headers", start.Hostname(), "retry limit reached", 3, 0, nil)
}
