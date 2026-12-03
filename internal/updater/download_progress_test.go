package updater

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Test-only producer: respects the actual request cancellation, not a second
// artificial watchdog. The production pipeline still writes/hashes real files.
type pacedDownload struct {
	ctx    context.Context
	data   []byte
	delay  time.Duration
	offset int
	closed chan struct{}
	once   sync.Once
}

func (b *pacedDownload) Read(p []byte) (int, error) {
	if b.offset == len(b.data) {
		return 0, io.EOF
	}
	timer := time.NewTimer(b.delay)
	defer timer.Stop()
	select {
	case <-b.ctx.Done():
		return 0, b.ctx.Err()
	case <-b.closed:
		return 0, io.ErrClosedPipe
	case <-timer.C:
	}
	n := copy(p, b.data[b.offset:])
	b.offset += n
	return n, nil
}
func (b *pacedDownload) Close() error { b.once.Do(func() { close(b.closed) }); return nil }
func TestDownloadProgressingAlpha6SizedBodySurvivesOldTwoMinuteLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		product := bytes.Repeat([]byte{'p'}, 26894336)
		f := newDownloadFixture(t, product)
		// Exercise Client{} and its real cloned DefaultTransport policy. A
		// custom Client with Timeout=0 would mask the old two-minute bug.
		var servers sync.WaitGroup
		defer servers.Wait()
		original := http.DefaultTransport
		tr := original.(*http.Transport).Clone()
		tr.Proxy = nil
		tr.ForceAttemptHTTP2 = false
		tr.DialTLSContext = func(ctx context.Context, network, address string) (net.Conn, error) {
			server, client := net.Pipe()
			servers.Add(1)
			go func() {
				defer servers.Done()
				defer server.Close()
				req, err := http.ReadRequest(bufio.NewReader(server))
				if err != nil {
					return
				}
				data := f.metadata
				delay := time.Duration(0)
				if requestPhase(req) == "manifest" {
					data = f.manifest
				} else if requestPhase(req) == "program" {
					data = product
					delay = 500 * time.Millisecond
				}
				if _, err = fmt.Fprintf(server, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", len(data)); err != nil {
					return
				}
				for len(data) > 0 {
					time.Sleep(delay)
					n := min(len(data), 32*1024)
					if _, err = server.Write(data[:n]); err != nil {
						return
					}
					data = data[n:]
				}
			}()
			return client, nil
		}
		http.DefaultTransport = tr
		defer func() { tr.CloseIdleConnections(); http.DefaultTransport = original }()
		c := Client{}

		start := time.Now()
		if err := f.engine.Download(context.Background(), f.contract.Tag, c); err != nil {
			t.Fatal("continuously progressing body rejected", time.Since(start), err)
		}
		elapsed := time.Since(start)
		if elapsed <= 2*time.Minute || elapsed >= 10*time.Minute {
			t.Fatal("did not exercise the old deadline", elapsed)
		}
		f.check(t, true)
		t.Logf("real bytes=%d; virtual elapsed=%s; staged only; old/previous/data unchanged", len(product), elapsed)
	})
}

// Test reader which intentionally relies only on Close to release a blocked
// Read, exercising the watchdog's cancellation/close path rather than a fake
// reader independently watching the same context.
type stoppedDownload struct {
	closed chan struct{}
	once   sync.Once
	first  bool
}

func (b *stoppedDownload) Read(p []byte) (int, error) {
	if !b.first {
		b.first = true
		p[0] = 'n'
		return 1, nil
	}
	<-b.closed
	return 0, io.ErrClosedPipe
}
func (b *stoppedDownload) Close() error { b.once.Do(func() { close(b.closed) }); return nil }
func TestDownloadStoppedBodyAndCancellationCleanOwnTemporaryFile(t *testing.T) {
	for _, mode := range []string{"idle", "cancel", "total-progress", "headers", "retry-cancel"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				product := []byte("new")
				if mode == "total-progress" {
					product = bytes.Repeat([]byte{'n'}, 100)
				}
				f := newDownloadFixture(t, product)
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls := 0
				var blocked *stoppedDownload
				c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
					if requestPhase(r) != "program" {
						return f.response(r), nil
					}
					calls++
					if mode == "headers" {
						<-r.Context().Done()
						return nil, r.Context().Err()
					}
					res := f.response(r)
					if mode == "retry-cancel" {
						res.StatusCode = 502
						time.AfterFunc(100*time.Millisecond, cancel)
						return res, nil
					}
					if mode == "total-progress" {
						res.Body = &oneByteProgress{ctx: r.Context(), remaining: 100}
						return res, nil
					}
					blocked = &stoppedDownload{closed: make(chan struct{})}
					res.Body = blocked
					if mode == "cancel" {
						time.AfterFunc(time.Second, cancel)
					}
					return res, nil
				})}}
				p := c.policy()
				if mode == "total-progress" {
					p.total = 3 * time.Second
				}
				c.limits = &p
				start := time.Now()
				err := f.engine.Download(ctx, f.contract.Tag, c)
				var e *DownloadError
				if !errors.As(err, &e) || e.Stage != "program" {
					t.Fatal("missing scoped timeout/cancel diagnosis", err)
				}
				want, phase := "no progress timeout", "body"
				switch mode {
				case "cancel", "retry-cancel":
					want = "cancelled"
				case "headers":
					want, phase = "response headers timeout", "headers"
				case "total-progress":
					want = "download total timeout"
				}
				if mode == "retry-cancel" {
					phase = "headers"
				}
				if e.Kind != want || e.Phase != phase || calls != 1 {
					t.Fatal("wrong timeout or repeated partial stream", err, calls)
				}
				if mode == "cancel" || mode == "retry-cancel" {
					if !errors.Is(err, context.Canceled) {
						t.Fatal("cancellation identity lost", err)
					}
				} else if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal("deadline identity lost", err)
				}
				f.check(t, false)
				t.Logf("mode=%s virtual elapsed=%s diagnosis=%s", mode, time.Since(start), err)
			})
		})
	}
}

type oneByteProgress struct {
	ctx       context.Context
	remaining int
}

func (b *oneByteProgress) Read(p []byte) (int, error) {
	if b.remaining == 0 {
		return 0, io.EOF
	}
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-b.ctx.Done():
		return 0, b.ctx.Err()
	case <-timer.C:
	}
	b.remaining--
	p[0] = 'n'
	return 1, nil
}
func (b *oneByteProgress) Close() error { return nil }

func TestDownloadRetryBackoffAndTotalBudgetUseOneBoundedClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDownloadFixture(t, []byte("new"))
		var starts []time.Duration
		begin := time.Now()
		c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			res := f.response(r)
			if requestPhase(r) == "program" {
				starts = append(starts, time.Since(begin))
				res.StatusCode = 502
			}
			return res, nil
		})}}
		err := f.engine.Download(context.Background(), f.contract.Tag, c)
		if err == nil || !reflect.DeepEqual(starts, []time.Duration{0, 500 * time.Millisecond, 1500 * time.Millisecond}) {
			t.Fatal("unbounded or immediate retries", starts, err)
		}
		f.check(t, false)
	})
}
func TestDownloadZeroByteReadsDoNotCountAsProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDownloadFixture(t, []byte("new"))
		c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			res := f.response(r)
			if requestPhase(r) == "program" {
				res.Body = &emptyDownload{ctx: r.Context()}
			}
			return res, nil
		})}}
		start := time.Now()
		err := f.engine.Download(context.Background(), f.contract.Tag, c)
		var e *DownloadError
		if !errors.As(err, &e) || e.Kind != "no progress timeout" || time.Since(start) != 30*time.Second {
			t.Fatal("empty reads reset watchdog", err, time.Since(start))
		}
		f.check(t, false)
	})
}

type emptyDownload struct{ ctx context.Context }

func (b *emptyDownload) Read([]byte) (int, error) {
	select {
	case <-b.ctx.Done():
		return 0, b.ctx.Err()
	case <-time.After(time.Second):
		return 0, nil
	}
}
func (b *emptyDownload) Close() error { return nil }
