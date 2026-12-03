package session

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestParseLaunchCommand(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{`codex`, []string{"codex"}},
		{` codex --model "with spaces" "" 中文 `, []string{"codex", "--model", "with spaces", "", "中文"}},
		{`"C:\Program Files\agent.exe" --label "quote\"inside" "tail\\"`, []string{`C:\Program Files\agent.exe`, "--label", `quote"inside`, `tail\`}},
		{`agent "a""b"`, []string{"agent", `a"b`}},
		{`agent 'literal' $HOME %PATH% & | > ;`, []string{"agent", "'literal'", "$HOME", "%PATH%", "&", "|", ">", ";"}},
		{"agent\targ", []string{"agent", "arg"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			exe, args, err := ParseLaunchCommand(tc.input, t.TempDir())
			if err != nil || !reflect.DeepEqual(append([]string{exe}, args...), tc.want) {
				t.Fatalf("got %q %q %v; want %q", exe, args, err, tc.want)
			}
		})
	}
	for _, input := range []string{"", `"" arg`, `agent "private`, "agent\x00private", "agent\nprivate", strings.Repeat("x", 64*1024+1)} {
		_, _, err := ParseLaunchCommand(input, t.TempDir())
		var invalid *CommandInputError
		if !errors.As(err, &invalid) || strings.Contains(err.Error(), "private") {
			t.Fatalf("bad input accepted or echoed: %v", err)
		}
	}
}

func TestParseLaunchCommandPreservesExistingWholePathWithSpaces(t *testing.T) {
	dir := t.TempDir()
	name := "agent with spaces"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, nil, 0700); err != nil {
		t.Fatal(err)
	}
	exe, args, err := ParseLaunchCommand(path, dir)
	if err != nil || exe != path || len(args) != 0 {
		t.Fatalf("legacy full path split: %q %q %v", exe, args, err)
	}
}
