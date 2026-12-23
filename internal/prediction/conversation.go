package prediction

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	conversationStartTimeout = 30 * time.Second
	conversationTurnTimeout  = 2 * time.Minute
	MaxConversationDraft     = 8 << 10
)

// ACPConversation is one live interactive ACP Session. Its adapter is never
// reused by the prediction provider. Only Prompt can send session/prompt.
type ACPConversation struct {
	id       string
	cancel   context.CancelFunc
	done     chan struct{}
	reaped   chan struct{}
	requests chan conversationRequest
}

type conversationRequest struct {
	ctx    context.Context
	text   string
	result chan conversationReply
}

type conversationReply struct {
	text string
	err  error
}

var errConversationClosed = errors.New("ACP 会话已关闭")

func (p ACP) OpenConversation(parent context.Context, cwd string) (*ACPConversation, error) {
	ctx, cancel := context.WithCancel(parent)
	cmd, err := p.command(ctx, cwd)
	if err != nil {
		cancel()
		return nil, err
	}
	return openConversation(ctx, cmd, cwd, p.ClaudeHome != "", cancel)
}

func openConversation(ctx context.Context, cmd *exec.Cmd, cwd string, claude bool, cancel context.CancelFunc) (*ACPConversation, error) {
	c := &ACPConversation{cancel: cancel, done: make(chan struct{}), reaped: make(chan struct{}), requests: make(chan conversationRequest)}
	opened := make(chan error, 1)
	timer := time.AfterFunc(conversationStartTimeout, cancel)
	go func() {
		defer close(c.reaped)
		defer cancel()
		err := runJSONChild(ctx, cmd, 256<<10, func(s *acpStream) error {
			nextID, err := s.openInteractive(cwd, claude)
			if err != nil {
				return err
			}
			timer.Stop()
			c.id = s.sessionID
			opened <- nil
			return c.serve(ctx, s, nextID)
		})
		timer.Stop()
		if err != nil {
			// After the handshake, only Done communicates transport failure.
			select {
			case opened <- err:
			default:
			}
		}
	}()
	if err := <-opened; err != nil {
		<-c.reaped
		return nil, err
	}
	return c, nil
}

func (c *ACPConversation) ID() string            { return c.id }
func (c *ACPConversation) Done() <-chan struct{} { return c.done }

func (c *ACPConversation) Close() error {
	c.cancel()
	<-c.reaped
	return nil
}

func (c *ACPConversation) Prompt(ctx context.Context, text string) (string, error) {
	if len(text) > MaxConversationDraft || strings.TrimSpace(text) == "" || strings.ContainsFunc(text, unicode.IsControl) {
		return "", errors.New("ACP 草稿不符合文本限制")
	}
	ctx, cancel := context.WithTimeout(ctx, conversationTurnTimeout)
	defer cancel()
	request := conversationRequest{ctx: ctx, text: text, result: make(chan conversationReply, 1)}
	select {
	case <-c.done:
		return "", errConversationClosed
	case <-ctx.Done():
		return "", ctx.Err()
	case c.requests <- request:
	}
	select {
	case result := <-request.result:
		return result.text, result.err
	case <-c.done:
		// The last matching reply can race with an immediately following EOF.
		select {
		case result := <-request.result:
			return result.text, result.err
		default:
			return "", errConversationClosed
		}
	case <-ctx.Done():
		c.cancel()
		return "", ctx.Err()
	}
}

func (s *acpStream) openInteractive(cwd string, claude bool) (int, error) {
	var hello acpHello
	if err := s.call(1, "initialize", map[string]any{"protocolVersion": 1, "clientCapabilities": map[string]any{}}, &hello); err != nil {
		return 0, err
	}
	if hello.ProtocolVersion != 1 {
		return 0, errors.New("交互适配器未确认 ACP v1")
	}
	params, mode, err := predictionSessionConfig(cwd, claude, hello)
	if err != nil {
		return 0, err
	}
	var opened acpOpenedSession
	if err := s.call(2, "session/new", params, &opened); err != nil {
		return 0, errors.New("无法打开 ACP 会话，请核对适配器版本、登录和目录配置")
	}
	if !predictionModeConfirmed(opened, mode, claude) {
		return 0, errors.New("交互适配器未确认受限模式")
	}
	s.sessionID, s.requiredMode, s.strictMode = opened.SessionID, mode, claude
	s.answerLimit = 128 << 10
	if hello.AgentCapabilities.SessionCapabilities.Title == nil {
		return 3, nil
	}
	if err := s.call(3, "session/set_title", map[string]any{"sessionId": s.sessionID, "title": "ASD ACP"}, &struct{}{}); err != nil {
		return 0, err
	}
	return 4, nil
}

func (c *ACPConversation) serve(ctx context.Context, s *acpStream, id int) error {
	// Read notifications even while there is no prompt in flight. A mode change
	// or unsupported client request must revoke readiness before another turn.
	readCtx, cancel := context.WithCancel(ctx)
	frames := make(chan acpMessage, 8)
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		defer close(frames)
		for {
			m, err := s.readMessage()
			if err != nil {
				return
			}
			select {
			case <-readCtx.Done():
				return
			case frames <- m:
			}
		}
	}()
	defer func() {
		cancel()
		_ = s.closeRead()
		<-readerDone
	}()
	defer close(c.done)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m, ok := <-frames:
			if err := s.idleMessage(m, ok); err != nil {
				return err
			}
		case request := <-c.requests:
			if err := s.drainIdle(frames); err != nil {
				return err
			}
			if request.ctx.Err() != nil {
				continue
			}
			result, err := s.interactiveTurn(request, frames, id)
			if err != nil {
				return err
			}
			request.result <- result
			id++
		}
	}
}

func (s *acpStream) drainIdle(frames <-chan acpMessage) error {
	for range maxACPMessages {
		select {
		case m, ok := <-frames:
			if err := s.idleMessage(m, ok); err != nil {
				return err
			}
		default:
			return nil
		}
	}
	return errors.New("ACP 空闲通知超过处理上限")
}

func (s *acpStream) idleMessage(m acpMessage, ok bool) error {
	if !ok {
		return errConversationClosed
	}
	s.answer.Reset()
	if _, err := s.consume(m); err != nil {
		return err
	}
	if m.Method == "" || s.answer.Len() != 0 {
		return errors.New("ACP 在空闲时发送了回合数据")
	}
	return nil
}

func (s *acpStream) interactiveTurn(request conversationRequest, frames <-chan acpMessage, id int) (conversationReply, error) {
	s.answer.Reset()
	params := map[string]any{"sessionId": s.sessionID, "prompt": []map[string]string{{"type": "text", "text": request.text}}}
	if err := s.write.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "method": "session/prompt", "params": params}); err != nil {
		return conversationReply{}, err
	}
	for range maxACPMessages {
		select {
		case <-request.ctx.Done():
			return conversationReply{}, request.ctx.Err()
		case raw, ok := <-frames:
			if !ok {
				return conversationReply{}, errConversationClosed
			}
			m, err := s.consume(raw)
			if err != nil {
				return conversationReply{}, err
			}
			if m.Method != "" {
				continue
			}
			if string(m.ID) != strconv.Itoa(id) {
				return conversationReply{}, errors.New("ACP 回合响应标识不匹配")
			}
			if len(m.Error) != 0 {
				return conversationReply{err: safeConversationError(m.Error)}, nil
			}
			var result struct{ StopReason string }
			if json.Unmarshal(m.Result, &result) != nil || result.StopReason != "end_turn" {
				return conversationReply{err: errors.New("ACP 回合未正常完成")}, nil
			}
			return conversationReply{text: s.answer.String()}, nil
		}
	}
	return conversationReply{}, fmt.Errorf("ACP 回合超过 %d 条协议消息", maxACPMessages)
}

func safeConversationError(raw json.RawMessage) error {
	var remote struct{ Code int }
	_ = json.Unmarshal(raw, &remote)
	if remote.Code == -32000 {
		return errors.New("ACP 模型拒绝请求，请核对登录和模型服务配置")
	}
	return fmt.Errorf("ACP 模型请求失败（%d）", remote.Code)
}
