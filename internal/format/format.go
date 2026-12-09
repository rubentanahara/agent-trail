package format

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"sync"
)

const (
	MaxInput   = 256 << 10
	cacheLimit = 256
	maxMessage = 1000
)

type Output struct{ Stdout, Stderr string }

type Runner func(ctx context.Context, dir, name string, args []string, stdin string) (Output, error)

type Source struct{ Lang, Path, Dir string }

type Result struct {
	Code string
	Tool string
	Hint string
	Err  string
}

type formatter struct {
	tool   string
	args   func(src Source, lang string) []string
	native func(code string) (string, error)
}

var prettier = formatter{tool: "prettier", args: prettierArgs}

var formatters = map[string]formatter{
	"go":   {tool: "gofmt", args: fixed()},
	"rs":   {tool: "rustfmt", args: fixed("--edition", "2021", "--emit", "stdout")},
	"cs":   {tool: "csharpier", args: fixed("format", "--write-stdout", "--log-level", "Error")},
	"py":   {tool: "black", args: fixed("-q", "-")},
	"sh":   {tool: "shfmt", args: fixed()},
	"toml": {tool: "taplo", args: fixed("fmt", "-")},
	"sql":  {tool: "sqlfmt", args: fixed("-")},
	"json": {tool: "json", native: indentJSON},
	"js":   prettier, "jsx": prettier, "ts": prettier, "tsx": prettier,
	"css": prettier, "scss": prettier, "html": prettier, "md": prettier, "yaml": prettier,
}

var aliases = map[string]string{
	"rust": "rs", "typescript": "ts", "javascript": "js", "mjs": "js", "cjs": "js",
	"csharp": "cs", "c#": "cs", "golang": "go", "markdown": "md", "python": "py",
	"shell": "sh", "bash": "sh", "zsh": "sh", "yml": "yaml",
}

func canonical(lang string) string {
	lang = strings.ToLower(lang)
	return cmp.Or(aliases[lang], lang)
}

func fixed(args ...string) func(Source, string) []string {
	return func(Source, string) []string { return args }
}

func prettierArgs(src Source, lang string) []string {
	return []string{"--stdin-filepath", cmp.Or(src.Path, "stdin."+lang)}
}

func indentJSON(code string) (string, error) {
	var out bytes.Buffer
	if err := json.Indent(&out, []byte(strings.TrimSpace(code)), "", "  "); err != nil {
		return "", err
	}
	out.WriteByte('\n')
	return out.String(), nil
}

type Engine struct {
	run   Runner
	found func(name string) bool

	mu    sync.Mutex
	cache map[string]any
}

func New() *Engine {
	return NewWith(NewExec(runTimeout), onPath)
}

func NewWith(run Runner, found func(name string) bool) *Engine {
	return &Engine{run: run, found: found, cache: map[string]any{}}
}

func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func (e *Engine) Format(ctx context.Context, src Source, code string) Result {
	unchanged := Result{Code: code}
	lang := canonical(src.Lang)
	row, known := formatters[lang]
	if !known || code == "" || len(code) > MaxInput {
		return unchanged
	}
	if row.native == nil && !e.found(row.tool) {
		unchanged.Hint = row.tool + " not found on PATH"
		return unchanged
	}
	return remember(e, "format\x00"+cacheKey(lang, src, code), func() Result {
		formatted, err := e.formatWith(ctx, row, lang, src, code)
		if err != nil {
			return Result{Code: code, Tool: row.tool, Err: err.Error()}
		}
		return Result{Code: formatted, Tool: row.tool}
	})
}

func (e *Engine) formatWith(ctx context.Context, row formatter, lang string, src Source, code string) (string, error) {
	if row.native != nil {
		return row.native(code)
	}
	out, err := e.run(ctx, cmp.Or(src.Dir, os.TempDir()), row.tool, row.args(src, lang), code)
	if err != nil {
		return "", failure(out, err)
	}
	if strings.TrimSpace(out.Stdout) == "" {
		return "", failure(out, errEmptyOutput)
	}
	return out.Stdout, nil
}

func cacheKey(lang string, src Source, code string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{lang, src.Path, src.Dir, code}, "\x00")))
	return string(sum[:])
}

func remember[T any](e *Engine, key string, compute func() T) T {
	e.mu.Lock()
	cached, hit := e.cache[key]
	e.mu.Unlock()
	if hit {
		return cached.(T)
	}
	result := compute()
	e.mu.Lock()
	if len(e.cache) >= cacheLimit {
		clear(e.cache)
	}
	e.cache[key] = result
	e.mu.Unlock()
	return result
}
