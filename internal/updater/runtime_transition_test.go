package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProgramOnlyUpdateRejectsBothRuntimeDirectionsWithoutChangingInstallation(t *testing.T) {
	for _, name := range []string{"legacy-to-compact", "compact-to-legacy", "legacy-to-v2", "v2-to-legacy", "compact-to-v2", "v2-to-compact"} {
		t.Run(name, func(t *testing.T) {
			e, c, p := setup(t)
			before := map[string][]byte{}
			for _, rel := range []string{"old.exe", "alpha.json", "data/state/metadata.sqlite3", "terminal-runtime/psmux.exe"} {
				data, err := os.ReadFile(filepath.Join(e.Root, rel))
				if err != nil {
					t.Fatal(err)
				}
				before[rel] = data
			}
			c.Compatibility.Runtime["psmux.exe"] = sum([]byte(name))
			if err := e.Stage(context.Background(), c, bytes.NewReader(p)); err == nil {
				t.Fatal("runtime mismatch staged")
			}
			for rel, data := range before {
				now, err := os.ReadFile(filepath.Join(e.Root, rel))
				if err != nil || !bytes.Equal(now, data) {
					t.Fatal("installation changed", rel, err)
				}
			}
			status, err := e.Status(context.Background())
			if err != nil || status.Pending || status.RepairRequired {
				t.Fatal("mismatch left pending transaction", status, err)
			}
		})
	}
}

func TestProgramOnlyRollbackRejectsPreviousRuntimeContractWithoutSwitching(t *testing.T) {
	for _, name := range []string{"legacy-to-compact", "compact-to-legacy", "legacy-to-v2", "v2-to-legacy", "compact-to-v2", "v2-to-compact"} {
		t.Run(name, func(t *testing.T) {
			e, c, p := setup(t)
			ctx := context.Background()
			if err := e.Stage(ctx, c, bytes.NewReader(p)); err != nil {
				t.Fatal(err)
			}
			if _, err := e.Apply(ctx); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(e.Root, "alpha.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]json.RawMessage
			if err = json.Unmarshal(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}), &doc); err != nil {
				t.Fatal(err)
			}
			var state State
			if err = json.Unmarshal(doc["asd_update"], &state); err != nil {
				t.Fatal(err)
			}
			state.Previous.Compatibility.Runtime["psmux.exe"] = sum([]byte(name))
			doc["asd_update"], _ = json.Marshal(state)
			raw, _ = json.Marshal(doc)
			if err = os.WriteFile(path, raw, 0600); err != nil {
				t.Fatal(err)
			}
			e.Probe = func(context.Context, string) (Probe, error) {
				return Probe{Protocol: 1, Platform: "windows/amd64", Revision: state.Previous.Revision, Compatibility: state.Previous.Compatibility}, nil
			}
			beforeData, _ := os.ReadFile(filepath.Join(e.Root, "data/state/metadata.sqlite3"))
			if _, err = e.Rollback(ctx); err == nil {
				t.Fatal("cross runtime rollback switched")
			}
			after, _ := os.ReadFile(path)
			afterData, _ := os.ReadFile(filepath.Join(e.Root, "data/state/metadata.sqlite3"))
			if !bytes.Equal(raw, after) || !bytes.Equal(beforeData, afterData) {
				t.Fatal("refused rollback changed installation")
			}
			status, err := e.Status(ctx)
			if err != nil || status.Pending || status.RepairRequired {
				t.Fatal(status, err)
			}
		})
	}
}
