package format

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type fakeTools struct {
	calls   atomic.Int32
	missing map[string]bool
	reply   func(name string, args []string, stdin string) (Output, error)
}

func (f *fakeTools) engine() *Engine {
	run := func(_ context.Context, _, name string, args []string, stdin string) (Output, error) {
		f.calls.Add(1)
		return f.reply(name, args, stdin)
	}
	return NewWith(run, func(name string) bool { return !f.missing[name] })
}

func upperCase(_ string, _ []string, stdin string) (Output, error) {
	return Output{Stdout: strings.ToUpper(stdin)}, nil
}

func TestUnknownLanguageAndEmptyCodeAreReturnedUntouched(t *testing.T) {
	tools := &fakeTools{reply: upperCase}
	engine := tools.engine()
	for _, c := range []struct{ lang, code string }{{"nosuch", "abc"}, {"rs", ""}, {"", "abc"}} {
		if got := engine.Format(context.Background(), Source{Lang: c.lang}, c.code); got.Code != c.code || got.Tool != "" || got.Hint != "" {
			t.Fatalf("%+v -> %+v", c, got)
		}
	}
	if tools.calls.Load() != 0 {
		t.Fatal("a tool ran for nothing")
	}
}

func TestFormatterOutputReplacesTheCodeAndNamesTheTool(t *testing.T) {
	tools := &fakeTools{reply: upperCase}
	got := tools.engine().Format(context.Background(), Source{Lang: "rs"}, "fn a() {}\n")
	if got.Code != "FN A() {}\n" || got.Tool != "rustfmt" || got.Err != "" {
		t.Fatalf("got %+v", got)
	}
}

func TestLanguageAliasesReachTheSameFormatter(t *testing.T) {
	tools := &fakeTools{reply: upperCase}
	for lang, tool := range map[string]string{"Rust": "rustfmt", "typescript": "prettier", "csharp": "csharpier", "golang": "gofmt", "bash": "shfmt", "python": "black"} {
		if got := tools.engine().Format(context.Background(), Source{Lang: lang}, "x"); got.Tool != tool {
			t.Errorf("%s -> %q, want %q", lang, got.Tool, tool)
		}
	}
}

func TestMissingToolGivesAHintAndKeepsTheCode(t *testing.T) {
	tools := &fakeTools{reply: upperCase, missing: map[string]bool{"prettier": true}}
	got := tools.engine().Format(context.Background(), Source{Lang: "ts"}, "let a = 1")
	if got.Code != "let a = 1" || got.Hint != "prettier not found on PATH" || tools.calls.Load() != 0 {
		t.Fatalf("got %+v calls %d", got, tools.calls.Load())
	}
}

func TestFailedFormatterKeepsTheCodeAndReportsItsMessage(t *testing.T) {
	tools := &fakeTools{reply: func(string, []string, string) (Output, error) {
		return Output{Stderr: "error: unclosed delimiter\nmore"}, errors.New("exit status 1")
	}}
	got := tools.engine().Format(context.Background(), Source{Lang: "rs"}, "fn main({")
	if got.Code != "fn main({" || got.Tool != "rustfmt" || got.Err != "error: unclosed delimiter\nmore" {
		t.Fatalf("got %+v", got)
	}
}

func TestEmptyOutputCountsAsAFailure(t *testing.T) {
	tools := &fakeTools{reply: func(string, []string, string) (Output, error) { return Output{}, nil }}
	got := tools.engine().Format(context.Background(), Source{Lang: "cs"}, "class A{")
	if got.Code != "class A{" {
		t.Fatalf("got %+v", got)
	}
}

func TestSameCodeIsFormattedOnceAndDifferentDirectoriesAreNotShared(t *testing.T) {
	tools := &fakeTools{reply: upperCase}
	engine := tools.engine()
	for range 3 {
		engine.Format(context.Background(), Source{Lang: "rs", Dir: "/a"}, "x")
	}
	engine.Format(context.Background(), Source{Lang: "rs", Dir: "/b"}, "x")
	if tools.calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", tools.calls.Load())
	}
}

func TestPrettierReceivesTheFilePathSoItFindsProjectConfig(t *testing.T) {
	var args []string
	tools := &fakeTools{reply: func(_ string, a []string, stdin string) (Output, error) {
		args = a
		return Output{Stdout: stdin}, nil
	}}
	tools.engine().Format(context.Background(), Source{Lang: "ts", Path: "/work/app/a.ts"}, "x")
	if strings.Join(args, " ") != "--stdin-filepath /work/app/a.ts" {
		t.Fatalf("args = %q", args)
	}
	tools.engine().Format(context.Background(), Source{Lang: "ts"}, "y")
	if strings.Join(args, " ") != "--stdin-filepath stdin.ts" {
		t.Fatalf("args = %q", args)
	}
}

func TestOversizedCodeIsNotSentToATool(t *testing.T) {
	tools := &fakeTools{reply: upperCase}
	code := strings.Repeat("a", MaxInput+1)
	if got := tools.engine().Format(context.Background(), Source{Lang: "rs"}, code); got.Code != code || tools.calls.Load() != 0 {
		t.Fatal("oversized code was formatted")
	}
}

func TestJSONIsIndentedWithoutATool(t *testing.T) {
	tools := &fakeTools{reply: upperCase, missing: map[string]bool{"prettier": true}}
	got := tools.engine().Format(context.Background(), Source{Lang: "json"}, `{"a":[1,2],"b":{}}`)
	want := "{\n  \"a\": [\n    1,\n    2\n  ],\n  \"b\": {}\n}\n"
	if got.Code != want || got.Tool != "json" || got.Hint != "" || tools.calls.Load() != 0 {
		t.Fatalf("got %+v", got)
	}
	if bad := tools.engine().Format(context.Background(), Source{Lang: "json"}, `{"a":`); bad.Code != `{"a":` || bad.Err == "" {
		t.Fatalf("bad = %+v", bad)
	}
}

func TestRealGofmtFormatsAndReportsSyntaxErrors(t *testing.T) {
	if _, err := exec.LookPath("gofmt"); err != nil {
		t.Skip("gofmt not installed")
	}
	engine := New()
	good := engine.Format(context.Background(), Source{Lang: "go"}, "package main\nfunc main(){x:=1;_=x}\n")
	if good.Tool != "gofmt" || !strings.Contains(good.Code, "func main() { x := 1; _ = x }") {
		t.Fatalf("good = %+v", good)
	}
	bad := engine.Format(context.Background(), Source{Lang: "go"}, "package main\nfunc (")
	if bad.Code != "package main\nfunc (" || !strings.Contains(bad.Err, "expected") {
		t.Fatalf("bad = %+v", bad)
	}
}

func TestRealRunnerStopsASlowToolAtTheTimeout(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("sleep not installed")
	}
	started := time.Now()
	_, err := NewExec(50*time.Millisecond)(context.Background(), "", "sleep", []string{"5"}, "")
	if err == nil || time.Since(started) > 3*time.Second {
		t.Fatalf("err = %v after %v", err, time.Since(started))
	}
}

func TestRealRunnerRejectsOutputOverTheCap(t *testing.T) {
	if _, err := exec.LookPath("head"); err != nil {
		t.Skip("head not installed")
	}
	if _, err := NewExec(5*time.Second)(context.Background(), "", "head", []string{"-c", "2000000", "/dev/zero"}, ""); err == nil {
		t.Fatal("output over the cap was accepted")
	}
}
