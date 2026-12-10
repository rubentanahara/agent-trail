package trail

import (
	"encoding/json"
	"regexp"
	"strings"
)

const (
	sniffShare      = 0.8
	logShare        = 0.5
	minMarkerLines  = 2
	minLogLines     = 3
	minHeadingLines = 2
)

var opaqueLangs = map[string]bool{"output": true, "out": true, "txt": true}

var (
	diffHeader      = regexp.MustCompile(`(?m)^(diff --git |@@ -\d)`)
	grepPrefixed    = regexp.MustCompile(`^([^\s:]+):\d+[:-]`)
	grepNumbered    = regexp.MustCompile(`^\d+[:-]`)
	grepHeading     = regexp.MustCompile(`^[\w@~.-]*[/.][\w@~./-]*$`)
	gitLogLine      = regexp.MustCompile(`^([0-9a-f]{7,40} |## \S|[MADRCU?]{1,2} \S)`)
	testMarker      = regexp.MustCompile(`(?m)^(ok|OK|FAIL|PASS|--- (PASS|FAIL)|=== RUN|ℹ (pass|fail) \d)\b|\b\d+ (passed|failed)\b|^\s*Tests?:\s|\b(passed|failed) \(\d`)
	logLine         = regexp.MustCompile(`^\s*(\[?\d{4}-\d\d-\d\d[T ]|\[?(INFO|WARN|WARNING|ERROR|DEBUG|TRACE)\b|(info|warn|dbug|fail|crit|trce):)`)
	markdownHeading = regexp.MustCompile(`(?m)^#{1,6} \S`)
)

func resultSpans(hint contentHint, text string) []CodeSpan {
	if text == "" || strings.HasPrefix(text, FailedPrefix) {
		return nil
	}
	if !hint.known() || hint.Weak || opaqueLangs[hint.Lang] {
		if sniffed := sniffHint(text); sniffed.known() || !hint.Weak {
			hint = sniffed
		}
	}
	switch {
	case !hint.known():
		return nil
	case hint.Gutter == GutterGrep:
		return grepSpans(hint, text)
	}
	return []CodeSpan{{Start: 0, End: len(text), Lang: hint.Lang, Path: hint.Path, Gutter: hint.Gutter}}
}

func sniffHint(text string) contentHint {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return contentHint{}
	}
	if (trimmed[0] == '{' || trimmed[0] == '[') && json.Valid([]byte(trimmed)) {
		return contentHint{Lang: langJSON}
	}
	if diffHeader.MatchString(text) {
		return contentHint{Lang: langDiff}
	}
	lines := nonBlankLines(trimmed)
	switch {
	case looksLikeGrep(lines):
		return contentHint{Gutter: GutterGrep}
	case share(lines, gitLogLine.MatchString) >= sniffShare:
		return contentHint{Lang: LangGitLog}
	case len(testMarker.FindAllStringIndex(text, -1)) >= minMarkerLines:
		return contentHint{Lang: LangTestLog}
	case len(lines) >= minLogLines && share(lines, logLine.MatchString) >= logShare:
		return contentHint{Lang: LangLogs}
	case len(markdownHeading.FindAllStringIndex(text, -1)) >= minHeadingLines:
		return contentHint{Lang: langMarkdown}
	}
	return contentHint{}
}

func looksLikeGrep(lines []string) bool {
	prefixed := 0
	for _, line := range lines {
		if grepPrefixed.MatchString(line) {
			prefixed++
		}
	}
	grepish := func(line string) bool {
		return grepPrefixed.MatchString(line) || grepNumbered.MatchString(line) || grepHeading.MatchString(line) || line == "--"
	}
	return prefixed >= minMarkerLines && share(lines, grepish) >= sniffShare
}

func grepSpans(hint contentHint, text string) []CodeSpan {
	var spans []CodeSpan
	heading, previous := hint.Path, ""
	at := 0
	for line := range strings.Lines(text) {
		start := at
		at += len(line)
		body := strings.TrimRight(line, "\r\n")
		path := grepLinePath(body, heading)
		if path == "" && grepHeading.MatchString(body) {
			heading = body
		}
		switch path {
		case "":
		case previous:
			spans[len(spans)-1].End = start + len(body)
		default:
			spans = append(spans, CodeSpan{Start: start, End: start + len(body), Lang: extensionLang(path), Path: path, Gutter: GutterGrep})
		}
		previous = path
	}
	return spans
}

func grepLinePath(line, heading string) string {
	if match := grepPrefixed.FindStringSubmatch(line); match != nil {
		return match[1]
	}
	if grepNumbered.MatchString(line) {
		return heading
	}
	return ""
}

func nonBlankLines(text string) []string {
	var lines []string
	for line := range strings.Lines(text) {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func share(lines []string, matches func(string) bool) float64 {
	if len(lines) == 0 {
		return 0
	}
	matched := 0
	for _, line := range lines {
		if matches(line) {
			matched++
		}
	}
	return float64(matched) / float64(len(lines))
}
