package trail

import (
	"slices"
	"testing"
	"time"

	"github.com/rubentanahara/agent-trail/internal/pricing"
)

func claudeToolUse(name, input string) string {
	return `{"type":"assistant","sessionId":"s","cwd":"` + testRepo + `","timestamp":"` + stampNow + `","message":{"content":[{"type":"tool_use","name":"` + name + `","input":` + input + `}]}}`
}

func toolDetailOf(t *testing.T, f fixture) Detail {
	t.Helper()
	for _, event := range New(f.home, testRepo, pricing.Table{}).Start(time.Time{}).Events {
		if event.Kind != KindTool {
			continue
		}
		detail, err := LoadDetail(event)
		if err != nil {
			t.Fatal(err)
		}
		return detail
	}
	t.Fatal("no tool event")
	return Detail{}
}

func spanTexts(detail Detail) []string {
	var texts []string
	for _, span := range detail.Spans {
		texts = append(texts, detail.Text[span.Start:span.End])
	}
	return texts
}

func TestWriteContentIsAWholeFileSpanLabelledByTheFileExtension(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("Write", `{"file_path":"/work/app/main.rs","content":"fn main() {\n}\n"}`))
	detail := toolDetailOf(t, f)
	want := []CodeSpan{{Start: 44, End: 58, Lang: "rs", Path: "/work/app/main.rs", WholeFile: true}}
	if !slices.Equal(detail.Spans, want) || !slices.Equal(spanTexts(detail), []string{"fn main() {\n}\n"}) {
		t.Fatalf("spans = %+v texts = %q text = %q", detail.Spans, spanTexts(detail), detail.Text)
	}
}

func TestEditStringsAreFragmentSpans(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("Edit", `{"file_path":"/work/app/a.ts","old_string":"let a = 1","new_string":"const a = 1"}`))
	detail := toolDetailOf(t, f)
	if !slices.Equal(spanTexts(detail), []string{"let a = 1", "const a = 1"}) {
		t.Fatalf("texts = %q", spanTexts(detail))
	}
	for _, span := range detail.Spans {
		if span.WholeFile || span.Lang != "ts" {
			t.Fatalf("span = %+v", span)
		}
	}
}

func TestBashCommandIsABashSpanWithoutAPath(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("Bash", `{"command":"ls -la","description":"list"}`))
	detail := toolDetailOf(t, f)
	want := []CodeSpan{{Start: 14, End: 20, Lang: "bash"}}
	if !slices.Equal(detail.Spans, want) || !slices.Equal(spanTexts(detail), []string{"ls -la"}) {
		t.Fatalf("spans = %+v text = %q", detail.Spans, detail.Text)
	}
}

func TestCodeWithoutAKnownLanguageGetsNoSpan(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("Edit", `{"new_string":"x","old_string":"y"}`))
	if detail := toolDetailOf(t, f); detail.Spans != nil {
		t.Fatalf("spans = %+v", detail.Spans)
	}
}

func TestNonStringArgumentsGetNoSpan(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("MultiEdit", `{"file_path":"/work/app/a.go","edits":[{"old_string":"a","new_string":"b"}]}`))
	if detail := toolDetailOf(t, f); detail.Spans != nil {
		t.Fatalf("spans = %+v", detail.Spans)
	}
}

func TestCopilotCreateAndEditArgumentsGetSpans(t *testing.T) {
	f := newFixture(t)
	f.write(".copilot/session-state/s1/workspace.yaml", "cwd: "+testRepo)
	f.write(".copilot/session-state/s1/events.jsonl",
		`{"type":"tool.execution_start","timestamp":"`+stampNow+`","data":{"toolName":"create","arguments":{"path":"/work/app/x.json","file_text":"{}"}}}`,
		`{"type":"tool.execution_start","timestamp":"`+stampLater+`","data":{"toolName":"edit","arguments":{"path":"/work/app/x.cs","old_str":"int a;","new_str":"long a;"}}}`)
	var texts [][]string
	var whole []bool
	for _, event := range New(f.home, testRepo, pricing.Table{}).Start(time.Time{}).Events {
		detail, err := LoadDetail(event)
		if err != nil {
			t.Fatal(err)
		}
		texts = append(texts, spanTexts(detail))
		for _, span := range detail.Spans {
			whole = append(whole, span.WholeFile)
		}
	}
	if len(texts) != 2 || !slices.Equal(texts[0], []string{"{}"}) || !slices.Equal(texts[1], []string{"int a;", "long a;"}) || !slices.Equal(whole, []bool{true, false, false}) {
		t.Fatalf("texts = %q whole = %v", texts, whole)
	}
}

func TestCodexExecCommandIsABashSpan(t *testing.T) {
	f := newFixture(t)
	f.write(codexDir+"rollout-x-00000000-0000-0000-0000-000000000001.jsonl", codexMeta(testRepo),
		`{"timestamp":"`+stampNow+`","type":"event_msg","payload":{"type":"item_completed","item":{"type":"CommandExecution","command":["zsh","-lc","ls -la"],"status":"completed","exit_code":0}}}`)
	detail := toolDetailOf(t, f)
	if !slices.Equal(spanTexts(detail), []string{"ls -la"}) || detail.Spans[0].Lang != "bash" {
		t.Fatalf("spans = %+v text = %q", detail.Spans, detail.Text)
	}
}

func TestStoreEventsDoNotKeepTheirSpans(t *testing.T) {
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("Write", `{"file_path":"/work/app/main.rs","content":"x"}`))
	for _, event := range New(f.home, testRepo, pricing.Table{}).Start(time.Time{}).Events {
		if event.code != nil {
			t.Fatalf("event kept spans: %+v", event.code)
		}
	}
}

func TestToolWithADescriptionIsSummarizedByIt(t *testing.T) {
	assertToolSummary(t, `{"command":"ls -la","description":"list files"}`, "Bash list files")
}

func TestToolWithoutADescriptionIsSummarizedByItsArguments(t *testing.T) {
	assertToolSummary(t, `{"command":"ls -la"}`, "Bash command: ls -la")
}

func assertToolSummary(t *testing.T, input, want string) {
	t.Helper()
	f := newFixture(t)
	f.write(claudeDir+"a.jsonl", claudeToolUse("Bash", input))
	for _, event := range New(f.home, testRepo, pricing.Table{}).Start(time.Time{}).Events {
		if event.Kind != KindTool {
			continue
		}
		if event.Summary != want {
			t.Fatalf("summary = %q, want %q", event.Summary, want)
		}
		return
	}
	t.Fatal("no tool event")
}
