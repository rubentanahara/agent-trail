package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

const escape = "\x1b["

func sgrBefore(styled, word string) string {
	at := strings.Index(styled, word)
	start := strings.LastIndex(styled[:at], escape)
	return styled[start:at]
}

func TestHighlightedCodeKeepsTheTextIntact(t *testing.T) {
	cases := map[string]string{
		"tabs":             "fn main() {\n\tlet x = 1;\n}\n",
		"no trailing line": "fn main() {}",
		"carriage returns": "fn main() {\r\n}\r\n",
		"unicode":          "// 日本語 ⚠️\nfn main() {}\n",
		"empty":            "",
	}
	for name, code := range cases {
		t.Run(name, func(t *testing.T) {
			if got := ansi.Strip(highlightCode(code, trail.CodeSpan{Lang: "rs"})); got != code {
				t.Fatalf("got %q, want %q", got, code)
			}
		})
	}
}

func TestHighlightedCodeIsColored(t *testing.T) {
	styled := highlightCode("fn main() {}", trail.CodeSpan{Lang: "rs"})
	if !strings.Contains(styled, escape) {
		t.Fatalf("styled = %q", styled)
	}
}

func TestEveryLineOfAMultiLineTokenCarriesItsOwnColor(t *testing.T) {
	styled := highlightCode("/* one\ntwo\nthree */", trail.CodeSpan{Lang: "rs"})
	for _, line := range strings.Split(styled, "\n") {
		if !strings.Contains(line, escape) {
			t.Fatalf("line %q has no color in %q", line, styled)
		}
	}
}

func TestUnknownLanguageStaysPlain(t *testing.T) {
	if got := highlightCode("some text\n", trail.CodeSpan{Lang: "nosuchlang"}); got != "some text\n" {
		t.Fatalf("got %q", got)
	}
}

func TestPathPicksTheLexerWhenTheExtensionIsAmbiguous(t *testing.T) {
	styled := highlightCode("FROM alpine\n", trail.CodeSpan{Lang: "", Path: "/work/Dockerfile"})
	if !strings.Contains(styled, escape) {
		t.Fatalf("styled = %q", styled)
	}
}

func TestOversizedCodeIsLeftPlain(t *testing.T) {
	code := strings.Repeat("fn a() {}\n", maxHighlightBytes/5)
	if got := highlightCode(code, trail.CodeSpan{Lang: "rs"}); got != code {
		t.Fatal("oversized code was highlighted")
	}
}

func TestFencedBlocksInMessagesUseTheirOwnLanguage(t *testing.T) {
	text := "Here:\n```rust\nfn main() {}\n```\nDone"
	event := trail.Event{Kind: trail.KindAssistant}
	styled := styleDetail(event, trail.Detail{Text: text})
	if ansi.Strip(styled) != text {
		t.Fatalf("text changed: %q", ansi.Strip(styled))
	}
	var fence string
	for _, line := range strings.Split(styled, "\n") {
		if strings.Contains(line, "main") {
			fence = line
		}
	}
	if sgrBefore(fence, "fn") == sgrBefore(fence, "main") {
		t.Fatalf("keyword and name share a style: %q", fence)
	}
}

func TestToolCodeSpansAreStyledAndTheRestStaysPlain(t *testing.T) {
	text := "Write file_path: /a.rs\ncontent: fn main() {}"
	start := strings.Index(text, "fn main")
	detail := trail.Detail{Text: text, Spans: []trail.CodeSpan{{Start: start, End: len(text), Lang: "rs", Path: "/a.rs", WholeFile: true}}}
	styled := styleDetail(trail.Event{Kind: trail.KindTool}, detail)
	if ansi.Strip(styled) != text || !strings.HasPrefix(styled, "Write file_path: /a.rs\ncontent: ") || !strings.Contains(styled[start:], escape) {
		t.Fatalf("styled = %q", styled)
	}
}

func TestEventsWithNothingToStyleReturnNoStyledText(t *testing.T) {
	for _, kind := range []trail.Kind{trail.KindTool, trail.KindResult, trail.KindUsage} {
		if got := styleDetail(trail.Event{Kind: kind}, trail.Detail{Text: "plain"}); got != "" {
			t.Fatalf("%s got %q", kind, got)
		}
	}
}

func TestMalformedSpansAreIgnoredInsteadOfPanicking(t *testing.T) {
	detail := trail.Detail{Text: "abc", Spans: []trail.CodeSpan{{Start: 2, End: 99, Lang: "rs"}, {Start: 2, End: 1, Lang: "rs"}}}
	if got := styleDetail(trail.Event{Kind: trail.KindTool}, detail); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestStyledDetailIsShownAndStillFilteredByLine(t *testing.T) {
	m := sized(newModel(nil, sampleBatch(), Context{Repo: "/repo"}), 120, 40)
	detail := trail.Detail{Text: "fn alpha() {}\nfn beta() {}\nfn alpha2() {}"}
	m.detailShown, m.detailData = 0, detail
	m.detailStyled = highlightCode(detail.Text, trail.CodeSpan{Lang: "rs"})
	if !strings.Contains(m.detailContent(), escape) {
		t.Fatal("styled text not shown")
	}
	m = press(m, "3", "/", "a", "l", "p", "h", "a", "enter")
	content := ansi.Strip(m.detailContent())
	if strings.Contains(content, "beta") || strings.Count(content, "alpha") != 2 {
		t.Fatalf("content = %q", content)
	}
}

func TestNumberedCodeIsHighlightedBehindItsGutter(t *testing.T) {
	for _, code := range []string{"10\tpackage main\n11\t\n12\tfunc main() {}", "    10→package main\n    11→\n    12→func main() {}"} {
		styled := highlightCode(code, trail.CodeSpan{Lang: "go", Gutter: trail.GutterNumbered})
		if ansi.Strip(styled) != code {
			t.Fatalf("stripped = %q, want %q", ansi.Strip(styled), code)
		}
		if gutter := sgrBefore(styled, "10"); !strings.Contains(gutter, "245") {
			t.Fatalf("gutter style = %q", gutter)
		}
		if keyword := sgrBefore(styled, "package"); !strings.Contains(keyword, "38;") || strings.Contains(keyword, "245") {
			t.Fatalf("keyword style = %q in %q", keyword, styled)
		}
	}
}
