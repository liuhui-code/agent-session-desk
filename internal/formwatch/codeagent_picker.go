package formwatch

import (
	"crypto/sha256"
	"regexp"
	"strings"
)

var codeAgentChoice = regexp.MustCompile(`^([❯›] +)?([1-9])\. +(\S.*)$`)

// Match the question-specific footer at the bottom of the current menu. A
// completed menu can remain above the live composer.
func codeAgentPicker(lines []string) Observation {
	end := len(lines) - 1
	for end >= 0 {
		line := strings.TrimSpace(lines[end])
		if line != "" && (!strings.HasPrefix(line, "╰") || strings.Trim(line, "╰─╯") != "") {
			break
		}
		end--
	}
	footer := ""
	for i := end; i >= 0 && i > end-3; i-- {
		footer = strings.Join(strings.Fields(codeAgentLine(lines[i])+" "+footer), " ")
		switch footer {
		case "Enter to select · Tab/Arrow keys to navigate · Esc to cancel", "Enter to select · ↑/↓ to navigate · Esc to cancel":
			return codeAgentOptions(lines[:i])
		}
	}
	return Observation{Known: true}
}

func codeAgentLine(line string) string {
	line = strings.TrimRight(line, " ")
	start := strings.TrimLeft(line, " ")
	if strings.HasPrefix(start, "│") || strings.HasPrefix(start, "┃") {
		line = start[len("│"):]
	}
	return strings.TrimRight(strings.TrimRight(line, "│┃"), " ")
}

func codeAgentOptions(lines []string) Observation {
	var options [9]string
	last, previous, selected, first := 0, 0, 0, -1
	for i := len(lines) - 1; i >= max(0, len(lines)-32); i-- {
		line := codeAgentLine(lines[i])
		text := strings.TrimSpace(line)
		m := codeAgentChoice.FindStringSubmatch(text)
		if m == nil {
			if text == "" || strings.HasPrefix(line, "    ") && !strings.HasPrefix(text, "❯") && !strings.HasPrefix(text, "›") {
				continue // Blank rows and indented option descriptions.
			}
			break
		}
		n := int(m[2][0] - '0')
		if last == 0 {
			last = n
		} else if n != previous-1 {
			return Observation{}
		}
		previous = n
		if m[1] != "" {
			selected++
		}
		options[n-1] = strings.Join(strings.Fields(m[3]), " ")
		if n == 1 {
			first = i
			break
		}
	}
	if first < 1 || last < 2 || selected != 1 {
		return Observation{}
	}
	heading := first - 1
	for heading >= 0 && strings.TrimSpace(codeAgentLine(lines[heading])) == "" {
		heading--
	}
	if heading < 0 || quotedForm(lines, heading) {
		return Observation{Known: true}
	}
	title := strings.TrimSpace(codeAgentLine(lines[heading]))
	tool := false
	for i := heading - 1; i >= 0; i-- {
		text := strings.TrimSpace(codeAgentLine(lines[i]))
		text = strings.TrimPrefix(strings.TrimPrefix(text, "● "), "⏺ ")
		if text == "AskUserQuestion" || strings.HasPrefix(text, "AskUserQuestion(") {
			if quotedForm(lines, i) {
				return Observation{Known: true}
			}
			tool = true
			break
		}
	}
	custom := strings.ToLower(strings.TrimSuffix(options[last-1], "."))
	if !tool && (custom != "type something" || !strings.HasSuffix(title, "?") && !strings.HasSuffix(title, "？")) {
		return Observation{Known: true}
	}
	identity := "codeagent:question\n" + title + "\n" + strings.Join(options[:last], "\n")
	return Observation{Digest: sha256.Sum256([]byte(identity)), Found: true, Known: true, Kind: "question"}
}
