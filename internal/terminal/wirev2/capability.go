package wirev2

import "bytes"

const CapabilityQuery = "ASD-TRANSPORT-CAPABILITIES ; display-message -p ASD-TRANSPORT-UNSUPPORTED"
const CapabilityUnsupported = "ERROR: unknown command: ASD-TRANSPORT-CAPABILITIES\n"
const TransportStart = "PERSISTENT ASD-TRANSPORT-2\n"
const TransportAck = "ASD-TRANSPORT 2 2097152 65536\n"
const MaxCapabilityBytes = 512

type Features uint16

const (
	BoundedControl Features = 1 << iota
	Checkpoint
	ReliableEvent
	Health
	InputReceipt
	LineDelta
	Viewport
	CopyState
	ProgramMouse
	CopyInteraction
	CopyPointer
	Wheel
	ViewNotify
	ViewResync
	ProgramState
	BaseFeatures = BoundedControl | Checkpoint | ReliableEvent | Health
	allFeatures  = BaseFeatures | InputReceipt | LineDelta | Viewport | CopyState | ProgramMouse | CopyInteraction | CopyPointer | Wheel | ViewNotify | ViewResync | ProgramState
)

var featureNames = [...]string{"bounded-control-v1", "checkpoint-v1", "event-v1", "health-v1", "input-receipt-v1", "line-delta-v1", "viewport-v1", "copy-state-v1", "program-mouse-v1", "copy-interaction-v1", "copy-pointer-v1", "wheel-v1", "view-notify-v1", "view-resync-v1", "program-observation-v1"}

// ParseCapability requires the entire LF-terminated record. Only the exact
// unsupported error permits fallback; success does not imply an authenticated
// binding or that this client has implemented the advertised feature set.
func ParseCapability(data []byte) (Features, bool, error) {
	if bytes.Equal(data, []byte(CapabilityUnsupported)) {
		return 0, false, nil
	}
	const prefix = "ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 "
	if len(data) > MaxCapabilityBytes || !bytes.HasPrefix(data, []byte(prefix)) || len(data) <= len(prefix) || data[len(data)-1] != '\n' {
		return 0, false, capabilityError("invalid-reply")
	}
	f, e := ParseFeatures(data[len(prefix) : len(data)-1])
	if e != nil {
		return 0, false, e
	}
	return f, true, nil
}

func capabilityError(reason string) error { return &Error{Phase: "capability", Reason: reason} }
func (f Features) Valid() bool {
	return (f&ViewResync == 0 || f&LineDelta != 0) && f&BaseFeatures == BaseFeatures && f&^allFeatures == 0 && (f&(Viewport|CopyState|ProgramMouse|CopyInteraction|CopyPointer) == 0 || f&InputReceipt != 0) && (f&CopyInteraction == 0 || f&CopyState != 0) && (f&CopyPointer == 0 || f&CopyInteraction != 0) && (f&Wheel == 0 || f&(InputReceipt|CopyState|ProgramMouse) == InputReceipt|CopyState|ProgramMouse)
}
func (f Features) Supports(selected Features) bool {
	return f.Valid() && selected.Valid() && selected&^f == 0
}
func ParseFeatures(data []byte) (Features, error) {
	var result Features
	last := -1
	for len(data) > 0 {
		part, rest, more := bytes.Cut(data, []byte(","))
		found := -1
		for i, name := range featureNames {
			if bytes.Equal(part, []byte(name)) {
				found = i
				break
			}
		}
		if found <= last {
			return 0, capabilityError("invalid-features")
		}
		last = found
		result |= 1 << found
		if !more {
			data = nil
			break
		}
		if len(rest) == 0 {
			return 0, capabilityError("invalid-features")
		}
		data = rest
	}
	if !result.Valid() {
		return 0, capabilityError("missing-base-features")
	}
	return result, nil
}
func (f Features) AppendTo(dst []byte) ([]byte, error) {
	if !f.Valid() {
		return nil, capabilityError("invalid-features")
	}
	first := true
	for i, name := range featureNames {
		if f&(1<<i) == 0 {
			continue
		}
		if !first {
			dst = append(dst, ',')
		}
		first = false
		dst = append(dst, name...)
	}
	return dst, nil
}
func (f Features) Capability() ([]byte, error) {
	line := append(make([]byte, 0, 256), "ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 "...)
	line, e := f.AppendTo(line)
	if e != nil {
		return nil, e
	}
	return append(line, '\n'), nil
}
