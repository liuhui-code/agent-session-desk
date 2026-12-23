package prediction

import (
	"reflect"
	"testing"
)

func TestManagedACPEnvironmentIsProviderScoped(t *testing.T) {
	in := []string{"PATH=/bin", "HOME=/sample", "OPENAI_API_KEY=codex", "ANTHROPIC_API_KEY=claude", "GITHUB_TOKEN=unrelated", "NODE_OPTIONS=untrusted"}
	for _, tt := range []struct {
		claude bool
		key    string
	}{{false, in[2]}, {true, in[3]}} {
		want := []string{in[0], in[1], tt.key}
		if got := managedACPEnvironment(in, tt.claude); !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected adapter environment: %q", got)
		}
	}
}
