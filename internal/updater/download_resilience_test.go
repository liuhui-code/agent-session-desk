package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type downloadFixture struct {
	engine                      Engine
	contract                    Contract
	manifest, metadata, product []byte
	before                      map[string]string
}

func newDownloadFixture(t *testing.T, product []byte) *downloadFixture {
	t.Helper()
	e, c, _ := setup(t)
	c.Size = int64(len(product))
	c.SHA256 = sum(product)
	previous := []byte("previous executable")
	if err := os.WriteFile(filepath.Join(e.Root, "previous.exe"), previous, 0600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(e.Root, "alpha.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	document["asd_update"] = State{Protocol: 1, Previous: Record{Entry: "previous.exe", SHA256: sum(previous), Revision: strings.Repeat("a", 40), Compatibility: c.Compatibility}, Owned: map[string]string{}, Tag: "v0.1.0-alpha.4"}
	raw, _ = json.Marshal(document)
	if err := os.WriteFile(filepath.Join(e.Root, "alpha.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	e.Probe = func(context.Context, string) (Probe, error) {
		t.Fatal("download executed a candidate")
		return Probe{}, nil
	}
	e.Backup = func(context.Context, string, string) error { t.Fatal("download entered backup"); return nil }
	e.Offline = func(context.Context, func() error) error { t.Fatal("download entered apply"); return nil }
	f := &downloadFixture{engine: e, contract: c, product: product}
	f.manifest, _ = json.Marshal(c)
	a := func(name string, b []byte) map[string]any {
		return map[string]any{"name": name, "size": len(b), "state": "uploaded", "digest": "sha256:" + sum(b), "browser_download_url": repoURL + c.Tag + "/" + name}
	}
	f.metadata, _ = json.Marshal(map[string]any{"tag_name": c.Tag, "assets": []any{a("asd-update.json", f.manifest), a(c.Product, product)}})
	f.before = f.snapshot(t)
	return f
}
func (f *downloadFixture) snapshot(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(f.engine.Root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(f.engine.Root, path)
		if rel == filepath.Join(work, "lock") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[rel] = sum(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func (f *downloadFixture) check(t *testing.T, pending bool) {
	t.Helper()
	s, err := f.engine.Status(context.Background())
	if err != nil || s.Current != "old.exe" || s.Previous != "previous.exe" || s.Pending != pending || s.RepairRequired {
		t.Fatal("wrong installation state", s, err)
	}
	for p, digest := range f.before {
		b, err := os.ReadFile(filepath.Join(f.engine.Root, p))
		if err != nil || sum(b) != digest {
			t.Fatal("existing file changed", p, err)
		}
	}
	if !pending && !reflect.DeepEqual(f.before, f.snapshot(t)) {
		t.Fatal("failed download left update files")
	}
}
func (f *downloadFixture) response(r *http.Request) *http.Response {
	data := f.metadata
	if strings.HasSuffix(r.URL.Path, "asd-update.json") {
		data = f.manifest
	} else if strings.HasSuffix(r.URL.Path, ".exe") || r.URL.Host == "release-assets.githubusercontent.com" {
		data = f.product
	}
	return &http.Response{StatusCode: 200, Header: make(http.Header), Request: r, Body: io.NopCloser(strings.NewReader(string(data)))}
}
func requestPhase(r *http.Request) string {
	if strings.HasSuffix(r.URL.Path, "asd-update.json") {
		return "manifest"
	}
	if strings.HasSuffix(r.URL.Path, ".exe") || r.URL.Host == "release-assets.githubusercontent.com" {
		return "program"
	}
	return "metadata"
}
func TestDownloadRetriesTemporary502FromCanonicalURL(t *testing.T) {
	for _, phase := range []string{"metadata", "manifest", "program"} {
		t.Run(phase, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new executable"))
			canonical, cdn := 0, 0
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
					t.Error("credential attached")
				}
				if requestPhase(r) != phase {
					return f.response(r), nil
				}
				if r.URL.Host == "release-assets.githubusercontent.com" {
					cdn++
					res := f.response(r)
					if cdn == 1 {
						res.StatusCode = 502
						res.Body = io.NopCloser(strings.NewReader("sensitive response body"))
					}
					return res, nil
				}
				canonical++
				res := f.response(r)
				if phase == "metadata" {
					if canonical == 1 {
						res.StatusCode = 502
					}
					return res, nil
				}
				res.StatusCode = 302
				res.Header.Set("Location", "https://release-assets.githubusercontent.com/"+r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]+"?not-a-real-signature="+strings.Repeat("x", canonical))
				return res, nil
			})}}
			if err := f.engine.Download(context.Background(), f.contract.Tag, c); err != nil {
				t.Fatal("first temporary 502 must recover automatically", err)
			}
			if canonical != 2 || (phase != "metadata" && cdn != 2) {
				t.Fatal("retry did not begin at canonical URL", canonical, cdn)
			}
			f.check(t, true)
		})
	}
}

func TestDownloadPersistentResponsesAreBoundedAndRedacted(t *testing.T) {
	for _, phase := range []string{"metadata", "manifest", "program"} {
		t.Run(phase, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new executable"))
			calls := 0
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if requestPhase(r) != phase {
					return f.response(r), nil
				}
				calls++
				res := f.response(r)
				res.StatusCode = 502
				res.Body = io.NopCloser(strings.NewReader("BODY_SECRET https://proxy-user:password@proxy.test/?sig=SIGNATURE"))
				return res, nil
			})}}
			p := c.policy()
			p.backoff = time.Millisecond
			c.limits = &p
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			var e *DownloadError
			if !errors.As(err, &e) || e.Stage != phase || e.Phase != "headers" || e.Status != 502 || e.Attempt != 3 || calls != 3 {
				t.Fatal("incorrect bounded status diagnosis", err, calls)
			}
			if e.Host != "api.github.com" && e.Host != "github.com" {
				t.Fatal("wrong final host", e.Host)
			}
			for _, secret := range []string{"BODY_SECRET", "proxy-user", "password", "SIGNATURE", "?sig="} {
				if strings.Contains(fmt.Sprint(err), secret) {
					t.Fatal("diagnostic leaked sensitive content")
				}
			}
			f.check(t, false)
		})
	}
}
func TestDownloadNonTemporaryStatusDoesNotRetry(t *testing.T) {
	for _, status := range []int{401, 403, 404, 429} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new"))
			calls := 0
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				res := f.response(r)
				res.StatusCode = status
				return res, nil
			})}}
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			var e *DownloadError
			if !errors.As(err, &e) || e.Status != status || calls != 1 {
				t.Fatal(err, calls)
			}
			f.check(t, false)
		})
	}
}
func TestDownloadNetworkErrorDoesNotExposeUnderlyingURLOrProxy(t *testing.T) {
	f := newDownloadFixture(t, []byte("new"))
	c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		return nil, &url.Error{Op: "Get", URL: "https://release-assets.githubusercontent.com/private?sig=SIGNATURE", Err: errors.New("http://proxy-user:password@proxy.test BODY_SECRET")}
	})}}
	err := f.engine.Download(context.Background(), f.contract.Tag, c)
	var e *DownloadError
	if !errors.As(err, &e) || e.Phase != "headers" || e.Kind != "network error" {
		t.Fatal(err)
	}
	for _, format := range []string{"%s", "%+v", "%#v"} {
		for _, secret := range []string{"SIGNATURE", "BODY_SECRET", "proxy-user", "password"} {
			if strings.Contains(fmt.Sprintf(format, err), secret) {
				t.Fatal("raw transport error retained")
			}
		}
	}
	f.check(t, false)
}
func TestDownloadChecksumFailureKeepsPreviousAndData(t *testing.T) {
	for _, phase := range []string{"manifest", "program"} {
		t.Run(phase, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new"))
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				res := f.response(r)
				if requestPhase(r) == phase {
					data := f.manifest
					if phase == "program" {
						data = f.product
					}
					bad := append([]byte(nil), data...)
					bad[0] ^= 1
					res.Body = io.NopCloser(bytes.NewReader(bad))
				}
				return res, nil
			})}}
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			var e *DownloadError
			if !errors.As(err, &e) || e.Stage != phase || e.Phase != "verify" || e.Status != 200 {
				t.Fatal("missing verification diagnosis", err)
			}
			f.check(t, false)
		})
	}
}

func TestDownloadOtherTransientStatusesAndRetryAfterAreBounded(t *testing.T) {
	for _, status := range []int{503, 504} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new"))
			calls := 0
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				res := f.response(r)
				if requestPhase(r) == "program" {
					calls++
					if calls == 1 {
						res.StatusCode = status
					}
				}
				return res, nil
			})}}
			p := c.policy()
			p.backoff = time.Millisecond
			c.limits = &p
			if err := f.engine.Download(context.Background(), f.contract.Tag, c); err != nil || calls != 2 {
				t.Fatal(err, calls)
			}
			f.check(t, true)
		})
	}
	t.Run("server-delays-beyond-bound", func(t *testing.T) {
		f := newDownloadFixture(t, []byte("new"))
		calls := 0
		c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			res := f.response(r)
			res.StatusCode = 503
			res.Header.Set("Retry-After", "120")
			return res, nil
		})}}
		err := f.engine.Download(context.Background(), f.contract.Tag, c)
		if err == nil || calls != 1 {
			t.Fatal("server delay was ignored or slept without bound", err, calls)
		}
		f.check(t, false)
	})
}
func TestDownloadBodyErrorsStayScopedAndRedacted(t *testing.T) {
	for _, phase := range []string{"metadata", "manifest", "program"} {
		t.Run(phase, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new"))
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				res := f.response(r)
				if requestPhase(r) == phase {
					res.Body = io.NopCloser(secretDownloadReader{})
				}
				return res, nil
			})}}
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			var e *DownloadError
			if !errors.As(err, &e) || e.Stage != phase || e.Phase != "body" || e.Status != 200 {
				t.Fatal(err)
			}
			if strings.Contains(fmt.Sprintf("%+v", err), "SIGNATURE") {
				t.Fatal("body error leaked raw context")
			}
			f.check(t, false)
		})
	}
}

type secretDownloadReader struct{}

func (secretDownloadReader) Read([]byte) (int, error) {
	return 0, errors.New("BODY_SECRET https://proxy-user:password@proxy.test/path?sig=SIGNATURE")
}

func TestDownloadDeclaredSizeAndTruncatedBodyNeverPublishPending(t *testing.T) {
	for _, mode := range []string{"short", "long"} {
		t.Run(mode, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new"))
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				res := f.response(r)
				if requestPhase(r) == "program" {
					body := "n"
					if mode == "long" {
						body = "new-excess"
					}
					res.Body = io.NopCloser(strings.NewReader(body))
				}
				return res, nil
			})}}
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			var e *DownloadError
			if !errors.As(err, &e) || e.Stage != "program" {
				t.Fatal(err)
			}
			if mode == "long" && e.Phase != "verify" {
				t.Fatal("overlong stream lost verification diagnosis", err)
			}
			if mode == "short" && (!errors.Is(err, io.ErrUnexpectedEOF) || e.Phase != "body") {
				t.Fatal("EOF diagnosis lost", err)
			}
			f.check(t, false)
		})
	}
}

func TestDownloadOverflowRetryAfterDoesNotRetryEarlierThanServerWindow(t *testing.T) {
	for _, header := range []string{"2147483648", "999999999999999999999999999999"} {
		t.Run(header, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new"))
			calls := 0
			c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				res := f.response(r)
				res.StatusCode = 503
				res.Header.Set("Retry-After", header)
				return res, nil
			})}}
			p := c.policy()
			p.backoff = time.Millisecond
			c.limits = &p
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			if err == nil || calls != 1 {
				t.Fatal("oversized server wait was ignored", calls, err)
			}
			f.check(t, false)
		})
	}
}
