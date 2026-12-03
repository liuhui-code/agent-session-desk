package updater

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Real loopback TCP/TLS, with a test-only dial route and an explicitly trusted
// server certificate. Product TLS verification/redirect policy is untouched.
func controlledDownloadClient(t *testing.T, handler http.HandlerFunc) Client {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	tr := server.Client().Transport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.DisableCompression = true
	tr.TLSClientConfig = tr.TLSClientConfig.Clone()
	cert := server.Certificate()
	if len(cert.DNSNames) > 0 {
		tr.TLSClientConfig.ServerName = cert.DNSNames[0]
	} else {
		tr.TLSClientConfig.ServerName = cert.IPAddresses[0].String()
	}
	tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	t.Cleanup(tr.CloseIdleConnections)
	c := Client{HTTP: &http.Client{Transport: tr}}
	p := c.policy()
	p.backoff = time.Millisecond
	p.headers = 3 * time.Second
	p.idle = 500 * time.Millisecond
	c.limits = &p
	return c
}
func TestDownloadTLSRetryAndFinalHostDiagnostics(t *testing.T) {
	for _, mode := range []string{"recover", "persistent", "stall", "headers"} {
		t.Run(mode, func(t *testing.T) {
			f := newDownloadFixture(t, []byte("new executable"))
			var canonical, cdn atomic.Int32
			c := controlledDownloadClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
					t.Error("credential sent")
				}
				phase := requestPhase(r)
				if phase != "program" {
					data := f.metadata
					if phase == "manifest" {
						data = f.manifest
					}
					w.Write(data)
					return
				}
				if r.Host == "github.com" {
					n := canonical.Add(1)
					http.Redirect(w, r, fmt.Sprintf("https://release-assets.githubusercontent.com/asd-windows-amd64.exe?not-real-signature=%d", n), 302)
					return
				}
				requests := cdn.Add(1)
				if mode == "persistent" || (mode == "recover" && requests == 1) {
					w.WriteHeader(502)
					w.Write([]byte("BODY_SECRET proxy-user:password sig=SIGNATURE"))
					return
				}
				if mode == "headers" {
					<-r.Context().Done()
					return
				}
				w.Header().Set("Content-Length", fmt.Sprint(len(f.product)))
				if mode == "stall" {
					w.WriteHeader(200)
					w.Write([]byte("n"))
					w.(http.Flusher).Flush()
					<-r.Context().Done()
					return
				}
				w.Write(f.product)
			})
			err := f.engine.Download(context.Background(), f.contract.Tag, c)
			if mode == "recover" {
				if err != nil || canonical.Load() != 2 || cdn.Load() != 2 {
					t.Fatal("TLS canonical recovery", err, canonical.Load(), cdn.Load())
				}
				f.check(t, true)
				return
			}
			var e *DownloadError
			if !errors.As(err, &e) || e.Stage != "program" || e.Host != "release-assets.githubusercontent.com" {
				t.Fatal("wrong final host", err)
			}
			for _, secret := range []string{"BODY_SECRET", "password", "SIGNATURE", "?"} {
				if strings.Contains(err.Error(), secret) {
					t.Fatal("TLS diagnostic leaked secret")
				}
			}
			switch mode {
			case "persistent":
				if e.Status != 502 || e.Phase != "headers" || canonical.Load() != 3 || cdn.Load() != 3 {
					t.Fatal(err, canonical.Load(), cdn.Load())
				}
			case "stall":
				if e.Status != 200 || e.Phase != "body" || e.Kind != "no progress timeout" || canonical.Load() != 1 {
					t.Fatal(err)
				}
			case "headers":
				if e.Status != 0 || e.Phase != "headers" || e.Kind != "response headers timeout" || canonical.Load() != 1 {
					t.Fatal(err)
				}
			}
			f.check(t, false)
			t.Log(err)
		})
	}
}
