package tui

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rubentanahara/agent-trail/internal/format"
	"github.com/rubentanahara/agent-trail/internal/trail"
)

type fakeFormatters struct {
	missing map[string]bool
	fail    bool
	same    bool
	outputs map[string]format.Output
	calls   []string
}

func (f *fakeFormatters) engine() *format.Engine {
	run := func(_ context.Context, _, name string, _ []string, stdin string) (format.Output, error) {
		f.calls = append(f.calls, name)
		if out, scripted := f.outputs[name]; scripted {
			return out, errors.New("exit status 1")
		}
		switch {
		case f.fail:
			return format.Output{Stderr: "syntax error"}, errors.New("exit status 1")
		case f.same:
			return format.Output{Stdout: stdin}, nil
		}
		return format.Output{Stdout: strings.ToUpper(stdin) + "\n"}, nil
	}
	return format.NewWith(run, func(name string) bool { return !f.missing[name] })
}

func toolDetail(text string, spans ...trail.CodeSpan) (trail.Event, trail.Detail) {
	return trail.Event{Kind: trail.KindTool}, trail.Detail{Text: text, Spans: spans}
}

func spanOver(text, part string, whole bool) trail.CodeSpan {
	start := strings.Index(text, part)
	return trail.CodeSpan{Start: start, End: start + len(part), Lang: "rs", WholeFile: whole}
}

func TestWholeFileSpansAreFormattedAndLaterTextShiftsWithThem(t *testing.T) {
	text := "Write content: ab\nEdit new: cd\nWrite content: ef"
	event, detail := toolDetail(text, spanOver(text, "ab", true), spanOver(text, "cd", false), spanOver(text, "ef", true))
	fake := &fakeFormatters{}
	got := analyze(fake.engine(), event, detail, "/work")
	want := "Write content: AB\n\nEdit new: cd\nWrite content: EF\n"
	if got.text != want || ansi.Strip(got.styled) != want || !slices.Equal(got.tools, []string{"rustfmt"}) || len(fake.calls) != 2 {
		t.Fatalf("got %+v calls %v", got, fake.calls)
	}
}

func TestFragmentsAreNeverFormatted(t *testing.T) {
	text := "Edit old: ab\nnew: cd"
	event, detail := toolDetail(text, spanOver(text, "ab", false), spanOver(text, "cd", false))
	fake := &fakeFormatters{}
	if got := analyze(fake.engine(), event, detail, "/work"); got.formatted() || len(fake.calls) != 0 {
		t.Fatalf("got %+v calls %v", got, fake.calls)
	}
}

func TestFencedBlocksInMessagesAreFormattedAndProseIsKept(t *testing.T) {
	text := "Try this:\n```rust\nfn a(){}\n```\nthen run it"
	fake := &fakeFormatters{}
	got := analyze(fake.engine(), trail.Event{Kind: trail.KindAssistant}, trail.Detail{Text: text}, "/work")
	want := "Try this:\n```rust\nFN A(){}\n\n```\nthen run it"
	if got.text != want || ansi.Strip(got.styled) != want || !slices.Equal(got.tools, []string{"rustfmt"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestMissingToolGivesOneHintPerToolAndChangesNothing(t *testing.T) {
	text := "```ts\na\n```\n```typescript\nb\n```\n"
	fake := &fakeFormatters{missing: map[string]bool{"prettier": true}}
	got := analyze(fake.engine(), trail.Event{Kind: trail.KindAssistant}, trail.Detail{Text: text}, "/work")
	if got.formatted() || !slices.Equal(got.hints, []string{"prettier not found on PATH"}) {
		t.Fatalf("got %+v", got)
	}
}

func TestFailedAndUnchangedFormattingShowNothing(t *testing.T) {
	text := "```rust\nfn a() {}\n```\n"
	for name, fake := range map[string]*fakeFormatters{"failed": {fail: true}, "unchanged": {same: true}} {
		got := analyze(fake.engine(), trail.Event{Kind: trail.KindAssistant}, trail.Detail{Text: text}, "/work")
		if got.formatted() || len(got.hints) != 0 {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestNoEngineMeansNoAnalysisCommand(t *testing.T) {
	if cmd := analyzeDetail(nil, 0, trail.Event{}, trail.Detail{Text: "x"}, "/work"); cmd != nil {
		t.Fatal("a command was built without an engine")
	}
}

func settleAnalysis(m model, cmd tea.Cmd) model {
	if cmd == nil {
		return m
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, inner := range msg {
			m = settleAnalysis(m, inner)
		}
	case analysisMsg:
		updated, _ := m.Update(msg)
		m = updated.(model)
	}
	return m
}

func modelWithDetail(t *testing.T, fake *fakeFormatters, text string) model {
	t.Helper()
	m := sized(newModel(nil, sampleBatch(), Context{Repo: "/repo"}), 140, 40)
	m.engine = fake.engine()
	m.detailRequested = 0
	updated, cmd := m.Update(detailMsg{index: 0, source: m.events[0].Source, detail: trail.Detail{Text: text}})
	return settleAnalysis(updated.(model), cmd)
}

func TestFormattedCodeReplacesTheOriginalAndFTogglesBack(t *testing.T) {
	m := modelWithDetail(t, &fakeFormatters{}, "```rust\nfn a(){}\n```")
	if content := detailText(m); !strings.Contains(content, "FN A(){}") || strings.Contains(content, "fn a(){}") {
		t.Fatalf("content = %q", content)
	}
	if title := ansi.Strip(m.detailTitle()); !strings.Contains(title, "formatted · rustfmt") {
		t.Fatalf("title = %q", title)
	}
	m = press(m, "F")
	if content := detailText(m); !strings.Contains(content, "fn a(){}") || strings.Contains(content, "FN A") {
		t.Fatalf("original not shown: %q", content)
	}
	if title := ansi.Strip(m.detailTitle()); !strings.Contains(title, "original") {
		t.Fatalf("title = %q", title)
	}
	if content := detailText(press(m, "F")); !strings.Contains(content, "FN A(){}") {
		t.Fatalf("formatted not back: %q", content)
	}
}

func TestMissingToolHintShowsUnderTheHeader(t *testing.T) {
	m := modelWithDetail(t, &fakeFormatters{missing: map[string]bool{"rustfmt": true}}, "```rust\nfn a(){}\n```")
	content := detailText(m)
	if !strings.Contains(content, "rustfmt not found on PATH") || !strings.Contains(content, "fn a(){}") {
		t.Fatalf("content = %q", content)
	}
	if strings.Contains(ansi.Strip(m.detailTitle()), "formatted") {
		t.Fatal("title claims formatting")
	}
}

func TestAnAnalysisForAnotherEventIsDropped(t *testing.T) {
	m := modelWithDetail(t, &fakeFormatters{}, "```rust\nfn a(){}\n```")
	other := m.events[0].Source
	other.Offset++
	updated, _ := m.Update(analysisMsg{index: 0, source: other, analysis: analysis{styled: "intruder", text: "intruder"}})
	if content := detailText(updated.(model)); strings.Contains(content, "intruder") {
		t.Fatalf("content = %q", content)
	}
}

func TestFormattedLinesAreStillFilteredByTheDetailSearch(t *testing.T) {
	m := modelWithDetail(t, &fakeFormatters{}, "```rust\nfn a(){}\nfn b(){}\n```")
	m = press(m, "3", "/", "B", "enter")
	content := detailText(m)
	if !strings.Contains(content, "FN B(){}") || strings.Contains(content, "FN A") {
		t.Fatalf("content = %q", content)
	}
}

func TestFormattingIsOffWithoutTheFlag(t *testing.T) {
	m := sized(newModel(nil, sampleBatch(), Context{Repo: "/repo"}), 140, 40)
	if m.engine != nil {
		t.Fatal("engine built while formatting is off")
	}
	on := newModel(nil, sampleBatch(), Context{Repo: "/repo", Format: true})
	if on.engine == nil {
		t.Fatal("no engine with --format")
	}
}

func modelWithTool(t *testing.T, fake *fakeFormatters, text string, spans ...trail.CodeSpan) model {
	t.Helper()
	m := sized(newModel(nil, sampleBatch(), Context{Repo: "/repo"}), 140, 40)
	m.engine = fake.engine()
	m.events[0].Kind = trail.KindTool
	m.detailRequested = 0
	updated, cmd := m.Update(detailMsg{index: 0, source: m.events[0].Source, detail: trail.Detail{Text: text, Spans: spans}})
	return settleAnalysis(updated.(model), cmd)
}

func shellWrite() (string, trail.CodeSpan) {
	text := "Write content: echo $x"
	start := strings.Index(text, "echo")
	return text, trail.CodeSpan{Start: start, End: len(text), Lang: "sh", WholeFile: true}
}

func TestWholeFileLintShowsItsFindingsUnderTheCode(t *testing.T) {
	text, span := shellWrite()
	fake := &fakeFormatters{outputs: map[string]format.Output{"shellcheck": {Stdout: "-:1:6: warning: x is referenced but not assigned. [SC2154]\n"}}}
	content := detailText(modelWithTool(t, fake, text, span))
	for _, want := range []string{"lint · shellcheck", "1:6", "warning: x is referenced but not assigned. [SC2154]", "ECHO $X"} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q in %q", want, content)
		}
	}
}

func TestACleanWholeFileSaysSo(t *testing.T) {
	text, span := shellWrite()
	content := detailText(modelWithTool(t, &fakeFormatters{same: true}, text, span))
	if !strings.Contains(content, "lint · shellcheck") || !strings.Contains(content, "no issues") {
		t.Fatalf("content = %q", content)
	}
}

func TestFragmentsAreNotLinted(t *testing.T) {
	text, span := shellWrite()
	span.WholeFile = false
	fake := &fakeFormatters{}
	if content := detailText(modelWithTool(t, fake, text, span)); strings.Contains(content, "lint ·") || len(fake.calls) != 0 {
		t.Fatalf("content = %q calls = %v", content, fake.calls)
	}
}

func TestAWholeFileThatCannotBeFormattedShowsTheToolsMessage(t *testing.T) {
	text := "Write content: fn main({"
	span := trail.CodeSpan{Start: strings.Index(text, "fn"), End: len(text), Lang: "rs", WholeFile: true}
	content := detailText(modelWithTool(t, &fakeFormatters{fail: true}, text, span))
	if !strings.Contains(content, "format error · rustfmt") || !strings.Contains(content, "syntax error") {
		t.Fatalf("content = %q", content)
	}
}

func TestMissingLinterGivesAHintAndNoBlock(t *testing.T) {
	text, span := shellWrite()
	fake := &fakeFormatters{missing: map[string]bool{"shellcheck": true}}
	content := detailText(modelWithTool(t, fake, text, span))
	if !strings.Contains(content, "shellcheck not found on PATH") || strings.Contains(content, "lint ·") {
		t.Fatalf("content = %q", content)
	}
}

func TestLintFindingsAreFilteredByTheDetailSearchLikeTheCode(t *testing.T) {
	text, span := shellWrite()
	fake := &fakeFormatters{outputs: map[string]format.Output{"shellcheck": {Stdout: "-:1:6: warning: unassigned [SC2154]\n"}}}
	m := press(modelWithTool(t, fake, text, span), "3", "/", "s", "c", "2", "1", "5", "4", "enter")
	content := detailText(m)
	if !strings.Contains(content, "SC2154") || strings.Contains(content, "ECHO") {
		t.Fatalf("content = %q", content)
	}
}
