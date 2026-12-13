package session

import (
	"encoding/base64"
	"runtime"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// InitialCommandLaunch starts the ordinary shell and evaluates one startup
// command. It never resolves the command as an executable or retries it.
// Keeping this in the shell's argv also keeps quick-new/recovery snapshots
// self-contained, without an input queue or a new persistence format.
func InitialCommandLaunch(command string) (Launch, error) {
	if len(command) > 64*1024 || !utf8.ValidString(command) || strings.ContainsAny(command, "\x00\r\n") {
		return Launch{}, &CommandInputError{"First command must be one line within the byte limit"}
	}
	l, err := DefaultTerminalLaunch()
	if err != nil || strings.TrimSpace(command) == "" {
		return l, err
	}
	if runtime.GOOS == "windows" {
		units := utf16.Encode([]rune(command))
		body := make([]byte, 0, len(units)*2)
		for _, u := range units {
			body = append(body, byte(u), byte(u>>8))
		}
		encoded := base64.StdEncoding.EncodeToString(body)
		// Leave headroom below CreateProcess's UTF-16 command-line limit for
		// the resolved shell path, fixed switches and quoting.
		if len(encoded) > 30000 {
			return Launch{}, &CommandInputError{"First command exceeds the Windows startup command limit"}
		}
		l.Args = append(l.Args, "-EncodedCommand", encoded)
	} else {
		// Evaluate only the positional parameter, never splice user syntax
		// into the fixed wrapper. Interactive eval errors must not skip the
		// following ordinary shell. cwd and exported environment survive exec.
		l.Args = []string{"-i", "-c", "eval \"$1\"\nexec sh -i", "sh", command}
	}
	return l, l.Validate()
}
