package session

import (
	"reflect"
	"strings"
	"syscall"
	"testing"
)

func TestWindowsCommandArgvRoundTripWithStandardEncoder(t *testing.T) {
	// Exercise the Command field parser with actual stdlib Windows escaping;
	// this is argv grammar, not cmd's separately tested batch interpretation.
	words := []string{"", "plain", "中文", "with space", "\t", `"`, `\`, `tail\`, `a\"b`, `a""b`, `\"`, `\\"`, "%PATH%", "&|<>()^!"}
	for _, a := range words {
		for _, b := range words {
			want := []string{`C:\Program Files\agent.exe`, a, b}
			encoded := make([]string, len(want))
			for i := range want {
				encoded[i] = syscall.EscapeArg(want[i])
			}
			exe, args, err := ParseLaunchCommand(strings.Join(encoded, " "), t.TempDir())
			if err != nil || !reflect.DeepEqual(append([]string{exe}, args...), want) {
				t.Fatalf("roundtrip %q: %q %q %v", want, exe, args, err)
			}
		}
	}
}
