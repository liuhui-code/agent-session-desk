package wirev2

import "strings"

// NewKeyInput carries a validated backend key token, not VT bytes or fabricated
// Win32 records. The selected original handler remains the mode authority.
func NewKeyInput(id uint64, binding [16]byte, name string, single bool, budget *ViewBudget) (*OutgoingInput, error) {
	if !ValidInputKey(name) {
		return nil, inputError("invalid-key")
	}
	operation := "keys"
	if single {
		operation = "key"
	}
	return newInput(id, binding, operation, name, budget)
}

// ValidInputKey is the finite canonical subset emitted by PlanKey. Prefixes
// occur at most once in C/M/S order; arbitrary backend commands are not input.
func ValidInputKey(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, prefix := range []string{"C-", "M-", "S-"} {
		name = strings.TrimPrefix(name, prefix)
	}
	if len(name) == 1 {
		b := name[0]
		return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.ContainsRune("@[]\\^_/?-", rune(b))
	}
	switch name {
	case "Space", "Enter", "BSpace", "Tab", "BTab", "Escape", "Left", "Right", "Up", "Down", "Home", "End", "PPage", "NPage", "DC", "IC", "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12":
		return true
	}
	return false
}
