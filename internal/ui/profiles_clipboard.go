package ui

import (
	"context"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

type profileClipboardRequest struct {
	cancel context.CancelFunc
}

type profileClipboardResult struct {
	request *profileClipboardRequest
	text    string
	err     error
}

func (e *profileEditor) cancelClipboardPaste() {
	if e.paste != nil {
		e.paste.cancel()
		e.paste = nil
	}
}

func (m *Model) readProfileClipboard(key tea.KeyPressMsg) tea.Cmd {
	e := m.profiles.dialog.editor
	read := m.readClipboard
	if read == nil || key.IsRepeat || e.focus >= len(e.fields) || e.paste != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	request := &profileClipboardRequest{cancel: cancel}
	e.paste = request
	return func() tea.Msg {
		defer cancel()
		ctx, stop := context.WithTimeout(ctx, time.Second)
		defer stop()
		result := profileClipboardResult{request: request}
		if ctx.Err() != nil {
			return result
		}
		result.text, result.err = read(ctx)
		if result.err == nil {
			result.err = ctx.Err()
		}
		return result
	}
}

func (m *Model) finishProfileClipboardPaste(result profileClipboardResult) tea.Cmd {
	d := m.profiles.dialog
	// Key, focus, direct paste and hidden-form transitions invalidate the request.
	if d == nil || d.editor == nil || d.editor.paste != result.request {
		return nil
	}
	d.editor.cancelClipboardPaste()
	if result.err != nil || !utf8.ValidString(result.text) {
		d.notice, d.editor.validation = "Clipboard text unavailable", true
		return nil
	}
	return m.profileEditorPaste(tea.PasteMsg{Content: result.text})
}
