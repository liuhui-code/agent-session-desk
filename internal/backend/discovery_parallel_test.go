package backend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

func TestDiscoveryReadsIndependentSessionsWithinBudget(t *testing.T) {
	b, dir, records := newDiscoveryFixture(t, 6)
	if err := os.WriteFile(filepath.Join(dir, "overlap"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	rows, err := b.List(ctx)
	if err != nil || len(rows) != len(records) {
		t.Fatalf("concurrent discovery did not finish: %d rows, %v", len(rows), err)
	}
	for i, row := range rows {
		if row.ID != records[i].SessionID || row.RunID != records[i].RunID || row.TerminalState != session.TerminalAvailable {
			t.Fatalf("unexpected discovery row %d: %+v", i, row)
		}
	}
}

func TestDiscoveryWaitingForOtherListHonorsDeadline(t *testing.T) {
	b, dir, _ := newDiscoveryFixture(t, 1)
	first, release := holdDiscoveryList(t, b, dir)
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	second := make(chan error, 1)
	go func() { _, err := b.List(ctx); second <- err }()
	select {
	case err := <-second:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("waiting discovery returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("waiting discovery exceeded its deadline while another list held the snapshot")
	}
	release()
	if err := <-first; err != nil {
		t.Fatalf("waiting caller cancelled the current discovery: %v", err)
	}
}

func TestDiscoveryDoesNotPublishSnapshotInvalidatedByStop(t *testing.T) {
	b, dir, _ := newDiscoveryFixture(t, 1)
	rows, err := b.List(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("could not seed discovery: %+v, %v", rows, err)
	}
	first, release := holdDiscoveryList(t, b, dir)
	stopped := make(chan error, 1)
	go func() { stopped <- b.Stop(context.Background(), rows[0]) }()
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("confirmed stop was held behind a discovery snapshot")
	}
	release()
	if err := <-first; err == nil {
		t.Fatal("discovery accepted a snapshot that had raced with a confirmed stop")
	}
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != 0 {
		t.Fatalf("stopped Session returned after a fresh observation: %+v, %v", rows, err)
	}
}

func TestDiscoveryNativeDeadlinePreventsPublishingPartialSnapshot(t *testing.T) {
	b, dir, records := newDiscoveryFixture(t, 2)
	writeDiscoveryMarker(t, dir, "pane-timeout")
	rows, err := b.List(context.Background())
	var original *commandError
	if len(rows) != 0 || !errors.Is(err, context.DeadlineExceeded) || !errors.As(err, &original) {
		t.Fatalf("native pane deadline was not preserved: %+v, %v", rows, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pane-fallback")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("deadline immediately repeated the pane command")
	}
	if err := os.Remove(filepath.Join(dir, "pane-timeout")); err != nil {
		t.Fatal(err)
	}
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != len(records) {
		t.Fatalf("fresh successful observation was blocked: %+v, %v", rows, err)
	}
}

func TestDiscoveryDeadlineKeepsOmittedOriginalHint(t *testing.T) {
	b, dir, records := newDiscoveryFixture(t, 2)
	rows, err := b.List(context.Background())
	if err != nil || len(rows) != len(records) {
		t.Fatalf("could not seed discovery: %+v, %v", rows, err)
	}
	writeDiscoveryMarker(t, dir, "omit-first")
	writeDiscoveryMarker(t, dir, "metadata-timeout")
	rows, err = b.List(context.Background())
	if len(rows) != 0 || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("omitted original timeout presented a definitive listing: %+v, %v", rows, err)
	}
	if err := os.Remove(filepath.Join(dir, "metadata-timeout")); err != nil {
		t.Fatal(err)
	}
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != len(records) || rows[0].ID != records[0].SessionID {
		t.Fatalf("temporarily unreachable original disappeared instead of being verified: %+v, %v", rows, err)
	}
}

func TestDiscoveryColdRegistryCandidateMustBeVerified(t *testing.T) {
	b, dir, records := newDiscoveryFixture(t, 1)
	writeDiscoveryMarker(t, dir, "global-no-server")
	writeDiscoveryMarker(t, b.dataDir, b.namespace+"__"+fixtureBackendName(records[0])+".port")
	writeDiscoveryMarker(t, dir, "target-no-server")
	rows, err := b.List(context.Background())
	if len(rows) != 0 || err == nil {
		t.Fatalf("unreadable registered candidate was treated as a confirmed empty list: %+v, %v", rows, err)
	}
	if err := os.Remove(filepath.Join(dir, "target-no-server")); err != nil {
		t.Fatal(err)
	}
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != 1 || rows[0].ID != records[0].SessionID || rows[0].TerminalState != session.TerminalAvailable {
		t.Fatalf("exact target was not independently recovered: %+v, %v", rows, err)
	}
}

func TestDiscoveryEmptyNamespaceRevalidatesRetiredOriginal(t *testing.T) {
	b, dir, _ := newDiscoveryFixture(t, 1)
	rows, err := b.List(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("could not seed discovery: %+v, %v", rows, err)
	}
	writeDiscoveryMarker(t, dir, "global-no-server")
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("global no-server discarded an original which still answered: %+v, %v", rows, err)
	}
	writeDiscoveryMarker(t, dir, "target-no-server")
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != 0 {
		t.Fatalf("globally empty namespace with an absent original was not observed: %+v, %v", rows, err)
	}
}

func TestDiscoveryEmptyNamespaceRejectsChangedExactTarget(t *testing.T) {
	b, dir, records := newDiscoveryFixture(t, 1)
	rows, err := b.List(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("could not seed discovery: %+v, %v", rows, err)
	}
	writeDiscoveryMarker(t, dir, "global-no-server")
	records[0].PaneID = "%9"
	saveDiscoveryRecords(t, dir, records)
	rows, err = b.List(context.Background())
	if len(rows) != 0 || err == nil {
		t.Fatalf("an answering target with changed pane was misclassified as absent: %+v, %v", rows, err)
	}
}

func TestDiscoveryForgetsAllMissingHintsFromOneObservation(t *testing.T) {
	b, dir, records := newDiscoveryFixture(t, 3)
	rows, err := b.List(context.Background())
	if err != nil || len(rows) != len(records) {
		t.Fatalf("could not seed discovery: %+v, %v", rows, err)
	}
	writeDiscoveryMarker(t, dir, "two-targets-gone")
	if rows, err := b.List(context.Background()); len(rows) != 0 || err == nil {
		t.Fatalf("first incomplete observation published rows: %+v, %v", rows, err)
	}
	rows, err = b.List(context.Background())
	if err != nil || len(rows) != 1 || rows[0].ID != records[2].SessionID {
		t.Fatalf("missing identities required multiple extra polls: %+v, %v", rows, err)
	}
}

func writeDiscoveryMarker(t *testing.T, dir, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
		t.Fatal(err)
	}
}

func holdDiscoveryList(t *testing.T, b *Backend, dir string) (<-chan error, func()) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "hold-list"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	release := func() { _ = os.WriteFile(filepath.Join(dir, "release-list"), nil, 0600) }
	done := make(chan struct{})
	result := make(chan error, 1)
	t.Cleanup(func() { release(); <-done })
	go func() {
		defer close(done)
		_, err := b.List(context.Background())
		result <- err
	}()
	if !fixtureWait(filepath.Join(dir, "list-held")) {
		t.Fatal("fixture did not hold the first list")
	}
	return result, release
}

func newDiscoveryFixture(t *testing.T, count int) (*Backend, string, []liveRecord) {
	t.Helper()
	b := newFake(t)
	dir := filepath.Join(b.dataDir, "discovery")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASD_TEST_DISCOVERY_FIXTURE", dir)
	records := make([]liveRecord, count)
	for i := range records {
		records[i] = liveRecord{Schema: 1, SessionID: fmt.Sprintf("%032x", i+1), RunID: fmt.Sprintf("%032x", i+count+1), PaneID: fmt.Sprintf("%%%d", i+1), Title: fmt.Sprintf("fixture-%02d", i+1), Command: "shell"}
	}
	saveDiscoveryRecords(t, dir, records)
	return b, dir, records
}

func saveDiscoveryRecords(t *testing.T, dir string, records []liveRecord) {
	t.Helper()
	data, err := json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "records.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func fixtureBackendName(r liveRecord) string { return "asd_" + r.SessionID + "_" + r.RunID }

func serveDiscoveryFixture(dir string, args []string) int {
	data, err := os.ReadFile(filepath.Join(dir, "records.json"))
	var records []liveRecord
	if err != nil || json.Unmarshal(data, &records) != nil || len(args) < 5 {
		return 2
	}
	args = args[4:]
	_, twoGone := os.Stat(filepath.Join(dir, "two-targets-gone"))
	if args[0] == "list-sessions" {
		if _, err := os.Stat(filepath.Join(dir, "global-no-server")); err == nil {
			fmt.Fprintln(os.Stderr, "psmux: no server running on backend")
			return 1
		}
		_, stopped := os.Stat(filepath.Join(dir, "stopped"))
		if _, err := os.Stat(filepath.Join(dir, "hold-list")); err == nil {
			if err := os.WriteFile(filepath.Join(dir, "list-held"), nil, 0600); err != nil || !fixtureWait(filepath.Join(dir, "release-list")) {
				return 2
			}
		}
		if stopped == nil {
			return 0
		}
		_, omitted := os.Stat(filepath.Join(dir, "omit-first"))
		for i, r := range records {
			if (omitted == nil && i == 0) || (twoGone == nil && i < 2) {
				continue
			}
			fmt.Fprintln(os.Stdout, fixtureBackendName(r))
		}
		return 0
	}
	for i, r := range records {
		name := fixtureBackendName(r)
		switch {
		case len(args) >= 3 && args[0] == "-t" && args[1] == name && args[2] == "show-options":
			if _, err := os.Stat(filepath.Join(dir, "target-no-server")); err == nil || (twoGone == nil && i < 2) {
				fmt.Fprintln(os.Stderr, "no server running on session")
				return 1
			}
			if _, err := os.Stat(filepath.Join(dir, "metadata-timeout")); err == nil && i == 0 {
				fmt.Fprintln(os.Stderr, "Failed to read reply: timed out (os error 10060)")
				return 1
			}
			if _, err := os.Stat(filepath.Join(dir, "overlap")); err == nil && i < 2 {
				if err := os.WriteFile(filepath.Join(dir, fmt.Sprint(i)), nil, 0600); err != nil || !fixtureWait(filepath.Join(dir, fmt.Sprint(1-i))) {
					return 2
				}
			}
			data, err := encodeRecord(r)
			if err != nil {
				return 2
			}
			fmt.Fprintln(os.Stdout, data)
			return 0
		case len(args) >= 5 && args[0] == "display-message" && args[1] == "-t" && args[2] == name+":."+r.PaneID:
			if _, err := os.Stat(filepath.Join(dir, "pane-timeout")); err == nil && i == 0 {
				if args[4] == "#{pane_id}|#{pane_dead}" {
					_ = os.WriteFile(filepath.Join(dir, "pane-fallback"), nil, 0600)
				}
				fmt.Fprintln(os.Stderr, "Failed to read reply: timed out (os error 10060)")
				return 1
			}
			fmt.Fprintln(os.Stdout, r.PaneID+"|0|shell")
			return 0
		case len(args) >= 3 && args[0] == "kill-session" && args[1] == "-t" && args[2] == name:
			if err := os.WriteFile(filepath.Join(dir, "stopped"), nil, 0600); err == nil {
				return 0
			}
		}
	}
	return 2
}

func fixtureWait(path string) bool {
	until := time.Now().Add(4 * time.Second)
	for time.Now().Before(until) {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			return err == nil
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}
