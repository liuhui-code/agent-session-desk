package updater

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/backend"
)

// Uses actual fixed Windows PE/DLL bytes, but controlled program Probe,
// metadata Check/Backup and offline predicates. This is NOT native execution.
func TestFixedRuntimeBytesSurviveIsolatedProgramUpdateAndRollback(t *testing.T) {
	dir := os.Getenv("ASD_V2_FIXED_RUNTIME_DIRECTORY")
	if dir == "" {
		t.Skip("opt-in actual fixed runtime files; controlled install model only")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("absolute isolated runtime required")
	}
	e, c, program := setup(t)
	c.Compatibility.Runtime = backend.TerminalBundleFingerprints()
	originals := make(map[string][]byte)
	for name, want := range c.Compatibility.Runtime {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || sum(raw) != want {
			t.Fatal("fixed runtime profile differs", name, err)
		}
		originals[name] = raw
		if err = os.WriteFile(filepath.Join(e.Root, "terminal-runtime", name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	e.Probe = func(context.Context, string) (Probe, error) {
		return Probe{Protocol: 1, Platform: c.Platform, Revision: c.Revision, Compatibility: c.Compatibility}, nil
	}
	ctx := context.Background()
	if err := e.Stage(ctx, c, bytes.NewReader(program)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(e.Root, "data/state/metadata.sqlite3")
	work := []byte("public synthetic work after upgrade")
	if err := os.WriteFile(data, work, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	for name, want := range originals {
		raw, err := os.ReadFile(filepath.Join(e.Root, "terminal-runtime", name))
		if err != nil || !bytes.Equal(raw, want) {
			t.Fatal("runtime replaced by program-only update", name, err)
		}
	}
	raw, err := os.ReadFile(data)
	if err != nil || !bytes.Equal(raw, work) {
		t.Fatal("rollback lost current metadata", err)
	}
	status, err := e.Status(ctx)
	if err != nil || status.Pending || status.RepairRequired {
		t.Fatal("incomplete isolated transaction", status, err)
	}
}
