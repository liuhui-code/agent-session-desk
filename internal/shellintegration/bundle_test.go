package shellintegration

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestEnsurePublishesAndVerifiesOriginalModule(t *testing.T) {
	root := t.TempDir()
	path, err := Ensure(root)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "PSReadLine.psd1" {
		t.Fatal(path)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	same, err := Ensure(root)
	if err != nil || same != path {
		t.Fatal(same, err)
	}
	if err = os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Ensure(root); err == nil {
		t.Fatal("modified module accepted")
	}
	after, _ := os.ReadFile(path)
	if string(after) != "changed" {
		t.Fatal("existing module overwritten")
	}
	if len(before) == 0 {
		t.Fatal("empty module")
	}
}
func TestEnsureConcurrentPublication(t *testing.T) {
	root := t.TempDir()
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if _, err := Ensure(root); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}
func TestEnsureRejectsSymlinkCache(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	if err := os.Symlink(other, filepath.Join(root, "AgentSessionDesk")); err != nil {
		t.Skip(err)
	}
	if _, err := Ensure(root); err == nil {
		t.Fatal("symlink cache accepted")
	}
	entries, err := os.ReadDir(other)
	if err != nil || len(entries) != 0 {
		t.Fatal("linked directory modified", err)
	}
}
