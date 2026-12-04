package terminal

import (
	"encoding/binary"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

// One reader survives every returned control and partial view. Ordinary idle
// has no deadline; interleaved pongs cannot renew a view's absolute deadline.
type v2StreamReader struct {
	client                         *PSMuxV2View
	recordStart, viewEnd, eventEnd time.Time
	header                         [wirev2.HeaderBytes]byte
	read, declared                 int
}

func earlier(a, b time.Time) time.Time {
	if a.IsZero() || !b.IsZero() && b.Before(a) {
		return b
	}
	return a
}
func (r *v2StreamReader) Read(p []byte) (int, error) {
	now := time.Now()
	end := earlier(r.viewEnd, r.eventEnd)
	if !r.recordStart.IsZero() {
		end = earlier(end, r.recordStart.Add(10*time.Second))
		end = earlier(end, now.Add(5*time.Second))
	}
	if e := r.client.conn.SetReadDeadline(end); e != nil {
		return 0, e
	}
	n, e := r.client.reader.Read(p)
	if n > 0 {
		if r.recordStart.IsZero() {
			r.recordStart = time.Now()
		}
		if r.read < len(r.header) {
			copy(r.header[r.read:], p[:n])
		}
		r.read += n
		if r.read >= 4 && r.declared == 0 {
			r.declared = int(binary.BigEndian.Uint32(r.header[:4]))
		}
		if r.read == len(r.header) && r.header[5] == byte(wirev2.View) && binary.BigEndian.Uint16(r.header[6:8])&wirev2.First != 0 {
			if r.viewEnd.IsZero() {
				r.viewEnd = r.recordStart.Add(30 * time.Second)
				r.client.viewStarted()
			}
		}
		if r.read == len(r.header) && r.header[5] == byte(wirev2.Event) && binary.BigEndian.Uint16(r.header[6:8])&wirev2.First != 0 && r.eventEnd.IsZero() {
			r.eventEnd = r.recordStart.Add(30 * time.Second)
		}
		if r.read == r.declared {
			if r.header[5] == byte(wirev2.View) && binary.BigEndian.Uint16(r.header[6:8])&wirev2.Last != 0 {
				r.viewEnd = time.Time{}
			}
			if r.header[5] == byte(wirev2.Event) && binary.BigEndian.Uint16(r.header[6:8])&wirev2.Last != 0 {
				r.eventEnd = time.Time{}
			}
			r.recordStart = time.Time{}
			r.read = 0
			r.declared = 0
		}
	}
	return n, e
}
