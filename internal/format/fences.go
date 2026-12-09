package format

import "strings"

const (
	minFenceLength = 3
	maxFenceIndent = 3
)

func ReplaceFences(text string, rewrite func(lang, body string) string) string {
	lines := strings.SplitAfter(text, "\n")
	var out strings.Builder
	for i := 0; i < len(lines); i++ {
		out.WriteString(lines[i])
		fence, lang, opens := openingFence(lines[i])
		if !opens {
			continue
		}
		closing := closingFence(lines[i+1:], fence)
		if closing < 0 {
			continue
		}
		body := strings.Join(lines[i+1:i+1+closing], "")
		out.WriteString(withFinalNewline(rewrite(lang, body)))
		i += closing
	}
	return out.String()
}

func withFinalNewline(body string) string {
	if body == "" || strings.HasSuffix(body, "\n") {
		return body
	}
	return body + "\n"
}

func openingFence(line string) (fence, lang string, opens bool) {
	trimmed, ok := unindented(line)
	if !ok {
		return "", "", false
	}
	marker := fenceRun(trimmed)
	if len(marker) < minFenceLength {
		return "", "", false
	}
	info := strings.TrimSpace(trimmed[len(marker):])
	if marker[0] == '`' && strings.Contains(info, "`") {
		return "", "", false
	}
	return marker, strings.ToLower(firstWord(info)), true
}

func closingFence(lines []string, fence string) int {
	for i, line := range lines {
		trimmed, ok := unindented(line)
		if !ok {
			continue
		}
		marker := fenceRun(trimmed)
		if marker[:min(1, len(marker))] == fence[:1] && len(marker) >= len(fence) && strings.TrimSpace(trimmed[len(marker):]) == "" {
			return i
		}
	}
	return -1
}

func unindented(line string) (string, bool) {
	trimmed := strings.TrimLeft(line, " ")
	return trimmed, len(line)-len(trimmed) <= maxFenceIndent
}

func fenceRun(line string) string {
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return ""
	}
	return line[:len(line)-len(strings.TrimLeft(line, line[:1]))]
}

func firstWord(info string) string {
	word, _, _ := strings.Cut(info, " ")
	return strings.TrimFunc(word, func(r rune) bool { return r == '{' || r == '}' || r == '.' })
}
