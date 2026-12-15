package attentionhttp

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
)

type streamEvent struct {
	name string
	data []byte
	err  error
}

func readSSE(ctx context.Context, r io.Reader, out chan<- streamEvent) {
	defer close(out)
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 32768)
	name := ""
	var data []byte
	emit := func(e streamEvent) bool {
		// A slow consumer must reconnect and calibrate, never silently drop events.
		select {
		case out <- e:
			return true
		case <-ctx.Done():
			return false
		default:
			return false
		}
	}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if len(data) > 0 && !emit(streamEvent{name: name, data: append([]byte(nil), data[:len(data)-1]...)}) {
				return
			}
			name = ""
			data = nil
			continue
		}
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch key {
		case "event":
			name = value
		case "data":
			data = append(data, []byte(value)...)
			data = append(data, '\n')
		}
		if len(data) > 32768 {
			emit(streamEvent{err: fmt.Errorf("HTTP question SSE event exceeds 32 KiB")})
			return
		}
	}
	if err := scanner.Err(); err != nil {
		emit(streamEvent{err: fmt.Errorf("HTTP question SSE read failed")})
	}
}
