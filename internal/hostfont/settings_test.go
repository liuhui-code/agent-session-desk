package hostfont

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAdjustChangesOnlyManagedProfileAndPreservesOtherSettings(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "settings"), 0700)
	os.WriteFile(filepath.Join(root, ".portable"), nil, 0600)
	path := filepath.Join(root, "settings", "settings.json")
	before := []byte(`{"custom":{"keep":true},"profiles":{"defaults":{"font":{"face":"Consolas","size":10}},"list":[{"guid":"plain","name":"Terminal"},{"guid":"managed","font":{"weight":"normal"}}]}}`)
	os.WriteFile(path, before, 0600)
	if err := Adjust(context.Background(), root, "managed", 2); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	profiles := doc["profiles"].(map[string]any)
	rows := profiles["list"].([]any)
	font := rows[1].(map[string]any)["font"].(map[string]any)
	if font["size"] != float64(12) || font["weight"] != "normal" {
		t.Fatal("managed font fields changed", font)
	}
	if profiles["defaults"].(map[string]any)["font"].(map[string]any)["size"] != float64(10) || rows[0].(map[string]any)["name"] != "Terminal" || doc["custom"].(map[string]any)["keep"] != true {
		t.Fatal("unrelated settings changed")
	}
	if err := Adjust(context.Background(), root, "managed", -2); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidCanceledOrUnmanagedSettingsRemainByteIdentical(t *testing.T) {
	for _, kind := range []string{"canceled", "invalid-json", "wrong-profile", "no-portable", "linked-settings"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			os.Mkdir(filepath.Join(root, "settings"), 0700)
			os.WriteFile(filepath.Join(root, ".portable"), nil, 0600)
			path := filepath.Join(root, "settings", "settings.json")
			before := []byte(`{"profiles":{"defaults":{"font":{"size":10}},"list":[{"guid":"managed"}]}}`)
			if kind == "invalid-json" {
				before = []byte(`{"profiles":`)
			}
			os.WriteFile(path, before, 0600)
			ctx := context.Background()
			if kind == "canceled" {
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			profile := "managed"
			if kind == "wrong-profile" {
				profile = "another"
			}
			if kind == "no-portable" {
				os.Remove(filepath.Join(root, ".portable"))
			}
			if kind == "linked-settings" {
				target := filepath.Join(t.TempDir(), "outside.json")
				os.WriteFile(target, before, 0600)
				os.Remove(path)
				if err := os.Symlink(target, path); err != nil {
					t.Skip("symlink creation unavailable")
				}
			}
			if err := Adjust(ctx, root, profile, 1); err == nil {
				t.Fatal("unsafe request accepted")
			}
			after, _ := os.ReadFile(path)
			if string(after) != string(before) {
				t.Fatal("rejected request changed settings")
			}
			files, _ := filepath.Glob(filepath.Join(root, "settings", ".font-zoom-*"))
			if len(files) != 0 {
				t.Fatal("temporary file retained")
			}
		})
	}
}
