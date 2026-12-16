package formwatch

import (
	"crypto/sha256"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// DevEco/OpenCode-style panels have a left split border and a specific action
// strip. These are visual hints, not verified request IDs or Agent events.
// Reference/provenance and unverified native versions are in testdata/README.md.
func devecoPicker(lines []string) Observation {
	lines = devecoPanelColumns(lines)
	var panel []string
	start := -1
	for i, line := range lines {
		text := strings.TrimLeft(line, " ")
		if strings.HasPrefix(text, "┃") || strings.HasPrefix(text, "│") {
			if start < 0 {
				start = i
			}
			text = strings.TrimSpace(string([]rune(text)[1:]))
			// The native application's sidebar is outside this panel. Never use
			// its labels as form evidence or identity.
			if end := strings.IndexAny(text, "┃│"); end >= 0 {
				text = text[:end]
			}
			panel = append(panel, strings.Join(strings.Fields(text), " "))
			continue
		}
		if strings.TrimSpace(line) != "" {
			panel, start = nil, -1
		}
	}
	if len(panel) == 0 {
		return Observation{Known: true}
	}
	for len(panel) > 0 && panel[len(panel)-1] == "" {
		panel = panel[:len(panel)-1]
	}
	if len(panel) == 0 {
		return Observation{Known: true}
	}
	if quotedForm(lines, start) {
		return Observation{Known: true}
	}
	last := panel[len(panel)-1]
	kind := ""
	header := -1
	for i, text := range panel {
		switch text {
		case "△ Permission required", "△ Always allow", "△ Reject permission":
			header = i
		}
	}
	if header >= 0 {
		if quotedForm(panel, header) {
			return Observation{Known: true}
		}
		kind = "approval"
		body := strings.Join(panel[header:], "\n")
		complete := false
		switch panel[header] {
		case "△ Permission required":
			complete = strings.HasSuffix(last, "⇆ select enter confirm") && strings.Contains(body, "Allow once Allow always Reject")
		case "△ Always allow":
			complete = strings.HasSuffix(last, "⇆ select enter confirm") && strings.Contains(body, "Confirm Cancel") && strings.Contains(body, "until DevEco Code is restarted")
		case "△ Reject permission":
			complete = last == "enter confirm esc cancel" && strings.Contains(body, "Tell DevEco Code what to do differently")
		}
		if !complete {
			return Observation{}
		}
	} else {
		// Questions have no fixed heading: require their complete action strip
		// plus consecutive numbered choices, or the separate Review/Confirm page.
		footer := strings.TrimPrefix(last, "⇆ tab ")
		if footer != "↑↓ select enter submit esc dismiss" && footer != "↑↓ select enter confirm esc dismiss" && footer != "↑↓ select enter toggle esc dismiss" && !(footer == "enter submit esc dismiss" && strings.HasPrefix(last, "⇆ tab ")) {
			for _, text := range panel {
				if strings.Contains(text, "Type your own answer") || strings.HasPrefix(text, "↑↓ select") || strings.HasPrefix(text, "⇆ tab") {
					return Observation{}
				}
			}
			return Observation{Known: true}
		}
		options, review, confirm := 0, false, false
		for _, text := range panel[:len(panel)-1] {
			review = review || text == "Review"
			confirm = confirm || strings.HasSuffix(text, " Confirm")
			prefix, label, ok := strings.Cut(text, ". ")
			if !ok || len(prefix) > 2 {
				continue
			}
			n, err := strconv.Atoi(prefix)
			if err != nil {
				continue
			}
			if n != options+1 || label == "" {
				return Observation{}
			}
			options++
		}
		if options == 0 && !(review && confirm) {
			return Observation{}
		}
		kind = "question"
		header = 0
	}
	var identity strings.Builder
	identity.WriteString("deveco:" + kind + "\n")
	for _, text := range panel[header : len(panel)-1] {
		text = strings.ReplaceAll(text, "[✓]", "[]")
		text = strings.ReplaceAll(text, "[ ]", "[]")
		identity.WriteString(strings.TrimSpace(strings.TrimSuffix(text, "✓")))
		identity.WriteByte('\n')
	}
	return Observation{Digest: sha256.Sum256([]byte(identity.String())), Found: true, Known: true, Kind: kind}
}

// A wide native DevEco sidebar has no vertical separator. Infer its column
// only from whitespace after the complete fixed action strip, or right-only
// rows below it. Never hardcode a terminal width or the vendor's sidebar size.
func devecoPanelColumns(lines []string) []string {
	for i, line := range lines {
		t := strings.TrimLeft(line, " ")
		if !strings.HasPrefix(t, "┃") && !strings.HasPrefix(t, "│") {
			continue
		}
		for _, ending := range []string{"enter confirm", "esc dismiss", "esc cancel"} {
			end := strings.LastIndex(line, ending)
			if end < 0 {
				continue
			}
			end += len(ending)
			width := 0
			if tail := line[end:]; strings.HasPrefix(tail, "   ") && strings.TrimSpace(tail) != "" {
				width = ansi.StringWidth(line[:end+len(tail)-len(strings.TrimLeft(tail, " "))])
			}
			for _, below := range lines[i+1:] {
				trimmed := strings.TrimLeft(below, " ")
				if trimmed == "" || strings.HasPrefix(trimmed, "┃") || strings.HasPrefix(trimmed, "│") {
					continue
				}
				column := len(below) - len(trimmed)
				if column > ansi.StringWidth(line[:end])+2 && (width == 0 || column < width) {
					width = column
				}
			}
			if width > 0 {
				cropped := make([]string, len(lines))
				for j, row := range lines {
					cropped[j] = ansi.Truncate(row, width, "")
				}
				return cropped
			}
		}
	}
	return lines
}
