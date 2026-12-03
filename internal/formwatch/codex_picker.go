package formwatch

import (
	"crypto/sha256"
	"regexp"
	"strconv"
	"strings"
)

// These are bounded visual signatures verified against the real Codex 0.173.0
// TUI and fixed source fcff6f63, not an Agent event or arbitrary menu detector.
var codexQuestion = regexp.MustCompile(`^Question ([1-9][0-9]?)/([1-9][0-9]?) \(([0-9]{1,2}) unanswered\)$`)

const approvalFooter = "Press enter to confirm or esc to cancel"
const questionFooter = "tab to add notes | enter to submit answer | esc to interrupt"

func pickerHeader(line string) (question, ok bool) {
	if !strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "   ") {
		return false, false
	}
	s := strings.TrimSpace(line)
	switch s {
	case "Would you like to run the following command?", "Would you like to make the following edits?", "Would you like to grant these permissions?":
		return false, true
	}
	m := codexQuestion.FindStringSubmatch(s)
	if m == nil {
		return false, false
	}
	n, _ := strconv.Atoi(m[1])
	total, _ := strconv.Atoi(m[2])
	remaining, _ := strconv.Atoi(m[3])
	return true, n <= total && remaining <= total
}

func pickerFooter(line string) string {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "Press ") && !strings.HasPrefix(t, "tab ") {
		return ""
	}
	return strings.Join(strings.Fields(t), " ")
}

func codexPicker(lines []string) (digest [32]byte, found, known bool) {
	last := len(lines) - 1
	for last >= 0 && strings.TrimSpace(lines[last]) == "" {
		last--
	}
	if last < 0 {
		return digest, false, true
	}
	footer := pickerFooter(lines[last])
	if footer != approvalFooter && footer != questionFooter {
		// A retained example above a later prompt is not the current form.
		for i := 0; i < last; i++ {
			f := pickerFooter(lines[i])
			if f == approvalFooter || f == questionFooter {
				return digest, false, true
			}
		}
		for _, line := range lines[:last+1] {
			if _, ok := pickerHeader(line); ok {
				return digest, false, false
			}
		}
		return digest, false, true
	}
	header := -1
	question := false
	for i := last - 1; i >= 0; i-- {
		if q, ok := pickerHeader(lines[i]); ok {
			header, question = i, q
			break
		}
	}
	if header < 0 || question != (footer == questionFooter) {
		return digest, false, true
	}
	if quotedForm(lines, header) {
		return digest, false, true
	}
	selected, options := 0, 0
	yes, no := false, false
	var identity strings.Builder
	for i := header; i < last; i++ {
		line := lines[i]
		indent := len(line) - len(strings.TrimLeft(line, " "))
		text := strings.TrimSpace(line)
		isSelected := strings.HasPrefix(text, "› ")
		if isSelected {
			text = strings.TrimPrefix(text, "› ")
		}
		if len(text) > 3 && text[0] >= '1' && text[0] <= '9' && strings.HasPrefix(text[1:], ". ") {
			base := 0
			if question {
				base = 2
			}
			if (isSelected && indent != base) || (!isSelected && indent != base+2) || int(text[0]-'0') != options+1 {
				return digest, false, false
			}
			options++
			if isSelected {
				selected++
			}
			yes = yes || strings.HasPrefix(text[3:], "Yes,")
			no = no || strings.HasPrefix(text[3:], "No,")
		}
		// Selection movement and unrelated output/spinners are not form identity.
		identity.WriteString(strings.Join(strings.Fields(text), " "))
		identity.WriteByte('\n')
	}
	if selected != 1 || options < 2 || (!question && (!yes || !no)) {
		return digest, false, false
	}
	return sha256.Sum256([]byte(identity.String())), true, true
}

func quotedForm(lines []string, header int) bool {
	fenced := false
	for i, line := range lines[:header] {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fenced = !fenced
		}
		if i >= header-2 {
			t = strings.ToLower(t)
			for _, mark := range []string{"example", "sample", "示例", "引用"} {
				if strings.Contains(t, mark) {
					return true
				}
			}
		}
	}
	return fenced
}
