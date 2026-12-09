package format

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Diagnostic struct {
	Line, Col int
	Message   string
}

type LintResult struct {
	Tool        string
	Hint        string
	Err         string
	Diagnostics []Diagnostic
}

type linter struct {
	tool  string
	args  func(src Source, lang string) []string
	parse func(Output) []Diagnostic
}

var eslint = linter{tool: "eslint", args: eslintArgs, parse: parseESLint}

var linters = map[string]linter{
	"sh":   {tool: "shellcheck", args: fixed("-f", "gcc", "-"), parse: parseLines},
	"py":   {tool: "ruff", args: ruffArgs, parse: parseLines},
	"yaml": {tool: "yamllint", args: fixed("-f", "parsable", "-"), parse: parseLines},
	"md":   {tool: "markdownlint", args: fixed("--stdin"), parse: parseLines},
	"js":   eslint, "jsx": eslint, "ts": eslint, "tsx": eslint,
}

func eslintArgs(src Source, lang string) []string {
	return []string{"--stdin", "--stdin-filename", cmp.Or(src.Path, "stdin."+lang), "-f", "json"}
}

func ruffArgs(src Source, lang string) []string {
	return []string{"check", "--stdin-filename", cmp.Or(src.Path, "stdin."+lang), "--output-format", "concise", "-"}
}

func (e *Engine) Lint(ctx context.Context, src Source, code string) LintResult {
	lang := canonical(src.Lang)
	row, known := linters[lang]
	if !known || code == "" || len(code) > MaxInput {
		return LintResult{}
	}
	if !e.found(row.tool) {
		return LintResult{Hint: row.tool + " not found on PATH"}
	}
	return remember(e, "lint\x00"+cacheKey(lang, src, code), func() LintResult {
		out, err := e.run(ctx, cmp.Or(src.Dir, os.TempDir()), row.tool, row.args(src, lang), code)
		found := row.parse(out)
		if err != nil && len(found) == 0 {
			return LintResult{Tool: row.tool, Err: failure(out, err).Error()}
		}
		return LintResult{Tool: row.tool, Diagnostics: found}
	})
}

var diagnosticLine = regexp.MustCompile(`^.*?:(\d+)(?::(\d+))?:?\s+(\S.*)$`)

func parseLines(out Output) []Diagnostic {
	var found []Diagnostic
	for line := range strings.Lines(out.Stdout + "\n" + out.Stderr) {
		if diagnostic, ok := lineDiagnostic(strings.TrimRight(line, "\r\n")); ok {
			found = append(found, diagnostic)
		}
	}
	return found
}

func lineDiagnostic(line string) (Diagnostic, bool) {
	match := diagnosticLine.FindStringSubmatch(line)
	if match == nil {
		return Diagnostic{}, false
	}
	number, _ := strconv.Atoi(match[1])
	column, _ := strconv.Atoi(match[2])
	return Diagnostic{Line: number, Col: column, Message: match[3]}, true
}

func SyntaxDiagnostic(failure string) Diagnostic {
	first, _, _ := strings.Cut(strings.TrimSpace(failure), "\n")
	if diagnostic, ok := lineDiagnostic(first); ok {
		return diagnostic
	}
	return Diagnostic{Message: first}
}

type eslintFile struct {
	Messages []struct {
		RuleID  string `json:"ruleId"`
		Message string `json:"message"`
		Line    int    `json:"line"`
		Column  int    `json:"column"`
	} `json:"messages"`
}

func parseESLint(out Output) []Diagnostic {
	var files []eslintFile
	if json.Unmarshal([]byte(out.Stdout), &files) != nil {
		return nil
	}
	var found []Diagnostic
	for _, file := range files {
		for _, message := range file.Messages {
			text := message.Message
			if message.RuleID != "" {
				text += " (" + message.RuleID + ")"
			}
			found = append(found, Diagnostic{Line: message.Line, Col: message.Column, Message: text})
		}
	}
	return found
}
