package updater

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestReviewProbeDeadlineKeepsContextIdentity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e, c, product := setup(t)
		if err := e.Stage(context.Background(), c, bytes.NewReader(product)); err != nil {
			t.Fatal(err)
		}
		e.Probe = func(ctx context.Context, _ string) (Probe, error) { <-ctx.Done(); return Probe{}, ctx.Err() }
		ctx, stop := context.WithTimeout(context.Background(), InspectionTimeout)
		defer stop()
		running := Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility}
		r, err := e.Review(ctx, filepath.Join(e.Root, "old.exe"), running)
		if !errors.Is(err, context.DeadlineExceeded) || r.PlanID != "" {
			t.Fatal("probe timeout misreported as broken candidate", r, err)
		}
	})
}
func TestReviewCannotReturnAuthorityAfterCancellation(t *testing.T) {
	e, c, product := setup(t)
	if err := e.Stage(context.Background(), c, bytes.NewReader(product)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	running := Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility}
	e.Probe = func(context.Context, string) (Probe, error) { cancel(); return running, nil }
	r, err := e.Review(ctx, filepath.Join(e.Root, "old.exe"), running)
	if !errors.Is(err, context.Canceled) || r.PlanID != "" {
		t.Fatal("cancelled review returned update authority", r, err)
	}
}

func TestReviewLockContentionIsBusyAndHealthyInstallRecoversWithoutMutation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDownloadFixture(t, []byte("new"))
		ctx, stop := context.WithTimeout(context.Background(), InspectionTimeout)
		defer stop()
		held, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
		go func() {
			done <- f.engine.locked(context.Background(), func(*files) error { close(held); <-release; return nil })
		}()
		<-held
		running := Probe{Protocol: 1, Platform: f.contract.Platform, Revision: f.contract.Revision, Compatibility: f.contract.Compatibility}
		start := time.Now()
		r, err := f.engine.Review(ctx, filepath.Join(f.engine.Root, "old.exe"), running)
		close(release)
		if end := <-done; end != nil {
			t.Fatal(end)
		}
		if !errors.Is(err, ErrBusy) || errors.Is(err, context.DeadlineExceeded) || r.PlanID != "" || time.Since(start) != 0 {
			t.Fatal("nonblocking lock became a deadline", r, err, time.Since(start))
		}
		r, err = f.engine.Review(ctx, filepath.Join(f.engine.Root, "old.exe"), running)
		if err != nil || r.PlanID != "" {
			t.Fatal("healthy installation rejected after lock release", r, err)
		}
		f.check(t, false)
		t.Log("lock contention => ErrBusy immediately; normal Review succeeds; old/previous/data unchanged")
	})
}

func TestSlowDownloadDeadlineAndFreshRealReviewKeepInstallationIntact(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := newDownloadFixture(t, bytes.Repeat([]byte{'n'}, 1000))
		c := Client{HTTP: &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
			res := f.response(r)
			if requestPhase(r) == "program" {
				res.Body = &oneByteProgress{ctx: r.Context(), remaining: 1000}
			}
			return res, nil
		})}}
		download, stop := WithDownloadTimeout(context.Background())
		defer stop()
		start := time.Now()
		transferErr := f.engine.Download(download, f.contract.Tag, c)
		if !errors.Is(transferErr, context.DeadlineExceeded) || time.Since(start) != DownloadTimeout {
			t.Fatal("slow transfer did not reach total budget", transferErr, time.Since(start))
		}
		running := Probe{Protocol: 1, Platform: f.contract.Platform, Revision: f.contract.Revision, Compatibility: f.contract.Compatibility}
		// This is exactly the already-expired context used by Alpha 5/6 post-D.
		if _, err := f.engine.Review(download, filepath.Join(f.engine.Root, "old.exe"), running); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal("shared context diagnostic not reproduced", err)
		}
		fresh, cancel := context.WithTimeout(context.Background(), InspectionTimeout)
		defer cancel()
		review, err := f.engine.Review(fresh, filepath.Join(f.engine.Root, "old.exe"), running)
		if err != nil || review.PlanID != "" {
			t.Fatal("healthy install poisoned by transfer failure", review, err)
		}
		f.check(t, false)
		t.Log("real Download total timeout; expired-context Review => deadline; independent Review => available; old/previous/data intact; no pending")
	})
}
func TestInspectionReaderStopsBeforeAnotherReadAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reads := 0
	r := inspectionReader{ctx: ctx, reader: inspectionReaderFunc(func(p []byte) (int, error) { reads++; p[0] = 'x'; cancel(); return 1, nil })}
	n, err := r.Read(make([]byte, 1))
	if n != 1 || !errors.Is(err, context.Canceled) {
		t.Fatal(n, err)
	}
	if _, err = r.Read(make([]byte, 1)); !errors.Is(err, context.Canceled) || reads != 1 {
		t.Fatal("cancelled inspection continued file reads", reads, err)
	}
}

type inspectionReaderFunc func([]byte) (int, error)

func (f inspectionReaderFunc) Read(p []byte) (int, error) { return f(p) }
