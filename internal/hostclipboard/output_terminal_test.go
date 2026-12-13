package hostclipboard

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/x/term"
)

// Bubble Tea's Windows console setup, dimensions and restoration all require
// term.File, not only Fd. Use a real file to exercise the complete adapter.
func TestOutputPreservesOriginalTerminalFileContract(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "owned-output"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := NewOutput(file)
	defer out.Close()
	writer := out.Writer()
	terminal, ok := writer.(term.File)
	if !ok {
		t.Fatal("observed output hides term.File: Windows terminal initialization will be skipped")
	}
	if terminal.Fd() != file.Fd() {
		t.Fatal("observer changed original descriptor")
	}
	ticket, err := out.Prepare("synthetic copy")
	if err != nil {
		t.Fatal(err)
	}
	sequence := ticket.Sequence()
	if _, err = terminal.Write([]byte(sequence)); err != nil {
		t.Fatal(err)
	}
	if err = ticket.Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err = file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len(sequence))
	if n, err := terminal.Read(buf); err != nil || n != len(buf) || string(buf) != sequence {
		t.Fatal("terminal adapter did not preserve original read/write", n, err)
	}
	if err = terminal.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = file.Write([]byte("closed")); err == nil {
		t.Fatal("adapter did not close the original file")
	}
}
