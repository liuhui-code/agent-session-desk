package ui

import (
	"context"
	"errors"

	"github.com/liuhui-code/agent-session-desk/internal/updater"
)

func installationOutcome(step string, review updater.Review, err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return step + ": timed out; state unknown"
	case errors.Is(err, context.Canceled):
		return step + ": cancelled; state unknown"
	case errors.Is(err, updater.ErrBusy):
		return step + ": busy; state unknown"
	case err != nil:
		return step + ": failed: " + label(err.Error())
	case review.PlanID != "":
		return step + ": verified staged candidate"
	default:
		return step + ": available; no staged candidate"
	}
}

func updateOutcome(action string, r releaseResult) string {
	name := "Update operation"
	step := "Installation check"
	switch action {
	case "check":
		name = "Release query"
	case "download":
		name, step = "Download", "Installation recheck"
	case "discard":
		name, step = "Discard", "Installation recheck"
	}
	message := name + " completed"
	var preflight *updater.PreDownloadInspectionError
	if errors.As(r.err, &preflight) {
		message = installationOutcome("Pre-download installation check", updater.Review{}, preflight.Err) + "; download not started"
	} else if r.err != nil {
		message = name + " failed: " + label(r.err.Error())
	}
	return message + "\n" + installationOutcome(step, r.review, r.inspectErr)
}
