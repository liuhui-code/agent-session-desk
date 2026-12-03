package updater

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"
)

// DownloadTimeout bounds one download, including retries and verification.
// Apply/rollback and the short release-list check keep their separate limits.
const DownloadTimeout = 10 * time.Minute

// WithDownloadTimeout lets the UI/CLI share the engine's deadline diagnosis,
// while respecting any earlier cancellation or deadline from their caller.
func WithDownloadTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeoutCause(ctx, DownloadTimeout, errDownloadTotal)
}

var (
	errDownloadTotal   = errors.New("download total deadline")
	errDownloadStage   = errors.New("download stage deadline")
	errDownloadHeaders = errors.New("download headers deadline")
	errDownloadIdle    = errors.New("download no progress deadline")
)

type downloadPolicy struct {
	total, metadata, manifest, headers, idle time.Duration
	backoff, maxBackoff                      time.Duration
}

func (c Client) policy() downloadPolicy {
	if c.limits != nil {
		return *c.limits
	}
	return downloadPolicy{DownloadTimeout, 20 * time.Second, 30 * time.Second, 30 * time.Second, 30 * time.Second, 500 * time.Millisecond, 2 * time.Second}
}

// DownloadError deliberately contains no URL, response body, raw network error,
// proxy address, authentication or redirect query. Host is allowlisted only.
type DownloadError struct {
	Stage, Phase, Host, Kind string
	Status, Attempt          int
	cause                    error
}

func (e *DownloadError) Error() string {
	detail := e.Kind
	if e.Status != 0 {
		detail = fmt.Sprintf("HTTP %d", e.Status)
		if e.Kind != "HTTP response" {
			detail += "; " + e.Kind
		}
	}
	return fmt.Sprintf("release %s %s host=%s: %s (attempt %d/3)", e.Stage, e.Phase, e.Host, detail, e.Attempt)
}
func (e *DownloadError) Unwrap() error { return e.cause }
func knownDownloadHost(host string) string {
	switch host {
	case "api.github.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return host
	}
	return "unavailable"
}
func failure(stage, phase, host, kind string, attempt, status int, cause error) *DownloadError {
	return &DownloadError{stage, phase, knownDownloadHost(host), kind, status, attempt, cause}
}
func requestFailure(ctx context.Context, stage, phase, host string, attempt int, err error) *DownloadError {
	kind := "network error"
	var cause error
	switch context.Cause(ctx) {
	case errDownloadIdle:
		kind, cause = "no progress timeout", context.DeadlineExceeded
	case errDownloadHeaders:
		kind, cause = "response headers timeout", context.DeadlineExceeded
	case errDownloadTotal:
		kind, cause = "download total timeout", context.DeadlineExceeded
	case errDownloadStage:
		kind, cause = "stage timeout", context.DeadlineExceeded
	default:
		if ctx.Err() != nil {
			cause = ctx.Err()
			kind = "cancelled"
			if cause == context.DeadlineExceeded {
				kind = "caller deadline exceeded"
			}
		} else {
			var timeout net.Error
			if errors.As(err, &timeout) && timeout.Timeout() {
				kind, cause = "network timeout", context.DeadlineExceeded
			}
		}
	}
	return failure(stage, phase, host, kind, attempt, 0, cause)
}
