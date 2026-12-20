package shellintegration

import (
	"encoding/base64"
	"fmt"
	"path"
	"strings"
	"unicode/utf16"
)

// PrepareArgs transforms only an ordinary interactive PowerShell launch. Script
// files, arbitrary CLI options and every other program retain native behavior.
func PrepareArgs(executable string, args []string, bootstrap string) ([]string, bool, error) {
	return prepareArgs(executable, args, bootstrap, "")
}

// PrepareDirectoryArgs installs a session-local directory report after the
// original startup body so the current prompt can be wrapped as configured.
func PrepareDirectoryArgs(executable string, args []string, bootstrap string) ([]string, bool, error) {
	return prepareArgs(executable, args, bootstrap, directoryPrompt)
}

func prepareArgs(executable string, args []string, bootstrap, after string) ([]string, bool, error) {
	flags, body, ok, err := interactiveArgs(executable, args)
	if err != nil || !ok {
		return append([]string(nil), args...), ok, err
	}
	if bootstrap == "" && after == "" {
		return nil, true, fmt.Errorf("shell integration bootstrap missing")
	}
	startup := bootstrap + "\n" + body
	if after != "" {
		startup += "\n" + after
	}
	encoded := encodeCommand(startup)
	if len(encoded) > 30000 {
		return nil, true, fmt.Errorf("shell startup command exceeds Windows command limit")
	}
	found := false
	for _, flag := range flags {
		found = found || strings.EqualFold(flag, "-NoExit")
	}
	if !found {
		flags = append(flags, "-NoExit")
	}
	return append(flags, "-EncodedCommand", encoded), true, nil
}

func interactiveArgs(executable string, args []string) ([]string, string, bool, error) {
	name := strings.ToLower(path.Base(strings.ReplaceAll(executable, "\\", "/")))
	switch name {
	case "powershell", "powershell.exe", "pwsh", "pwsh.exe":
	default:
		return nil, "", false, nil
	}
	var flags []string
	exit := false
	for i, arg := range args {
		switch strings.ToLower(arg) {
		case "-nologo", "-noprofile", "-noexit":
			exit = exit || strings.EqualFold(arg, "-NoExit")
			flags = append(flags, arg)
		case "-encodedcommand":
			if !exit || i != len(args)-2 {
				return nil, "", false, nil
			}
			body, err := decodeCommand(args[i+1])
			return flags, body, true, err
		default:
			return nil, "", false, nil
		}
	}
	return flags, "", true, nil
}

func decodeCommand(encoded string) (string, error) {
	bad := func() (string, error) { return "", fmt.Errorf("shell startup encoding invalid") }
	if len(encoded) > 30000 {
		return bad()
	}
	b, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(b)%2 != 0 {
		return bad()
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xd800 && u <= 0xdbff {
			if i+1 == len(units) || units[i+1] < 0xdc00 || units[i+1] > 0xdfff {
				return bad()
			}
			i++
		} else if u >= 0xdc00 && u <= 0xdfff {
			return bad()
		}
	}
	return string(utf16.Decode(units)), nil
}

func encodeCommand(body string) string {
	units := utf16.Encode([]rune(body))
	b := make([]byte, 2*len(units))
	for i, u := range units {
		b[2*i] = byte(u)
		b[2*i+1] = byte(u >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
