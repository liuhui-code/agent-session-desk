package pet

import (
	"errors"
	"reflect"
	"testing"
)

func TestResidentLayerRestoresAndReassertsNonActivatingTopmost(t *testing.T) {
	type call struct{ after, flags uintptr }
	var calls []call
	apply := func(after, flags uintptr) error {
		calls = append(calls, call{after, flags})
		return nil
	}
	r := residentLayer{hidden: true}
	posts := 0
	post := func() bool { posts++; return true }

	// Initial show or explicit tray restore must raise and reveal in one step.
	if err := r.position(true, apply); err != nil || r.hidden {
		t.Fatalf("restore did not make the pet visible: %v", err)
	}
	for range 2 {
		// Foreground changes only reassert the pet layer. Several queued
		// events before one dispatch need just one repair.
		r.queueRepair(post)
		r.queueRepair(post)
		r.repair(apply)
	}
	r.queueRepair(post)
	r.hidden = true
	r.repair(apply) // Hide happened before the queued foreground event ran.
	r.queueRepair(post)
	if err := r.position(true, apply); err != nil || r.hidden {
		t.Fatalf("tray restore after hide failed: %v", err)
	}
	const base = swpNoSize | swpNoMove | swpNoActivate
	want := []call{{hwndTopmost, base | swpShowWindow}, {hwndTopmost, base}, {hwndTopmost, base}, {hwndTopmost, base | swpShowWindow}}
	if posts != 3 || !reflect.DeepEqual(calls, want) {
		t.Fatalf("posts=%d placement=%#v, want 3 and %#v", posts, calls, want)
	}
}

func TestResidentLayerFailedOperationsRemainRetryable(t *testing.T) {
	r := residentLayer{hidden: true}
	failed := errors.New("synthetic SetWindowPos failure")
	if err := r.position(true, func(_, _ uintptr) error { return failed }); !errors.Is(err, failed) || !r.hidden {
		t.Fatal("failed restore became visible in the model")
	}
	r.hidden = false
	r.queueRepair(func() bool { return false })
	if r.repairQueued {
		t.Fatal("failed post reserved the repair slot")
	}
	calls := 0
	for range 2 {
		r.queueRepair(func() bool { return true })
		r.repair(func(_, _ uintptr) error { calls++; return failed })
	}
	if calls != 2 || r.repairQueued {
		t.Fatal("failed repair prevented the next foreground event")
	}
}
