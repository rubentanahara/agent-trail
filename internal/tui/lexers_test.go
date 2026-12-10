package tui

import (
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

func tokenOf(t *testing.T, lang, text, value string) chroma.TokenType {
	t.Helper()
	iterator, err := lexers.Get(lang).Tokenise(nil, text)
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range iterator.Tokens() {
		if token.Value == value {
			return token.Type
		}
	}
	t.Fatalf("no token %q in %q", value, text)
	return chroma.Error
}

func TestOutputLexersColorTheirKeyParts(t *testing.T) {
	cases := []struct {
		lang, text, value string
		want              chroma.TokenType
	}{
		{trail.LangGitLog, "## main...origin/main", "main", chroma.NameTag},
		{trail.LangGitLog, "4df97a3 docs(progress): archive (#501)", "4df97a3", chroma.LiteralNumber},
		{trail.LangGitLog, "4df97a3 docs(progress): archive (#501)", "docs", chroma.Keyword},
		{trail.LangGitLog, "4df97a3 docs(progress): archive (#501)", "(#501)", chroma.LiteralNumber},
		{trail.LangGitLog, " infra/main.bicep | 5 +++--", "+++", chroma.GenericInserted},
		{trail.LangGitLog, "commit 8f9f36b4d5bae3bc4fb1aa274114ef84e1f69135", "commit ", chroma.Keyword},
		{trail.LangTestLog, "Ledger.Api.Tests.dll (net10.0|arm64) passed (699ms)", "passed", chroma.GenericInserted},
		{trail.LangTestLog, "--- FAIL: TestX (0.00s)", "FAIL", chroma.GenericDeleted},
		{trail.LangTestLog, "ok  	pkg	0.3s", "0.3s", chroma.Comment},
		{trail.LangLogs, "2026-12-10T07:39:00Z warn: slow", "2026-12-10T07:39:00Z", chroma.LiteralDate},
		{trail.LangLogs, "fail: Microsoft.Hosting[1] boom", "fail:", chroma.GenericDeleted},
		{trail.LangLogs, "Applying migration '20261208000618_CreateWebUsers'.", "'20261208000618_CreateWebUsers'", chroma.LiteralString},
		{trail.LangPaths, "internal/tui/view.go", "internal/tui/", chroma.Comment},
	}
	for _, c := range cases {
		if got := tokenOf(t, c.lang, c.text, c.value); got != c.want {
			t.Errorf("%s %q: %q is %v, want %v", c.lang, c.text, c.value, got, c.want)
		}
	}
}

func TestOutputLexersNeverEmitErrorTokens(t *testing.T) {
	text := "## main\n?? x\n * \x01 ünïcode ✓ ✗ {}[]()<>|\\\n"
	for _, lang := range []string{trail.LangGitLog, trail.LangTestLog, trail.LangLogs, trail.LangPaths} {
		iterator, err := lexers.Get(lang).Tokenise(nil, text)
		if err != nil {
			t.Fatal(err)
		}
		for _, token := range iterator.Tokens() {
			if token.Type == chroma.Error {
				t.Fatalf("%s: error token %q", lang, token.Value)
			}
		}
	}
}

func TestLogFilesUseTheLogsLexer(t *testing.T) {
	if lexer := lexers.Match("server.log"); lexer == nil || lexer.Config().Name != trail.LangLogs {
		t.Fatalf("lexer = %v", lexer)
	}
}

func TestGrepOutputIsHighlightedBehindPathAndLineGutter(t *testing.T) {
	code := "src/a.go:3:package main\nsrc/a.go:4:func main() {}"
	styled := highlightCode(code, trail.CodeSpan{Lang: "go", Path: "src/a.go", Gutter: trail.GutterGrep})
	if ansi.Strip(styled) != code {
		t.Fatalf("stripped = %q", ansi.Strip(styled))
	}
	if gutter := sgrBefore(styled, "src/a.go:3:"); !strings.Contains(gutter, "245") {
		t.Fatalf("gutter style = %q", gutter)
	}
	if keyword := sgrBefore(styled, "package"); !strings.Contains(keyword, "38;") || strings.Contains(keyword, "245") {
		t.Fatalf("keyword style = %q", keyword)
	}
}
