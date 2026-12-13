package uv

// Bound only a recognized mouse-protocol fragment. Ordinary text, paste, bare
// Escape and other CSI/key encodings retain their original decoding behavior.
const maxSGRMouseFragment = 64

// guardSGRMouse returns bytes to discard, or a request to retain a partial
// mouse report. EscTimeout is for ambiguous Escape keys, not a license to turn
// an already recognized SGR mouse report's coordinate suffix into keypresses.
func (d *eventScanner) guardSGRMouse(buf []byte) (discard int, pending bool) {
	start := 0
	if !d.mouseDiscard {
		if len(buf) < 3 || buf[0] != 0x1b || buf[1] != '[' || buf[2] != '<' {
			return 0, false
		}
		start = 3
	}
	for i := start; i < len(buf); i++ {
		ch := buf[i]
		if ch == 'M' || ch == 'm' {
			drop := d.mouseDiscard || i+1 > maxSGRMouseFragment
			d.mouseDiscard = false
			if drop {
				return i + 1, false
			}
			return 0, false
		}
		if ch >= '0' && ch <= '9' || ch == ';' {
			continue
		}
		d.mouseDiscard = false
		// Unknown CSI finals belong to the protocol too. Controls/new Escape and
		// UTF-8 can start fresh user input and must be decoded normally.
		if ch >= 0x40 && ch <= 0x7e {
			return i + 1, false
		}
		return i, false
	}
	if d.mouseDiscard || len(buf) >= maxSGRMouseFragment {
		d.mouseDiscard = true
		return len(buf), false
	}
	return 0, true
}
