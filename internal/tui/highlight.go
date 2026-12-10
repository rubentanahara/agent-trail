package tui

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/x/ansi"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

const (
	maxHighlightBytes = 256 << 10
	codeThemeName     = "monokai"
	markdownLang      = "markdown"
)

var markdownKinds = map[trail.Kind]bool{trail.KindUser: true, trail.KindAssistant: true, trail.KindThinking: true}

func styleDetail(event trail.Event, detail trail.Detail) string {
	spans := detail.Spans
	if markdownKinds[event.Kind] {
		spans = markdownSpans(detail.Text)
	}
	return styleSpans(detail.Text, spans)
}

func markdownSpans(text string) []trail.CodeSpan {
	return []trail.CodeSpan{{Start: 0, End: len(text), Lang: markdownLang}}
}

func usable(span trail.CodeSpan, at, size int) bool {
	return span.Start >= at && span.Start < span.End && span.End <= size
}

func styleSpans(text string, spans []trail.CodeSpan) string {
	var out strings.Builder
	at, styled := 0, false
	for _, span := range spans {
		if !usable(span, at, len(text)) {
			continue
		}
		out.WriteString(text[at:span.Start])
		out.WriteString(highlightCode(text[span.Start:span.End], span))
		at, styled = span.End, true
	}
	if !styled {
		return ""
	}
	out.WriteString(text[at:])
	return out.String()
}

var gutterPatterns = map[trail.Gutter]*regexp.Regexp{
	trail.GutterNumbered: regexp.MustCompile(`^\s*\d+(?:\t|→)`),
	trail.GutterGrep:     regexp.MustCompile(`^(?:[^\s:]+:)?\d+[:-]`),
}

var gutterStyle = faintStyle.TabWidth(lipgloss.NoTabConversion)

func highlightCode(code string, span trail.CodeSpan) string {
	if pattern, ok := gutterPatterns[span.Gutter]; ok {
		return highlightBehindGutter(code, span, pattern)
	}
	return highlightTokens(code, span)
}

func highlightBehindGutter(code string, span trail.CodeSpan, pattern *regexp.Regexp) string {
	lines := strings.Split(code, "\n")
	gutters := make([]string, len(lines))
	bodies := make([]string, len(lines))
	for i, line := range lines {
		cut := len(pattern.FindString(line))
		gutters[i], bodies[i] = line[:cut], line[cut:]
	}
	painted := strings.Split(highlightTokens(strings.Join(bodies, "\n"), span), "\n")
	if len(painted) != len(lines) {
		return code
	}
	for i, gutter := range gutters {
		if gutter != "" {
			lines[i] = gutterStyle.Render(gutter) + painted[i]
		} else {
			lines[i] = painted[i]
		}
	}
	return strings.Join(lines, "\n")
}

func highlightTokens(code string, span trail.CodeSpan) string {
	lexer := lexerFor(span)
	if lexer == nil || len(code) > maxHighlightBytes {
		return code
	}
	tokens, err := chroma.Coalesce(lexer).Tokenise(&chroma.TokeniseOptions{State: "root"}, code)
	if err != nil {
		return code
	}
	styled := paintTokens(code, tokens.Tokens())
	if ansi.Strip(styled) != code {
		return code
	}
	return styled
}

func lexerFor(span trail.CodeSpan) chroma.Lexer {
	if span.Path != "" {
		if lexer := lexers.Match(span.Path); lexer != nil {
			return lexer
		}
	}
	if lexer := lexers.Get(span.Lang); lexer != nil {
		return lexer
	}
	if span.Lang == "" {
		return nil
	}
	return lexers.Match("x." + span.Lang)
}

func paintTokens(code string, tokens []chroma.Token) string {
	theme := styles.Get(codeThemeName)
	painted := map[chroma.TokenType]lipgloss.Style{}
	var out strings.Builder
	remaining := len(code)
	for _, token := range tokens {
		if remaining == 0 {
			break
		}
		value := token.Value[:min(len(token.Value), remaining)]
		remaining -= len(value)
		style, seen := painted[token.Type]
		if !seen {
			style = lipgloss.NewStyle().TabWidth(lipgloss.NoTabConversion)
			style = withEntry(style, theme.Get(token.Type))
			painted[token.Type] = style
		}
		writePainted(&out, value, style)
	}
	out.WriteString(code[len(code)-remaining:])
	return out.String()
}

func writePainted(out *strings.Builder, value string, style lipgloss.Style) {
	for i, line := range strings.Split(value, "\n") {
		if i > 0 {
			out.WriteByte('\n')
		}
		if line != "" {
			out.WriteString(style.Render(line))
		}
	}
}

func withEntry(style lipgloss.Style, entry chroma.StyleEntry) lipgloss.Style {
	if entry.Colour.IsSet() {
		style = style.Foreground(lipgloss.Color(entry.Colour.String()))
	}
	return style.Bold(entry.Bold == chroma.Yes).Italic(entry.Italic == chroma.Yes).Underline(entry.Underline == chroma.Yes)
}
