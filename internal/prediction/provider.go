// Package prediction generates optional, text-only next-prompt suggestions.
package prediction

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Conversation struct {
	TurnID, Version uint64
	Transcript      string
}

type Provider interface {
	Predict(context.Context, Conversation) (string, error)
}

const sampleTranscript = "用户：给本地搜索增加取消功能。\n助手：已接入取消信号，正常查询通过，取消与空结果尚未覆盖。"

func FixedSample() Conversation {
	return Conversation{TurnID: 1, Version: 1, Transcript: sampleTranscript}
}

type Mock struct{}

func (Mock) Predict(ctx context.Context, _ Conversation) (string, error) {
	return "请补充空结果与取消场景的测试，并运行相关测试。", ctx.Err()
}

const MaxTextBytes = 1024

func ValidateText(text string) error {
	if len(text) > MaxTextBytes || !utf8.ValidString(text) || strings.TrimSpace(text) == "" ||
		strings.ContainsFunc(text, func(r rune) bool {
			return unicode.IsControl(r) || r == '\u2028' || r == '\u2029'
		}) {
		return errors.New("invalid prediction text")
	}
	return nil
}

// Target identifies the original editable turn. An adapter must independently
// prove authority for this identity at the instant of inserting the draft.
type Target struct {
	SessionID, RunID                     string
	View, Generation                     uint64
	TurnID, ContextVersion, InputVersion uint64
	Expires                              time.Time
}
