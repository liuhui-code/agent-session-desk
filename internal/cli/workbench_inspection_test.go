package cli

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/updater"
)

func TestWorkbenchPreDownloadInspectionHasItsOwnShortBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(context.Background(), time.Minute)
		defer stop()
		start := time.Now()
		downloads := 0
		err := downloadForWorkbench(ctx, "tag", func(ctx context.Context) (updater.Review, error) { <-ctx.Done(); return updater.Review{}, ctx.Err() }, func(context.Context, string) error { downloads++; return nil })
		var pre *updater.PreDownloadInspectionError
		if !errors.As(err, &pre) || !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != updater.InspectionTimeout || downloads != 0 {
			t.Fatal("preflight consumed the download budget or lost identity", time.Since(start), err, downloads)
		}
	})
}

func TestWorkbenchPreflightFailureAndPendingPlanNeverStartDownload(t *testing.T) {
	for _, kind := range []string{"busy", "pending", "cancel"} {
		t.Run(kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				downloads := 0
				err := downloadForWorkbench(ctx, "tag", func(check context.Context) (updater.Review, error) {
					switch kind {
					case "busy":
						return updater.Review{}, updater.ErrBusy
					case "pending":
						return updater.Review{PlanID: "existing"}, nil
					default:
						time.AfterFunc(time.Second, cancel)
						<-check.Done()
						return updater.Review{}, check.Err()
					}
				}, func(context.Context, string) error { downloads++; return nil })
				var pre *updater.PreDownloadInspectionError
				if !errors.As(err, &pre) || downloads != 0 {
					t.Fatal("preflight failure started network or lost phase", err, downloads)
				}
				if kind == "busy" && !errors.Is(err, updater.ErrBusy) {
					t.Fatal(err)
				}
				if kind == "cancel" && !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			})
		})
	}
}
func TestWorkbenchHealthyPreflightDoesNotShortenDownloadToInspectionBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := updater.WithDownloadTimeout(context.Background())
		defer stop()
		inspections, downloads := 0, 0
		err := downloadForWorkbench(ctx, "tag", func(check context.Context) (updater.Review, error) {
			inspections++
			deadline, ok := check.Deadline()
			if !ok || time.Until(deadline) != updater.InspectionTimeout {
				t.Fatal("unbounded preflight")
			}
			return updater.Review{}, nil
		}, func(download context.Context, tag string) error {
			downloads++
			if download != ctx || download.Err() != nil || tag != "tag" {
				t.Fatal("inspection context replaced download context")
			}
			return nil
		})
		if err != nil || inspections != 1 || downloads != 1 {
			t.Fatal(err, inspections, downloads)
		}
	})
}
