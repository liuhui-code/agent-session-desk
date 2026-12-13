//go:build windows

// Bounded synthetic Ctrl+C observer. Never sends a console control event.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"time"

	"golang.org/x/sys/windows"
)

func main() {
	if len(os.Args) != 3 {
		os.Exit(2)
	}
	path, mode := os.Args[1], os.Args[2]
	if mode != "notify" && mode != "exit-two" && mode != "raw" && mode != "default" {
		os.Exit(2)
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	encoder := json.NewEncoder(f)
	var consoleMode uint32
	e = windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &consoleMode)
	if e != nil {
		panic(e)
	}
	signals := make(chan os.Signal, 64)
	if mode == "raw" {
		if e = windows.SetConsoleMode(windows.Handle(os.Stdin.Fd()), consoleMode & ^uint32(7)); e != nil {
			panic(e)
		}
		defer windows.SetConsoleMode(windows.Handle(os.Stdin.Fd()), consoleMode)
	}
	if mode != "default" {
		signal.Notify(signals, os.Interrupt)
		defer signal.Stop(signals)
	}
	ok, _, last := windows.NewLazySystemDLL("kernel32.dll").NewProc("SetConsoleCtrlHandler").Call(0, 0)
	if ok == 0 {
		panic(last)
	}
	encoder.Encode(map[string]any{"event": "started", "pid": os.Getpid(), "mode": consoleMode, "kind": mode})
	fmt.Println("INTERRUPT_PROBE_READY")
	inputs := make(chan byte, 64)
	go func() {
		r := bufio.NewReader(os.Stdin)
		for {
			b, e := r.ReadByte()
			if e != nil {
				return
			}
			inputs <- b
		}
	}()
	count := 0
	end := time.NewTimer(90 * time.Second)
	defer end.Stop()
	for n := 0; n < 100; n++ {
		select {
		case <-signals:
			count++
			encoder.Encode(map[string]any{"event": "interrupt", "count": count, "utc": time.Now().UTC().Format(time.RFC3339Nano)})
			fmt.Printf("INTERRUPT_COUNT_%d\n", count)
			if mode == "exit-two" && count == 2 {
				encoder.Encode(map[string]any{"event": "exit-after-two"})
				return
			}
		case b := <-inputs:
			encoder.Encode(map[string]any{"event": "byte", "value": b})
		case <-end.C:
			return
		}
	}
}
