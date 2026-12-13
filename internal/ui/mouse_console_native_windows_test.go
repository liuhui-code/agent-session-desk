//go:build windows

package ui

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	tea "charm.land/bubbletea/v2"
	xwindows "github.com/charmbracelet/x/windows"
	"golang.org/x/sys/windows"
)

type mouseConsoleRecorder struct {
	hostInputRecorder
	ready string
	input windows.Handle
}

func (m *mouseConsoleRecorder) Init() tea.Cmd {
	return func() tea.Msg {
		_ = os.WriteFile(m.ready, []byte("ready"), 0600)
		time.Sleep(100 * time.Millisecond)
		injectMouseConsole(m.input)
		return nil
	}
}

// Only the private child's Console buffer is written. In VT input mode the
// host's SGR reports arrive as Unicode KEY_EVENT records, just like other VT
// sequences. Tea 2.1.2 does not enable UV's optional raw MOUSE_EVENT adapter.
func injectMouseConsole(input windows.Handle) {
	write := windows.NewLazySystemDLL("kernel32.dll").NewProc("WriteConsoleInputW")
	send := func(text string) {
		keys := make([]xwindows.InputRecord, len(text))
		for i, ch := range text {
			keys[i].EventType = xwindows.KEY_EVENT
			binary.LittleEndian.PutUint32(keys[i].Event[0:4], 1)
			binary.LittleEndian.PutUint16(keys[i].Event[4:6], 1)
			binary.LittleEndian.PutUint16(keys[i].Event[10:12], uint16(ch))
		}
		var written uint32
		ok, _, e := write.Call(uintptr(input), uintptr(unsafe.Pointer(&keys[0])), uintptr(len(keys)), uintptr(unsafe.Pointer(&written)))
		if ok == 0 || int(written) != len(keys) {
			panic(fmt.Sprintf("private Console injection failed: %d/%d %v", written, len(keys), e))
		}
	}
	send("\x1b[<35;")
	time.Sleep(70 * time.Millisecond)
	send("7;10M" + strings.Repeat("\x1b[<35;20;9M", 2000))
	time.Sleep(70 * time.Millisecond)
	send("NORMAL 7;10M M[<35;20;9MZ")
}

type mouseConsoleResult struct {
	Text                            string
	Motions                         int
	InputModeBefore, InputModeAfter uint32
	Error                           string
}

func TestWindowsMouseConsoleChild(t *testing.T) {
	root := os.Getenv("ASD_MOUSE_CONSOLE_CHILD")
	if root == "" {
		t.Skip("private ConPTY child only")
	}
	// The scheduler redirects its own std handles. Open this child's attached
	// console explicitly instead of inheriting the parent's redirected handles.
	in, e := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer in.Close()
	out, e := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer out.Close()
	// UV deliberately chooses its native Console reader only for os.Stdin and
	// GetStdHandle(STD_INPUT_HANDLE). Both must name this attached console.
	os.Stdin, os.Stdout = in, out
	if e = windows.SetStdHandle(windows.STD_INPUT_HANDLE, windows.Handle(in.Fd())); e != nil {
		t.Fatal(e)
	}
	if e = windows.SetStdHandle(windows.STD_OUTPUT_HANDLE, windows.Handle(out.Fd())); e != nil {
		t.Fatal(e)
	}
	var before uint32
	if e := windows.GetConsoleMode(windows.Handle(in.Fd()), &before); e != nil {
		t.Fatal("real console input required", e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	m := &mouseConsoleRecorder{ready: filepath.Join(root, "ready"), input: windows.Handle(in.Fd())}
	p := tea.NewProgram(m, tea.WithInput(in), tea.WithOutput(out), tea.WithoutSignalHandler(), tea.WithWindowSize(120, 32), tea.WithEnvironment(append(os.Environ(), "TERM=xterm-256color")), tea.WithContext(ctx))
	_, e = p.Run()
	var after uint32
	_ = windows.GetConsoleMode(windows.Handle(in.Fd()), &after)
	result := mouseConsoleResult{Text: m.text, Motions: m.mouse, InputModeBefore: before, InputModeAfter: after}
	if e != nil {
		result.Error = e.Error()
	}
	data, _ := json.Marshal(result)
	if e := os.WriteFile(filepath.Join(root, "result.json"), data, 0600); e != nil {
		t.Fatal(e)
	}
	if result.Error != "" {
		t.Fatal(result.Error)
	}
}

// This exercises the real Windows Console input publisher, not WithInput(pipe).
// The pseudoconsole is windowless; no foreground, clipboard or user input APIs.
func TestWindowsNativeMouseConsoleDoesNotTypeReports(t *testing.T) {
	if os.Getenv("ASD_NATIVE_MOUSE_CONSOLE") != "1" {
		t.Skip("explicit isolated native console required")
	}
	root := t.TempDir()
	inR, inW, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	defer inR.Close()
	defer inW.Close()
	outR, outW, e := os.Pipe()
	if e != nil {
		t.Fatal(e)
	}
	defer outR.Close()
	defer outW.Close()
	var console windows.Handle
	if e = windows.CreatePseudoConsole(windows.Coord{X: 120, Y: 32}, windows.Handle(inR.Fd()), windows.Handle(outW.Fd()), 0, &console); e != nil {
		t.Fatal(e)
	}
	defer windows.ClosePseudoConsole(console)
	drained := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, outR); close(drained) }()
	attrs, e := windows.NewProcThreadAttributeList(1)
	if e != nil {
		t.Fatal(e)
	}
	defer attrs.Delete()
	// HPCON is the attribute value itself. Avoid retaining an opaque handle as a
	// fake Go pointer in ProcThreadAttributeListContainer's pointer keepalive list.
	update := windows.NewLazySystemDLL("kernel32.dll").NewProc("UpdateProcThreadAttribute")
	ok, _, callErr := update.Call(uintptr(unsafe.Pointer(attrs.List())), 0, windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, uintptr(console), unsafe.Sizeof(console), 0, 0)
	if ok == 0 {
		t.Fatal(callErr)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd, e := windows.UTF16PtrFromString(syscall.EscapeArg(exe) + " -test.run=^TestWindowsMouseConsoleChild$ -test.timeout=30s")
	if e != nil {
		t.Fatal(e)
	}
	env := append(os.Environ(), "ASD_MOUSE_CONSOLE_CHILD="+root)
	sort.SliceStable(env, func(i, j int) bool { return strings.ToUpper(env[i]) < strings.ToUpper(env[j]) })
	block := utf16.Encode([]rune(strings.Join(env, "\x00") + "\x00\x00"))
	si := windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	if e = windows.CreateProcess(nil, cmd, nil, nil, false, windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_UNICODE_ENVIRONMENT, &block[0], nil, &si.StartupInfo, &pi); e != nil {
		t.Fatal(e)
	}
	windows.CloseHandle(pi.Thread)
	defer windows.CloseHandle(pi.Process)
	normal := false
	defer func() {
		if !normal {
			status, _ := windows.WaitForSingleObject(pi.Process, 0)
			if status == uint32(windows.WAIT_TIMEOUT) {
				_ = windows.TerminateProcess(pi.Process, 91)
				t.Error("owned test child required forced cleanup")
			}
		}
	}()
	_ = inR.Close()
	_ = outW.Close()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, e := os.Stat(filepath.Join(root, "ready")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("private console child not ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	literal := "NORMAL 7;10M M[<35;20;9M"
	status, e := windows.WaitForSingleObject(pi.Process, 20000)
	if e != nil || status != uint32(windows.WAIT_OBJECT_0) {
		t.Fatal("private console child did not exit normally", status, e)
	}
	normal = true
	var exit uint32
	if e = windows.GetExitCodeProcess(pi.Process, &exit); e != nil || exit != 0 {
		t.Fatal("native console child exit", exit, e)
	}
	body, e := os.ReadFile(filepath.Join(root, "result.json"))
	if e != nil {
		t.Fatal(e)
	}
	var result mouseConsoleResult
	if e = json.Unmarshal(body, &result); e != nil {
		t.Fatal(e)
	}
	if result.Text != literal+"Z" || result.Motions < 1 || result.Error != "" || result.InputModeBefore != result.InputModeAfter {
		t.Fatalf("native console corrupted input or restoration: %+v", result)
	}
	t.Log(fmt.Sprintf("real private Console INPUT_RECORD -> Console API reader -> Tea: %d motions; delayed SGR + 2000 report burst; ordinary lookalike text exact; child exit0, console mode restored", result.Motions))
}
