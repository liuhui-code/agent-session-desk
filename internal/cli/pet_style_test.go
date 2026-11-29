package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPetDemoStyleIsValidatedBeforeNativeWindowOrBackend(t *testing.T) {
	for _, tc := range []struct{ style, want string }{
		{"cat", "demo state must be"},
		{"anya", "demo state must be"},
		{"../anya.png", "unknown pet style"},
	} {
		t.Run(tc.style, func(t *testing.T) {
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"pet-demo", "--style", tc.style, "--state", "invalid"}, nil, &out, &stderr)
			if code == 0 || !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("style rejected at the wrong boundary: code=%d stderr=%s", code, stderr.String())
			}
		})
	}
	state := filepath.Join(t.TempDir(), "untouched")
	var out, stderr bytes.Buffer
	if Run(context.Background(), []string{"--state-dir", state, "--pet-style", "anya", "list"}, nil, &out, &stderr) == 0 || !strings.Contains(stderr.String(), "--pet-style requires --pet") {
		t.Fatalf("unused style did not reject before state: %s", stderr.String())
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("style option initialized unrelated state")
	}
}
