package tui

import (
	"context"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rubentanahara/agent-trail/internal/format"
	"github.com/rubentanahara/agent-trail/internal/trail"
)

type analysisMsg struct {
	index    int
	source   trail.Source
	analysis analysis
}

type analysis struct {
	text   string
	styled string
	tools  []string
	hints  []string
	lint   []lintBlock
}

type lintBlock struct {
	label       string
	note        string
	diagnostics []format.Diagnostic
}

func (a analysis) formatted() bool { return a.styled != "" }

func analyzeDetail(engine *format.Engine, index int, event trail.Event, detail trail.Detail, dir string) tea.Cmd {
	if engine == nil || detail.Text == "" {
		return nil
	}
	return func() tea.Msg {
		return analysisMsg{index: index, source: event.Source, analysis: analyze(engine, event, detail, dir)}
	}
}

func analyze(engine *format.Engine, event trail.Event, detail trail.Detail, dir string) analysis {
	run := &formatRun{engine: engine, dir: dir}
	text, spans := detail.Text, detail.Spans
	if markdownKinds[event.Kind] {
		text = format.ReplaceFences(text, run.fence)
		spans = markdownSpans(text)
	} else {
		text, spans = run.wholeFiles(text, spans)
	}
	result := analysis{hints: run.hints, lint: run.blocks}
	if len(run.changed) > 0 {
		result.text, result.styled, result.tools = text, styleSpans(text, spans), run.changed
	}
	return result
}

type formatRun struct {
	engine  *format.Engine
	dir     string
	hints   []string
	changed []string
	blocks  []lintBlock
}

func (r *formatRun) fence(lang, body string) string {
	return r.format(format.Source{Lang: lang}, body).Code
}

func (r *formatRun) wholeFiles(text string, spans []trail.CodeSpan) (string, []trail.CodeSpan) {
	var out strings.Builder
	var moved []trail.CodeSpan
	at := 0
	for _, span := range spans {
		if !usable(span, at, len(text)) {
			continue
		}
		out.WriteString(text[at:span.Start])
		body := text[span.Start:span.End]
		if span.WholeFile {
			body = r.wholeFile(format.Source{Lang: span.Lang, Path: span.Path}, body)
		}
		at = span.End
		span.Start = out.Len()
		out.WriteString(body)
		span.End = out.Len()
		moved = append(moved, span)
	}
	out.WriteString(text[at:])
	return out.String(), moved
}

func (r *formatRun) wholeFile(src format.Source, code string) string {
	formatted := r.format(src, code)
	if formatted.Err != "" {
		r.blocks = append(r.blocks, lintBlock{label: "format error · " + formatted.Tool, diagnostics: []format.Diagnostic{format.SyntaxDiagnostic(formatted.Err)}})
	}
	r.lint(src, code)
	return formatted.Code
}

func (r *formatRun) format(src format.Source, code string) format.Result {
	src.Dir = r.dir
	result := r.engine.Format(context.Background(), src, code)
	r.addHint(result.Hint)
	if result.Err == "" && result.Code != code && !slices.Contains(r.changed, result.Tool) {
		r.changed = append(r.changed, result.Tool)
	}
	return result
}

func (r *formatRun) lint(src format.Source, code string) {
	src.Dir = r.dir
	result := r.engine.Lint(context.Background(), src, code)
	r.addHint(result.Hint)
	if result.Tool == "" {
		return
	}
	block := lintBlock{label: "lint · " + result.Tool, diagnostics: result.Diagnostics}
	if result.Err != "" {
		block.note, _, _ = strings.Cut(result.Err, "\n")
	}
	r.blocks = append(r.blocks, block)
}

func (r *formatRun) addHint(hint string) {
	if hint != "" && !slices.Contains(r.hints, hint) {
		r.hints = append(r.hints, hint)
	}
}

func (b lintBlock) render() string {
	lines := []string{waitingStyle.Render(b.label)}
	if b.note != "" {
		lines = append(lines, faintStyle.Render("  "+b.note))
	} else if len(b.diagnostics) == 0 {
		lines = append(lines, faintStyle.Render("  no issues"))
	}
	for _, diagnostic := range b.diagnostics {
		lines = append(lines, failedStyle.Render("  "+diagnosticPosition(diagnostic)+diagnostic.Message))
	}
	return strings.Join(lines, "\n")
}

func diagnosticPosition(diagnostic format.Diagnostic) string {
	switch {
	case diagnostic.Line == 0:
		return ""
	case diagnostic.Col == 0:
		return strconv.Itoa(diagnostic.Line) + "  "
	}
	return strconv.Itoa(diagnostic.Line) + ":" + strconv.Itoa(diagnostic.Col) + "  "
}

func (m model) lintSection() string {
	blocks := make([]string, len(m.analysis.lint))
	for i, block := range m.analysis.lint {
		blocks[i] = block.render()
	}
	return strings.Join(blocks, "\n\n")
}

func (m model) analysisStillWanted(msg analysisMsg) bool {
	return msg.index == m.detailShown && msg.index < len(m.events) && m.events[msg.index].Source == msg.source
}

func (m model) analyzeShown(index int) tea.Cmd {
	event := m.events[index]
	return analyzeDetail(m.engine, index, event, m.detailData, m.workingDir(m.sessions[event.Session]))
}

func (m model) formatBadge() string {
	switch {
	case m.raw || !m.analysis.formatted():
		return ""
	case m.showOriginal:
		return " · original (F: formatted)"
	}
	return " · formatted · " + strings.Join(m.analysis.tools, ", ") + " (F: original)"
}
