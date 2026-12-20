package backend

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMarkdownDirectoryUsesOriginalPaneAndRejectsUnknown(t *testing.T) {
	b := newFake(t)
	target := startFake(t, b)
	directory := filepath.Join(t.TempDir(), "中文 folder")
	t.Setenv("ASD_TEST_PANE_DIRECTORY", directory)
	got, err := b.CurrentDirectory(context.Background(), target)
	if err != nil || got != directory {
		t.Fatalf("%q %v", got, err)
	}
	for _, bad := range []string{"", "relative/path", "first\nsecond"} {
		t.Setenv("ASD_TEST_PANE_DIRECTORY", bad)
		if _, err := b.CurrentDirectory(context.Background(), target); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	target.RunID = "changed"
	if _, err := b.CurrentDirectory(context.Background(), target); err == nil {
		t.Fatal("changed Run accepted")
	}
}

func TestMarkdownDirectoryUsesPowerShellLocationAfterCd(t *testing.T) {
	ctx := context.Background()
	b := newFake(t)
	target := startFake(t, b)
	r, err := b.readRecord(ctx, target.BackendID)
	if err != nil {
		t.Fatal(err)
	}
	target.Command = filepath.Join(t.TempDir(), "powershell.exe")
	r.Command = target.Command
	encoded, err := encodeRecord(r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.run(ctx, maxControlBytes, b.metadataArgs(target.BackendID, encoded)...); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(t.TempDir(), "launch")
	current := filepath.Join(t.TempDir(), "中文 new;directory")
	t.Setenv("ASD_TEST_PANE_DIRECTORY", old)
	t.Setenv("ASD_TEST_PANE_PROGRAM", "powershell.exe")
	t.Setenv("ASD_TEST_REPORTED_PANE_DIRECTORY", current)
	if got, err := b.CurrentDirectory(ctx, target); err != nil || got != current {
		t.Fatalf("PowerShell location %q instead of %q: %v", got, current, err)
	}
	t.Setenv("ASD_TEST_PANE_PROGRAM", "shell")
	if got, err := b.CurrentDirectory(ctx, target); err != nil || got != current {
		t.Fatalf("unknown foreground returned %q instead of the original PowerShell location %q: %v", got, current, err)
	}
	for _, bad := range []string{"", "ASD:NO-FILESYSTEM", "//server/share"} {
		t.Setenv("ASD_TEST_REPORTED_PANE_DIRECTORY", bad)
		if _, err := b.CurrentDirectory(ctx, target); err == nil {
			t.Fatalf("accepted %q or fell back to the stale process path", bad)
		}
	}
	t.Setenv("ASD_TEST_REPORTED_PANE_DIRECTORY", current)
	t.Setenv("ASD_TEST_PANE_PROGRAM", "codeagent.exe")
	if got, err := b.CurrentDirectory(ctx, target); err != nil || got != old {
		t.Fatalf("foreground program location %q instead of %q: %v", got, old, err)
	}
}
