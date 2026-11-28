package backend

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// CaptureRange reads one screen-relative inclusive range. Backends clamp to
// retained rows; coordinates are a request, not a durable output cursor.
func (b *Backend) CaptureRange(ctx context.Context, s session.Session, start, end int) (session.Preview, error) {
	if err := session.ValidateScreenRange(start, end); err != nil {
		return session.Preview{}, err
	}
	original, err := b.validateTarget(ctx, s)
	if err != nil {
		return session.Preview{}, err
	}
	if original.Command != s.Command || b.paneState(ctx, s.BackendID, original.PaneID) == session.TerminalUnknown {
		return session.Preview{}, fmt.Errorf("original pane identity unavailable before range capture")
	}
	out, err := b.run(ctx, MaxPreviewBytes, b.paneArgs(s.BackendID, original.PaneID, "capture-pane", "-p", "-S", strconv.Itoa(start), "-E", strconv.Itoa(end))...)
	if err != nil {
		return session.Preview{}, err
	}
	after, err := b.validateTarget(ctx, s)
	if err != nil {
		return session.Preview{}, err
	}
	if after != original || b.paneState(ctx, s.BackendID, original.PaneID) == session.TerminalUnknown {
		return session.Preview{}, fmt.Errorf("original pane changed during range capture; snapshot discarded")
	}
	text := out.text
	for len(text) > 0 && !utf8.RuneStart(text[0]) {
		text = text[1:]
	}
	text = strings.ToValidUTF8(text, "�")
	truncated := out.truncated || text != out.text
	if len(text) > MaxPreviewBytes {
		text = text[len(text)-MaxPreviewBytes:]
		for len(text) > 0 && !utf8.RuneStart(text[0]) {
			text = text[1:]
		}
		truncated = true
	}
	if text != "" && strings.Count(strings.TrimSuffix(text, "\n"), "\n")+1 > end-start+1 {
		return session.Preview{}, fmt.Errorf("backend returned more rows than the requested range; snapshot discarded")
	}
	return session.Preview{Text: text, Truncated: truncated}, nil
}
