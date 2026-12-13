package session

import (
	"strings"
	"testing"
)

func TestInitialCommandRejectsUntransportableInputWithoutEcho(t *testing.T) {
	for _, command := range []string{"private\x00value", "private\nvalue", "private\rvalue", string([]byte{0xff}), strings.Repeat("x", 64*1024+1)} {
		if _, err := InitialCommandLaunch(command); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("untransportable command accepted or echoed: %v", err)
		}
	}
}
