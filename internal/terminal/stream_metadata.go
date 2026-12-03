package terminal

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

type RecordMetadata struct {
	Sequence, Bytes uint64
	Kind            string
}
type StreamDiagnostics struct {
	Connection                                           uint64
	SessionID, RunID                                     string
	Pane                                                 int
	Mode                                                 string
	Limit                                                int
	ReadBytes, Sequence, IncompleteBytes, MaxRecordBytes uint64
	AgeMillis, SinceReadMillis                           int64
	Recent                                               []RecordMetadata
}

// StreamFailure preserves the existing safe classification. The optional
// diagnostic is structural only; it does not establish process exit/liveness.
type StreamFailure struct {
	Cause       error
	Diagnostics StreamDiagnostics
}

func (e *StreamFailure) Error() string { return e.Cause.Error() }
func (e *StreamFailure) Unwrap() error { return e.Cause }

// FailureSummary exposes a bounded numeric receipt, never a raw transport error,
// endpoint, secret, terminal text, path, link, or frame digest.
func FailureSummary(err error) string {
	var failure *StreamFailure
	if !errors.As(err, &failure) {
		return err.Error()
	}
	d := failure.Diagnostics
	return fmt.Sprintf("%s [view=%d %s seq=%d max=%d partial=%d read=%d limit=%d]", err.Error(), d.Connection, d.Mode, d.Sequence, d.MaxRecordBytes, d.IncompleteBytes, d.ReadBytes, d.Limit)
}

var streamGeneration atomic.Uint64

type streamMeter struct {
	net.Conn
	mu                        sync.Mutex
	started, lastRead         time.Time
	id                        uint64
	total, seq, line, maxLine uint64
	first                     byte
	recent                    [8]RecordMetadata
}

func newStreamMeter(conn net.Conn) *streamMeter {
	now := time.Now()
	return &streamMeter{Conn: conn, started: now, lastRead: now, id: streamGeneration.Add(1)}
}
func (m *streamMeter) Read(p []byte) (int, error) {
	n, err := m.Conn.Read(p)
	if n == 0 {
		return n, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.total += uint64(n)
	m.lastRead = time.Now()
	rest := p[:n]
	for len(rest) > 0 {
		if m.line == 0 {
			m.first = rest[0]
		}
		at := bytes.IndexByte(rest, '\n')
		if at < 0 {
			m.line += uint64(len(rest))
			break
		}
		m.line += uint64(at + 1)
		m.seq++
		kind := "other"
		switch m.first {
		case '{':
			kind = "json"
		case 'N':
			kind = "no-change"
		case 'A':
			kind = "view-control"
		case 'O':
			kind = "auth"
		case '\n', '\r':
			kind = "blank"
		}
		m.recent[(m.seq-1)%8] = RecordMetadata{m.seq, m.line, kind}
		m.maxLine = max(m.maxLine, m.line)
		m.line = 0
		rest = rest[at+1:]
	}
	return n, err
}
func (m *streamMeter) snapshot(opts PSMuxOptions) StreamDiagnostics {
	m.mu.Lock()
	defer m.mu.Unlock()
	mode := "legacy"
	if opts.compact {
		mode = "compact-v1"
	}
	d := StreamDiagnostics{Connection: m.id, SessionID: safeIdentity(opts.SessionID), RunID: safeIdentity(opts.RunID), Pane: opts.Pane, Mode: mode, Limit: MaxFrameBytes, ReadBytes: m.total, Sequence: m.seq, IncompleteBytes: m.line, MaxRecordBytes: m.maxLine, AgeMillis: time.Since(m.started).Milliseconds(), SinceReadMillis: time.Since(m.lastRead).Milliseconds()}
	for seq := m.seq - min(m.seq, 8) + 1; seq <= m.seq; seq++ {
		d.Recent = append(d.Recent, m.recent[(seq-1)%8])
	}
	return d
}
func safeIdentity(s string) string {
	if len(s) > 64 {
		return ""
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
			return ""
		}
	}
	return s
}
func (c *PSMux) annotate(err error) error {
	if c.meter == nil {
		return err
	}
	var failure *StreamFailure
	if errors.As(err, &failure) {
		return err
	}
	return &StreamFailure{Cause: err, Diagnostics: c.meter.snapshot(c.options)}
}

// Diagnostics returns a bounded, content-free receipt for this connection.
// It is on demand, with no recorder, polling or persistent output of its own.
func (c *PSMux) Diagnostics() StreamDiagnostics { return c.meter.snapshot(c.options) }
