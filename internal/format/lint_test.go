package format

import (
	"context"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestLineDiagnosticsAreParsedFromEveryLinterStyle(t *testing.T) {
	text := strings.Join([]string{
		"-:2:6: warning: x is referenced but not assigned. [SC2154]",
		"stdin:3 MD022/blanks-around-headings Headings should be surrounded by blank lines",
		"stdin:4:5 error MD009/no-trailing-spaces Trailing spaces",
		"stdin.py:1:8: F401 `os` imported but unused",
		"stdin:1:1: [warning] missing document start \"---\" (document-start)",
		"Found 4 errors.",
		"",
	}, "\n")
	want := []Diagnostic{
		{Line: 2, Col: 6, Message: "warning: x is referenced but not assigned. [SC2154]"},
		{Line: 3, Message: "MD022/blanks-around-headings Headings should be surrounded by blank lines"},
		{Line: 4, Col: 5, Message: "error MD009/no-trailing-spaces Trailing spaces"},
		{Line: 1, Col: 8, Message: "F401 `os` imported but unused"},
		{Line: 1, Col: 1, Message: "[warning] missing document start \"---\" (document-start)"},
	}
	if got := parseLines(Output{Stdout: text}); !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestLinesFromStderrAreParsedToo(t *testing.T) {
	got := parseLines(Output{Stderr: "stdin:7 MD047/single-trailing-newline Files should end with a single newline"})
	if len(got) != 1 || got[0].Line != 7 {
		t.Fatalf("got %+v", got)
	}
}

func TestESLintJSONBecomesDiagnosticsWithTheirRule(t *testing.T) {
	json := `[{"filePath":"/a.ts","messages":[{"ruleId":"no-undef","severity":2,"message":"'x' is not defined.","line":1,"column":5},{"ruleId":null,"severity":2,"message":"Parsing error: Unexpected token","line":3,"column":1}]}]`
	want := []Diagnostic{
		{Line: 1, Col: 5, Message: "'x' is not defined. (no-undef)"},
		{Line: 3, Col: 1, Message: "Parsing error: Unexpected token"},
	}
	if got := parseESLint(Output{Stdout: json}); !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
	for _, text := range []string{"", "not json", `[{"filePath":"/a.ts","messages":[]}]`} {
		if got := parseESLint(Output{Stdout: text}); len(got) != 0 {
			t.Errorf("%q gave %+v", text, got)
		}
	}
}

func TestSyntaxDiagnosticUsesThePositionWhenTheToolPrintsOne(t *testing.T) {
	cases := []struct {
		text string
		want Diagnostic
	}{
		{"<standard input>:2:7: expected ')', found 'EOF'", Diagnostic{Line: 2, Col: 7, Message: "expected ')', found 'EOF'"}},
		{"error: this file contains an unclosed delimiter\n --> <stdin>:1:10", Diagnostic{Message: "error: this file contains an unclosed delimiter"}},
		{"unexpected end of JSON input", Diagnostic{Message: "unexpected end of JSON input"}},
	}
	for _, c := range cases {
		if got := SyntaxDiagnostic(c.text); got != c.want {
			t.Errorf("%q -> %+v", c.text, got)
		}
	}
}

func lintEngine(reply func(name string) (Output, error), missing ...string) (*Engine, *int) {
	calls := new(int)
	run := func(_ context.Context, _, name string, _ []string, _ string) (Output, error) {
		*calls++
		return reply(name)
	}
	return NewWith(run, func(name string) bool { return !slices.Contains(missing, name) }), calls
}

func TestFindingsAreReturnedEvenThoughTheLinterExitsNonZero(t *testing.T) {
	engine, _ := lintEngine(func(string) (Output, error) {
		return Output{Stdout: "-:2:6: warning: oops [SC2154]\n"}, errors.New("exit status 1")
	})
	got := engine.Lint(context.Background(), Source{Lang: "bash"}, "echo $x\n")
	if got.Tool != "shellcheck" || got.Err != "" || len(got.Diagnostics) != 1 || got.Diagnostics[0].Line != 2 {
		t.Fatalf("got %+v", got)
	}
}

func TestACleanFileHasNoDiagnosticsAndNoError(t *testing.T) {
	engine, _ := lintEngine(func(string) (Output, error) { return Output{}, nil })
	got := engine.Lint(context.Background(), Source{Lang: "sh"}, "echo hi\n")
	if got.Tool != "shellcheck" || got.Err != "" || len(got.Diagnostics) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestLinterThatFailsWithoutFindingsReportsItsMessage(t *testing.T) {
	engine, _ := lintEngine(func(string) (Output, error) {
		return Output{Stderr: "Oops! Couldn't find an eslint.config file"}, errors.New("exit status 2")
	})
	got := engine.Lint(context.Background(), Source{Lang: "ts", Path: "/a.ts"}, "x")
	if got.Tool != "eslint" || got.Err != "Oops! Couldn't find an eslint.config file" {
		t.Fatalf("got %+v", got)
	}
}

func TestMissingLinterGivesAHintAndLanguagesWithoutOneAreSkipped(t *testing.T) {
	engine, calls := lintEngine(func(string) (Output, error) { return Output{}, nil }, "ruff")
	if got := engine.Lint(context.Background(), Source{Lang: "py"}, "x"); got.Hint != "ruff not found on PATH" || got.Tool != "" {
		t.Fatalf("got %+v", got)
	}
	for _, lang := range []string{"rs", "go", "cs", "json", "nosuch", ""} {
		if got := engine.Lint(context.Background(), Source{Lang: lang}, "x"); got.Tool != "" || got.Hint != "" {
			t.Errorf("%s -> %+v", lang, got)
		}
	}
	if *calls != 0 {
		t.Fatalf("calls = %d", *calls)
	}
}

func TestLintResultsAreCachedPerCode(t *testing.T) {
	engine, calls := lintEngine(func(string) (Output, error) { return Output{}, nil })
	for range 3 {
		engine.Lint(context.Background(), Source{Lang: "sh"}, "same")
	}
	engine.Lint(context.Background(), Source{Lang: "sh"}, "other")
	if *calls != 2 {
		t.Fatalf("calls = %d", *calls)
	}
}

func TestRealShellcheckFindsAProblem(t *testing.T) {
	if _, err := exec.LookPath("shellcheck"); err != nil {
		t.Skip("shellcheck not installed")
	}
	got := New().Lint(context.Background(), Source{Lang: "sh"}, "#!/bin/sh\nrm $y\n")
	if got.Tool != "shellcheck" || got.Err != "" || len(got.Diagnostics) == 0 || got.Diagnostics[0].Line != 2 {
		t.Fatalf("got %+v", got)
	}
}
