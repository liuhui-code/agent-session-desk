package attentionhttp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func pointer(v any, path string) (any, bool) {
	if path == "" {
		return v, true
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		switch x := v.(type) {
		case map[string]any:
			var ok bool
			v, ok = x[part]
			if !ok {
				return nil, false
			}
		case []any:
			i, e := strconv.Atoi(part)
			if e != nil || i < 0 || i >= len(x) {
				return nil, false
			}
			v = x[i]
		default:
			return nil, false
		}
	}
	return v, true
}
func textField(v any, path string) string {
	x, _ := pointer(v, path)
	s, _ := x.(string)
	return s
}

type request struct{ ID, Session string }

func (l *Listener) decodeRequest(v any, end bool) (request, error) {
	path := l.config.Fields.RequestID
	if end {
		path = l.config.Fields.EndRequestID
	}
	r := request{textField(v, path), textField(v, l.config.Fields.SessionID)}
	if !validExternal(r.ID) || !validExternal(r.Session) {
		return r, fmt.Errorf("HTTP question missing valid request/session identity")
	}
	return r, nil
}
func (l *Listener) accept(ctx context.Context, name string, data []byte) error {
	r, state, err := l.decodeEvent(name, data)
	if err != nil || state == "" {
		return err
	}
	return l.apply(ctx, r, state)
}
func (l *Listener) decodeEvent(name string, data []byte) (request, string, error) {
	var v any
	if json.Unmarshal(data, &v) != nil {
		return request{}, "", fmt.Errorf("invalid HTTP question event JSON")
	}
	if l.config.Fields.EventType != "" {
		name = textField(v, l.config.Fields.EventType)
	}
	state := ""
	switch name {
	case "question.asked":
		state = "pending"
	case "question.replied":
		state = "resolved"
	case "question.rejected":
		state = "withdrawn"
	default:
		return request{}, "", nil
	}
	payload, ok := pointer(v, l.config.Fields.EventData)
	if !ok {
		return request{}, "", fmt.Errorf("HTTP question event payload missing")
	}
	r, err := l.decodeRequest(payload, state != "pending")
	return r, state, err
}
