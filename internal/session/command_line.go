package session

import (
	"os"
	"path/filepath"
	"strings"
)

// ParseLaunchCommand is a direct argv editor, not a shell. Double quotes and
// backslashes before quotes follow the Windows CRT convention; no expansion,
// pipes, redirection or command-list interpretation is performed. Preserve an
// existing whole executable path (including spaces) from the former UI first.
func ParseLaunchCommand(command, dir string) (string, []string, error) {
	if len(command) > 64*1024 || strings.ContainsAny(command, "\x00\r\n") {
		return "", nil, &CommandInputError{"Command must be one line within the byte limit"}
	}
	command = strings.TrimSpace(command)
	if command != "" && command[0] != '"' {
		if dir == "" {
			dir, _ = os.Getwd()
		}
		if absolute, err := filepath.Abs(dir); err == nil {
			if _, err = resolveExecutable(command, absolute, effectiveEnvironment(os.Environ(), nil)); err == nil {
				return command, nil, nil
			}
		}
	}
	var argv []string
	for i := 0; i < len(command); {
		for i < len(command) && (command[i] == ' ' || command[i] == '\t') {
			i++
		}
		if i == len(command) {
			break
		}
		var word strings.Builder
		quoted := false
		for i < len(command) {
			if !quoted && (command[i] == ' ' || command[i] == '\t') {
				break
			}
			if command[i] == '\\' {
				start := i
				for i < len(command) && command[i] == '\\' {
					i++
				}
				n := i - start
				if i < len(command) && command[i] == '"' {
					word.WriteString(strings.Repeat("\\", n/2))
					if n%2 == 1 {
						word.WriteByte('"')
						i++
						continue
					}
				} else {
					word.WriteString(strings.Repeat("\\", n))
					continue
				}
			}
			if command[i] == '"' {
				if quoted && i+1 < len(command) && command[i+1] == '"' {
					word.WriteByte('"')
					i += 2
					continue
				}
				quoted = !quoted
				i++
				continue
			}
			word.WriteByte(command[i])
			i++
		}
		if quoted {
			return "", nil, &CommandInputError{"Command has an unterminated double quote"}
		}
		argv = append(argv, word.String())
	}
	if len(argv) == 0 || argv[0] == "" {
		return "", nil, &CommandInputError{"Command must contain a program name"}
	}
	return argv[0], argv[1:], nil
}

// Text is authored by the parser; never echo a command or an argument value.
type CommandInputError struct{ Text string }

func (e *CommandInputError) Error() string { return e.Text }
