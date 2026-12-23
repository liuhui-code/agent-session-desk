package prediction

import (
	"bufio"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

type acpMessage struct {
	JSONRPC, Method           string
	ID, Params, Result, Error json.RawMessage
}

type acpStream struct {
	allowBareJSONRPC      bool
	write                 *json.Encoder
	read                  *bufio.Scanner
	closeRead             func() error
	sessionID, suggestion string
	requiredMode          string
	strictMode            bool
	answer                strings.Builder
	native                bool
	count                 int
	answerLimit           int
}

func (s *acpStream) call(id int, method string, params map[string]any, dst any) error {
	if err := s.write.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return err
	}
	for {
		message, err := s.next()
		if err != nil {
			return err
		}
		if message.Method != "" {
			continue
		}
		if string(message.ID) != strconv.Itoa(id) || len(message.Error) != 0 || len(message.Result) == 0 || string(message.Result) == "null" {
			return errors.New("prediction adapter returned an unexpected reply")
		}
		return json.Unmarshal(message.Result, dst)
	}
}

func (s *acpStream) next() (acpMessage, error) {
	s.count++
	if s.count > maxACPMessages {
		return acpMessage{}, errors.New("prediction adapter stream exceeded its limit")
	}
	m, err := s.readMessage()
	if err != nil {
		return m, err
	}
	return s.consume(m)
}

func (s *acpStream) readMessage() (acpMessage, error) {
	var m acpMessage
	if !s.read.Scan() {
		return m, errors.New("prediction adapter stream closed or exceeded its limit")
	}
	line := s.read.Bytes()
	if !utf8.Valid(line) || json.Unmarshal(line, &m) != nil || (m.JSONRPC != "2.0" && !(s.allowBareJSONRPC && m.JSONRPC == "")) {
		return m, errors.New("invalid prediction adapter message")
	}
	return m, nil
}

func (s *acpStream) consume(m acpMessage) (acpMessage, error) {
	if m.Method != "" && len(m.ID) != 0 {
		// No client filesystem, terminal or permission capability is granted.
		return m, errors.New("prediction adapter requested a client operation")
	}
	if m.Method != "session/update" || s.sessionID == "" {
		return m, nil
	}
	var params struct {
		SessionID string
		Update    struct {
			SessionUpdate string
			CurrentModeID string
			ConfigOptions []acpConfigOption
			Content       struct{ Type, Text string }
		}
	}
	if err := json.Unmarshal(m.Params, &params); err != nil {
		return m, err
	}
	if params.SessionID != s.sessionID {
		return m, nil
	}
	u := params.Update
	if s.requiredMode != "" {
		switch u.SessionUpdate {
		case "current_mode_update":
			if u.CurrentModeID != s.requiredMode {
				return m, errors.New("prediction adapter changed the confirmed permission mode")
			}
		case "config_option_update":
			if s.strictMode && !predictionModeConfirmed(acpOpenedSession{SessionID: s.sessionID, ConfigOptions: u.ConfigOptions}, s.requiredMode, true) {
				return m, errors.New("prediction adapter changed the confirmed permission mode")
			}
			for _, option := range u.ConfigOptions {
				if option.ID == "mode" && option.CurrentValue != s.requiredMode {
					return m, errors.New("prediction adapter changed the confirmed permission mode")
				}
			}
		}
	}
	if strings.HasPrefix(u.SessionUpdate, "tool_call") {
		return m, errors.New("prediction adapter attempted to use a tool")
	}
	if s.native {
		text, matched, err := DecodeNativeUpdate(m.Params, s.sessionID)
		if matched {
			s.suggestion = text
		}
		return m, err
	}
	if u.SessionUpdate == "agent_message_chunk" && u.Content.Type == "text" {
		limit := s.answerLimit
		if limit == 0 {
			limit = MaxTextBytes
		}
		if s.answer.Len()+len(u.Content.Text) > limit {
			return m, errors.New("prediction exceeded its text limit")
		}
		s.answer.WriteString(u.Content.Text)
	}
	return m, nil
}
