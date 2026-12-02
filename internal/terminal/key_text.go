package terminal

// A known logical control key wins over its protocol's associated text. Accept
// only its own canonical C0 forms, never arbitrary payload masquerading as Enter.
func controlKeyText(key, text string) (special, valid bool) {
	switch key {
	case "Enter":
		return true, text == "\r" || text == "\n" || text == "\r\n"
	case "Tab", "BTab":
		return true, text == "\t"
	case "BSpace":
		return true, text == "\b" || text == "\x7f"
	case "Escape":
		return true, text == "\x1b"
	}
	return false, false
}
