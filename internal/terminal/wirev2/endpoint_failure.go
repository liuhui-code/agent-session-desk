package wirev2

import "bytes"

// DecodeEndpointFailure never formats peer strings. Known pairs map to local
// constant classes; unrecognized peer labels stay a generic refusal. This is
// structural diagnostic evidence, not proof of process death or input result.
func DecodeEndpointFailure(data []byte) (error, bool) {
	if _, e := InspectJSON(Control, data); e != nil {
		return e, true
	}
	var kind jsonSpan
	e := viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, s jsonSpan) error {
		if bytes.Equal(k, []byte("type")) {
			kind = s
		}
		return nil
	})
	if e != nil {
		return e, true
	}
	if kind.end == 0 || !viewLiteral(data, kind, `"failed"`) {
		return nil, false
	}
	names := [...]string{"schema", "type", "phase", "reason", "declared", "read"}
	var fields [len(names)]jsonSpan
	e = viewFields(data, jsonSpan{viewSpace(data, 0), len(data)}, func(k []byte, s jsonSpan) error {
		for i, name := range names {
			if bytes.Equal(k, []byte(name)) {
				fields[i] = s
				return nil
			}
		}
		return controlError("invalid-peer-failure")
	})
	if e != nil {
		return e, true
	}
	for _, s := range fields {
		if s.end == 0 {
			return controlError("invalid-peer-failure"), true
		}
	}
	schema, e := viewUint(data, fields[0], 1)
	if e != nil || schema != 1 {
		return controlError("invalid-peer-failure"), true
	}
	phase, e := bindPlain(data, fields[2], 64)
	if e != nil {
		return controlError("invalid-peer-failure"), true
	}
	reason, e := bindPlain(data, fields[3], 64)
	if e != nil {
		return controlError("invalid-peer-failure"), true
	}
	declared, e := viewUint(data, fields[4], uint64(^uint32(0)))
	if e != nil {
		return controlError("invalid-peer-failure"), true
	}
	read, e := viewUint(data, fields[5], uint64(^uint32(0)))
	if e != nil {
		return controlError("invalid-peer-failure"), true
	}
	p, r := "peer", "refused"
	switch string(phase) + "/" + string(reason) {
	case "endpoint/resync-order":
		p, r = "peer-endpoint", "resync-order"
	case "endpoint/update-baseline":
		p, r = "peer-endpoint", "update-baseline"

	case "copy/selection-work-limit":
		p, r = "peer-copy", "selection-work-limit"
	case "copy/selection-text-limit":
		p, r = "peer-copy", "selection-text-limit"
	case "copy/selection-bounds":
		p, r = "peer-copy", "selection-bounds"
	case "copy/selection-stale":
		p, r = "peer-copy", "selection-stale"
	case "copy/parser-unavailable":
		p, r = "peer-copy", "parser-unavailable"
	case "copy/target-missing":
		p, r = "peer-copy", "target-missing"
	case "copy/resource-limit":
		p, r = "peer-copy", "resource-limit"
	case "copy/duplicate-yank":
		p, r = "peer-copy", "duplicate-yank"
	case "copy/closed":
		p, r = "peer-copy", "closed"
	case "copy/nested-operation":
		p, r = "peer-copy", "nested-operation"
	case "copy/native-copy-failed":
		p, r = "peer-copy", "native-copy-failed"
	case "copy/binding-refused":
		p, r = "peer-copy", "binding-refused"
	case "copy/binding-failed":
		p, r = "peer-copy", "binding-failed"
	case "copy/interaction-work-limit":
		p, r = "peer-copy", "interaction-work-limit"
	case "input/mouse-release-unconfirmed":
		p, r = "peer-input", "mouse-release-unconfirmed"
	case "identity/stale-scope":
		p, r = "peer-identity", "stale-scope"
	case "identity/target-missing":
		p, r = "peer-identity", "target-missing"
	case "endpoint-bind/target-mismatch":
		p, r = "peer-bind", "target-mismatch"
	case "endpoint-bind/capture-expired":
		p, r = "peer-bind", "capture-expired"
	case "endpoint-bind/resource-limit":
		p, r = "peer-bind", "resource-limit"
	case "endpoint/producer-timeout":
		p, r = "peer-endpoint", "producer-timeout"
	case "endpoint/producer-ended":
		p, r = "peer-endpoint", "producer-ended"
	case "endpoint/resource-limit":
		p, r = "peer-endpoint", "resource-limit"
	case "endpoint/view-send-timeout":
		p, r = "peer-endpoint", "view-send-timeout"
	case "endpoint/event-send-timeout":
		p, r = "peer-endpoint", "event-send-timeout"
	case "endpoint/event-receive-timeout":
		p, r = "peer-endpoint", "event-receive-timeout"
	case "endpoint/consumer-stalled":
		p, r = "peer-endpoint", "consumer-stalled"
	case "endpoint/control-capacity":
		p, r = "peer-endpoint", "control-capacity"
	case "endpoint/view-credit":
		p, r = "peer-endpoint", "view-credit"
	case "endpoint/control-order":
		p, r = "peer-endpoint", "control-order"
	case "endpoint/control-schema":
		p, r = "peer-endpoint", "control-schema"
	case "endpoint/control-binding":
		p, r = "peer-endpoint", "control-binding"
	case "endpoint/unexpected-kind":
		p, r = "peer-endpoint", "unexpected-kind"
	case "endpoint/message-id-reused":
		p, r = "peer-endpoint", "message-id-reused"
	case "view-capture/resource-limit":
		p, r = "peer-capture", "resource-limit"
	case "view-capture/bounds":
		p, r = "peer-capture", "bounds"
	case "view-encode/message-limit":
		p, r = "peer-view", "message-limit"
	case "event/capacity":
		p, r = "peer-event", "capacity"
	case "event/resource-limit":
		p, r = "peer-event", "resource-limit"
	case "event/ack-order":
		p, r = "peer-event", "ack-order"
	case "event/sequence-exhausted":
		p, r = "peer-event", "sequence-exhausted"
	case "event/scope":
		p, r = "peer-event", "scope"
	case "event/message-limit":
		p, r = "peer-event", "message-limit"
	case "event/producer-ended":
		p, r = "peer-event", "producer-ended"
	case "event/producer-timeout":
		p, r = "peer-event", "producer-timeout"
	case "input/handler-uncertain":
		p, r = "peer-input", "handler-uncertain"
	case "input/native-uncertain":
		p, r = "peer-input", "native-uncertain"
	case "input/console-uncertain":
		p, r = "peer-input", "console-uncertain"
	case "input/control-uncertain":
		p, r = "peer-input", "control-uncertain"
	case "input/mode-query-unavailable":
		p, r = "peer-input", "mode-query-unavailable"
	case "endpoint/input-mode-timeout":
		p, r = "peer-input", "input-mode-timeout"
	case "input/native-unavailable":
		p, r = "peer-input", "native-unavailable"
	case "input/native-fence-missing":
		p, r = "peer-input", "native-fence-missing"
	case "input/producer-ended":
		p, r = "peer-input", "producer-ended"
	case "endpoint/input-assembly-timeout":
		p, r = "peer-input", "input-assembly-timeout"
	case "endpoint/input-queue-timeout":
		p, r = "peer-input", "input-queue-timeout"
	case "endpoint/input-main-timeout":
		p, r = "peer-input", "input-main-timeout"
	case "endpoint/input-native-timeout":
		p, r = "peer-input", "input-native-timeout"
	case "endpoint/viewport-baseline":
		p, r = "peer-viewport", "baseline"
	case "viewport/native-uncertain":
		p, r = "peer-viewport", "native-uncertain"
	case "viewport/observer-unavailable":
		p, r = "peer-viewport", "observer-unavailable"
	case "viewport/effective-size":
		p, r = "peer-viewport", "effective-size"
	case "viewport/client-missing":
		p, r = "peer-viewport", "client-missing"
	case "endpoint/copy-baseline":
		p, r = "peer-copy-state", "baseline"
	case "endpoint/mutation-baseline":
		p, r = "peer-mutation", "baseline"
	case "copy-state/parser-unavailable":
		p, r = "peer-copy-state", "parser-unavailable"
	case "copy-state/target-missing":
		p, r = "peer-copy-state", "target-missing"
	case "copy-state/bounds":
		p, r = "peer-copy-state", "bounds"
	case "copy-state/state-uncertain":
		p, r = "peer-copy-state", "state-uncertain"
	case "input/copy-command":
		p, r = "peer-copy-state", "invalid-command"
	}
	return NewFailure(p, r, uint32(declared), uint32(read), nil), true
}
