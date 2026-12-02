package session

import (
	"os"
	"runtime"
)

// Windows Terminal is the outer host. An empty optional command still needs
// an inner shell owned by the multiplexer; it is never a program-selection UI.
func DefaultTerminalLaunch() (Launch, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Launch{}, err
	}
	l := Launch{Executable: "sh", Dir: home}
	if runtime.GOOS == "windows" {
		l.Executable = "powershell.exe"
		l.Args = []string{"-NoLogo", "-NoProfile", "-NoExit"}
	}
	return l, nil
}
