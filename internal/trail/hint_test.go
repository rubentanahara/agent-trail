package trail

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rubentanahara/agent-trail/internal/pricing"
)

func TestCommandHintFindsTheProducerOfTheOutput(t *testing.T) {
	cases := []struct {
		command string
		want    contentHint
	}{
		{"cat src/Auth/AuthRegistration.cs", contentHint{Lang: "cs", Path: "src/Auth/AuthRegistration.cs"}},
		{"cat a/One.cs b/Two.cs", contentHint{Lang: "cs", Path: "b/Two.cs"}},
		{"cat -n main.go", contentHint{Lang: "go", Path: "main.go", Gutter: GutterNumbered}},
		{"sed -n 60,120p tools/apex/dev.ts", contentHint{Lang: "ts", Path: "tools/apex/dev.ts"}},
		{"sed -n '1,47p' Migrations/CreateWebUsers.cs", contentHint{Lang: "cs", Path: "Migrations/CreateWebUsers.cs"}},
		{"head -n 40 README.md 2>/dev/null", contentHint{Lang: "md", Path: "README.md"}},
		{"cd /work && cat main.go | head -50", contentHint{Lang: "go", Path: "main.go"}},
		{`GH_TOKEN=$(gh auth token --user x) cat x.py`, contentHint{Lang: "py", Path: "x.py"}},
		{"cat a.go b.ts", contentHint{}},
		{"./apex show BE-ACCESS-3", contentHint{}},
		{"./apex help dev; cat dev.ts", contentHint{Lang: "ts", Path: "dev.ts", Weak: true}},
		{"cat main.go | node -e 'x'", contentHint{}},
		{"cat > probe.sh <<'EOF'\necho hi\nEOF", contentHint{}},
		{"cat build.output", contentHint{Lang: "output", Path: "build.output"}},
		{"grep -n -i 'bootstrap' infra/main.bicep .github/workflows/deploy.yml", contentHint{Gutter: GutterGrep}},
		{"grep -n Auth src/Program.cs", contentHint{Lang: "cs", Path: "src/Program.cs", Gutter: GutterGrep}},
		{"git grep -nE 'BE-ACCESS-3' -- tests/backend | head -20", contentHint{Gutter: GutterGrep}},
		{"rg -l TODO", contentHint{Lang: LangPaths}},
		{"git status -sb && git log --oneline -8", contentHint{Lang: LangGitLog}},
		{"git show --stat 8f9f36b | head -50", contentHint{Lang: LangGitLog}},
		{"git -C ../repo diff main", contentHint{Lang: langDiff}},
		{"git show 8f9f36b", contentHint{Lang: langDiff}},
		{"./apex test-story BE-ACCESS-3 2>&1 | tail -60", contentHint{Lang: LangTestLog}},
		{"npm run test:unit", contentHint{Lang: LangTestLog}},
		{"go test ./...", contentHint{Lang: LangTestLog}},
		{"ls -la src/", contentHint{Lang: LangPaths}},
		{"git log --oneline -3; echo '---'; git status -sb", contentHint{Lang: LangGitLog}},
		{"grep -n x a.ts | sed -n 1,30p", contentHint{Lang: "ts", Path: "a.ts", Gutter: GutterGrep}},
		{"sed -n 1,35p a.ts; sed -n 140,190p a.ts; grep -n show b.ts | head -40", contentHint{Lang: "ts"}},
		{"node --test scripts/agent/*.test.ts", contentHint{Lang: LangTestLog}},
		{"node -e 'x'", contentHint{}},
		{"node --test f.test.ts 2>&1 | grep -E '^not ok|^ℹ (pass|fail)' | head -20", contentHint{Lang: LangTestLog}},
		{`cat "$(git rev-parse --show-toplevel)/a.go" | head`, contentHint{}},
		{"go test ./... &>/dev/null; cat a.go 2>&1", contentHint{Lang: "go", Path: "a.go", Weak: true}},
		{"git status --short; git add x && git commit -q -m 'feat: x; y' && git log --oneline -1", contentHint{Lang: LangGitLog}},
		{"make check 2>&1 | tail -1", contentHint{Lang: LangTestLog}},
		{"cat a.go & cat b.ts", contentHint{Lang: "ts", Path: "b.ts", Weak: true}},
	}
	for _, c := range cases {
		if got := commandHint(c.command); got != c.want {
			t.Errorf("commandHint(%q) = %+v, want %+v", c.command, got, c.want)
		}
	}
}

func TestToolHintReadsNumberedFilesAndAgentMarkdown(t *testing.T) {
	cases := []struct {
		name, input string
		want        contentHint
	}{
		{"Read", `{"file_path":"/w/view.go"}`, contentHint{Lang: "go", Path: "/w/view.go", Gutter: GutterNumbered}},
		{"Bash", `{"command":"cat x.rs","description":"show"}`, contentHint{Lang: "rs", Path: "x.rs"}},
		{"Agent", `{"prompt":"go"}`, contentHint{Lang: langMarkdown}},
		{"Edit", `{"file_path":"/w/view.go"}`, contentHint{}},
	}
	for _, c := range cases {
		if got := toolHint(c.name, json.RawMessage(c.input)); got != c.want {
			t.Errorf("toolHint(%s) = %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestResultSpansSniffTheOutputTypeWithoutAHint(t *testing.T) {
	cases := map[string]string{
		`{"owns":["src/"],"kind":"tdd"}`:                                                   langJSON,
		"commit 8f9f36b\n\ndiff --git a/x b/x\n@@ -1 +1 @@":                                langDiff,
		"## main...origin/main\n4df97a3 docs: archive (#501)\n68869cd fix: hold QA (#500)": LangGitLog,
		"x.dll passed (557ms)\ny.dll passed (6s 086ms)":                                    LangTestLog,
		"info: started\nwarn: slow\nfail: boom\nApplying migration":                        LangLogs,
		"# Title\n\ntext\n## Section":                                                      langMarkdown,
		"OK   build":                                                                       "",
		"ℹ tests 5\nℹ pass 5\nℹ fail 0":                                                    LangTestLog,
		"OK hooks\nOK agents\nCHECK PASSED: hooks":                                         LangTestLog,
		" M PROGRESS.md\n M backlog/state.json\n?? x.md":                                   LangGitLog,
		"As an Admin, I want roles":                                                        "",
		"FAILED {\"a\":1}":                                                                 "",
		"cat: build.output: No such file":                                                  "",
	}
	for text, want := range cases {
		spans := resultSpans(contentHint{}, text)
		got := ""
		if len(spans) == 1 {
			got = spans[0].Lang
		}
		if got != want {
			t.Errorf("resultSpans(%q) lang = %q, want %q", text, got, want)
		}
	}
}

func TestOpaqueFileHintsFallBackToSniffing(t *testing.T) {
	spans := resultSpans(contentHint{Lang: "output", Path: "task.output"}, "a.dll passed (1s)\nb.dll failed (2s)")
	if len(spans) != 1 || spans[0].Lang != LangTestLog {
		t.Fatalf("spans = %+v", spans)
	}
}

func TestGrepOutputIsOneSpanPerFileInItsLanguage(t *testing.T) {
	text := "src/a.go:3:func A() {}\nsrc/a.go:9:func B() {}\nsrc/b.ts:1:export const c = 1\n\ninfra/main.bicep\n9:param x string = ''\n"
	spans := resultSpans(contentHint{Gutter: GutterGrep}, text)
	want := []string{"go:src/a.go:3:func A() {}\nsrc/a.go:9:func B() {}", "ts:src/b.ts:1:export const c = 1", "bicep:9:param x string = ''"}
	var got []string
	for _, span := range spans {
		got = append(got, span.Lang+":"+text[span.Start:span.End])
		if span.Gutter != GutterGrep {
			t.Fatalf("gutter = %q", span.Gutter)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("spans = %q", got)
	}
}

func TestGrepOutputIsSniffedWhenTheCommandIsUnknown(t *testing.T) {
	spans := resultSpans(contentHint{}, "src/a.go:3:x\nsrc/a.go:4:y\nsrc/a.go:5:z")
	if len(spans) != 1 || spans[0].Lang != "go" {
		t.Fatalf("spans = %+v", spans)
	}
}

func claudeToolCall(id, name, input string) string {
	return `{"type":"assistant","sessionId":"s","cwd":"` + testRepo + `","timestamp":"` + stampNow + `","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"` + name + `","input":` + input + `}]}}`
}

func claudeToolOutput(id, content string) string {
	quoted, _ := json.Marshal(content)
	return `{"type":"user","sessionId":"s","cwd":"` + testRepo + `","timestamp":"` + stampNow + `","message":{"content":[{"type":"tool_result","tool_use_id":"` + id + `","content":` + string(quoted) + `}]}}`
}

func resultDetailOf(t *testing.T, f fixture) Detail {
	t.Helper()
	for _, event := range New(f.home, testRepo, pricing.Table{}).Start(time.Time{}).Events {
		if event.Kind != KindResult {
			continue
		}
		detail, err := LoadDetail(event)
		if err != nil {
			t.Fatal(err)
		}
		return detail
	}
	t.Fatal("no result event")
	return Detail{}
}

func TestReadResultIsANumberedSpanInTheFilesLanguage(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", strings.Join([]string{
		claudeToolCall("t1", "Read", `{"file_path":"/w/main.go"}`),
		claudeToolOutput("t1", "1\tpackage main\n2\t\n3\tfunc main() {}"),
	}, "\n")+"\n")
	detail := resultDetailOf(t, f)
	want := []CodeSpan{{Start: 0, End: len(detail.Text), Lang: "go", Path: "/w/main.go", Gutter: GutterNumbered}}
	if !slices.Equal(detail.Spans, want) {
		t.Fatalf("spans = %+v", detail.Spans)
	}
}

func TestResultOfAnUnknownCommandHasNoSpan(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", strings.Join([]string{
		claudeToolCall("t1", "Bash", `{"command":"./apex show X"}`),
		claudeToolOutput("t1", "As an Admin, I want roles"),
	}, "\n")+"\n")
	if detail := resultDetailOf(t, f); detail.Spans != nil {
		t.Fatalf("spans = %+v", detail.Spans)
	}
}

func TestShellSegmentsRespectQuotesAndSubshells(t *testing.T) {
	got := shellSegments(`grep -E 'a|b;c' x | head; echo "d && e" && f $(g | h) || i`)
	want := [][]string{{"grep -E 'a|b;c' x ", " head"}, {` echo "d && e" `}, {" f $(g | h) "}, {" i"}}
	if len(got) != len(want) {
		t.Fatalf("segments = %q", got)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("segment %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWeakHintsLetSniffingWinAndFillInWhenItFails(t *testing.T) {
	weak := contentHint{Lang: "ts", Path: "dev.ts", Weak: true}
	if spans := resultSpans(weak, `{"a":1}`); len(spans) != 1 || spans[0].Lang != langJSON {
		t.Fatalf("sniffed spans = %+v", spans)
	}
	if spans := resultSpans(weak, "export const a = 1"); len(spans) != 1 || spans[0].Lang != "ts" {
		t.Fatalf("weak spans = %+v", spans)
	}
}

func TestCopilotViewResultIsColoredByThePathOfItsStart(t *testing.T) {
	f := newFixture(t)
	f.write(".copilot/session-state/s1/workspace.yaml", "cwd: "+testRepo)
	f.write(".copilot/session-state/s1/events.jsonl",
		`{"type":"tool.execution_start","timestamp":"`+stampNow+`","data":{"toolCallId":"c1","toolName":"view","arguments":{"path":"/w/harness.zsh"}}}`,
		`{"type":"tool.execution_complete","timestamp":"`+stampNow+`","data":{"toolCallId":"c1","success":true,"result":{"content":"harness() {\n  mkdir -p x\n}"}}}`)
	detail := resultDetailOf(t, f)
	if len(detail.Spans) != 1 || detail.Spans[0].Lang != "zsh" || detail.Spans[0].Path != "/w/harness.zsh" {
		t.Fatalf("spans = %+v text = %q", detail.Spans, detail.Text)
	}
}

func TestCopilotGrepContentResultIsGroupedByFile(t *testing.T) {
	f := newFixture(t)
	f.write(".copilot/session-state/s1/workspace.yaml", "cwd: "+testRepo)
	f.write(".copilot/session-state/s1/events.jsonl",
		`{"type":"tool.execution_start","timestamp":"`+stampNow+`","data":{"toolCallId":"c1","toolName":"grep","arguments":{"pattern":"x","output_mode":"content","-n":true}}}`,
		`{"type":"tool.execution_complete","timestamp":"`+stampNow+`","data":{"toolCallId":"c1","success":true,"result":{"content":"src/A.cs:6:    var x = 1;"}}}`)
	detail := resultDetailOf(t, f)
	if len(detail.Spans) != 1 || detail.Spans[0].Lang != "cs" || detail.Spans[0].Gutter != GutterGrep {
		t.Fatalf("spans = %+v text = %q", detail.Spans, detail.Text)
	}
}

func TestCodexCommandOutputIsColoredByItsCommand(t *testing.T) {
	f := newFixture(t)
	f.write(codexDir+"rollout-x-00000000-0000-0000-0000-000000000001.jsonl", codexMeta(testRepo),
		`{"timestamp":"`+stampNow+`","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","command":["zsh","-lc","sed -n 1,3p main.go"],"aggregated_output":"package main\n","status":"completed","exit_code":0}}}`)
	detail := resultDetailOf(t, f)
	if len(detail.Spans) != 1 || detail.Spans[0].Lang != "go" {
		t.Fatalf("spans = %+v text = %q", detail.Spans, detail.Text)
	}
}

func TestFailedCodexCommandOutputStaysPlain(t *testing.T) {
	f := newFixture(t)
	f.write(codexDir+"rollout-x-00000000-0000-0000-0000-000000000001.jsonl", codexMeta(testRepo),
		`{"timestamp":"`+stampNow+`","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","command":["zsh","-lc","cat main.go"],"aggregated_output":"cat: main.go: No such file","status":"completed","exit_code":1}}}`)
	if detail := resultDetailOf(t, f); detail.Spans != nil {
		t.Fatalf("spans = %+v", detail.Spans)
	}
}

func TestClaudeGrepAndGlobToolHints(t *testing.T) {
	cases := []struct {
		name, input string
		want        contentHint
	}{
		{"Grep", `{"pattern":"x","output_mode":"content","-n":true}`, contentHint{Gutter: GutterGrep}},
		{"Grep", `{"pattern":"x"}`, contentHint{Lang: LangPaths}},
		{"Glob", `{"pattern":"**/*.go"}`, contentHint{Lang: LangPaths}},
		{"view", `{"path":"/w/a.ts"}`, contentHint{Lang: "ts", Path: "/w/a.ts"}},
	}
	for _, c := range cases {
		if got := toolHint(c.name, json.RawMessage(c.input)); got != c.want {
			t.Errorf("toolHint(%s, %s) = %+v, want %+v", c.name, c.input, got, c.want)
		}
	}
}
