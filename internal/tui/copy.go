package tui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	clipboardTimeout     = 2 * time.Second
	copyWidth            = 400
	copyKeyFocused       = "C"
	copyKeyVisible       = "ctrl+y"
	copyKeyScreen        = "Y"
	copyKeyBlock         = "ctrl+l"
	nothingToCopyText    = "nothing to copy"
	copyBlockNeedsDetail = "press 2 to focus the detail pane, then ctrl+l copies the selected comment or line"
	copiedTerminalOnly   = "terminal clipboard only"
)

type copiedMsg struct {
	what  string
	chars int
	err   error
}

func pbcopy(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	command := exec.CommandContext(ctx, "pbcopy")
	command.Stdin = strings.NewReader(text)
	return command.Run()
}

func (m *model) copyToClipboard(what, text string) tea.Cmd {
	if strings.TrimSpace(text) == "" {
		m.notice = nothingToCopyText
		return nil
	}
	clipboard := m.clipboard
	write := func() tea.Msg {
		return copiedMsg{what: what, chars: utf8.RuneCountInString(text), err: clipboard(text)}
	}
	return tea.Batch(tea.SetClipboard(text), write)
}

func (m *model) finishCopy(msg copiedMsg) {
	if msg.err != nil {
		m.notice = "copied " + msg.what + " to the " + copiedTerminalOnly + " (pbcopy: " + msg.err.Error() + ")"
		return
	}
	m.notice = "copied " + msg.what
}

func (m *model) copyFocused() tea.Cmd {
	switch m.focus {
	case sessionsPane:
		return m.copyToClipboard("session fields", m.sessionFieldsText())
	case detailPane:
		return m.copyToClipboard("detail text", ansi.Strip(m.detailContent()))
	}
	index := m.selectedEvent()
	if index == noEvent {
		m.notice = nothingToCopyText
		return nil
	}
	return m.copyToClipboard("selected event", m.eventText(m.turns(), index))
}

func (m *model) copyVisibleEvents() tea.Cmd {
	ledger := m.turns()
	lines := make([]string, len(m.visible))
	for row, index := range m.visible {
		lines[row] = m.eventText(ledger, index)
	}
	return m.copyToClipboard(fmt.Sprintf("%d visible events", len(lines)), strings.Join(lines, "\n"))
}

func (m model) eventText(ledger turnLedger, index int) string {
	event := ledger.withCost(m.events[index])
	return strings.Join([]string{event.Time.Local().Format(time.DateTime), m.eventWho(event), string(event.Kind), event.Summary}, " ")
}

func (m model) sessionFieldsText() string {
	rows := m.infoRows(copyWidth)
	title := ansi.Strip(m.infoTitle())
	plain := make([]string, 0, len(rows)+1)
	plain = append(plain, title)
	for _, row := range rows {
		plain = append(plain, strings.TrimRight(ansi.Strip(row), " "))
	}
	return strings.Join(plain, "\n")
}

func plainListRow(row string) string {
	return strings.TrimPrefix(strings.Join(strings.Fields(ansi.Strip(row)), " "), "▶ ")
}

func plainTabText(lines []prLine) string {
	plain := make([]string, len(lines))
	for i, line := range lines {
		plain[i] = strings.TrimRight(ansi.Strip(line.text), " ")
	}
	return strings.Join(plain, "\n")
}

func (m *model) copyPRFocused() tea.Cmd {
	p := m.pr
	if p.focus == prDetailFocus {
		return m.copyToClipboard("pull request "+prTabNames[p.tab][0]+" tab", plainTabText(m.prTabLines()))
	}
	if p.cursor < 0 || p.cursor >= len(p.rows) || p.rows[p.cursor].number == 0 {
		m.notice = nothingToCopyText
		return nil
	}
	return m.copyToClipboard("selected pull request", plainListRow(m.prRowText(p.cursor, copyWidth)))
}

func (m *model) copyPRList() tea.Cmd {
	rows := make([]string, len(m.pr.rows))
	for row := range m.pr.rows {
		rows[row] = plainListRow(m.prRowText(row, copyWidth))
	}
	return m.copyToClipboard(fmt.Sprintf("%d pull request rows", len(rows)), strings.Join(rows, "\n"))
}

func (m *model) copyIssueFocused() tea.Cmd {
	s := m.issues
	if s.focus == prDetailFocus {
		return m.copyToClipboard("issue "+issueTabNames[s.tab][0]+" tab", plainTabText(m.issueTabLines()))
	}
	if s.cursor < 0 || s.cursor >= len(s.rows) || s.rows[s.cursor].number == 0 {
		m.notice = nothingToCopyText
		return nil
	}
	return m.copyToClipboard("selected issue", plainListRow(m.issueRowText(s.cursor, copyWidth)))
}

func (m *model) copyIssueList() tea.Cmd {
	rows := make([]string, len(m.issues.rows))
	for row := range m.issues.rows {
		rows[row] = plainListRow(m.issueRowText(row, copyWidth))
	}
	return m.copyToClipboard(fmt.Sprintf("%d issue rows", len(rows)), strings.Join(rows, "\n"))
}

func (m *model) copyPRLog() tea.Cmd {
	return m.copyToClipboard("check log", ansi.Strip(strings.Join(m.pr.log.lines, "\n")))
}

func selectedBlock(lines []prLine, cursor int) (string, string) {
	if len(lines) == 0 {
		return "", ""
	}
	cursor = max(0, min(cursor, len(lines)-1))
	first, last := cursor, cursor
	anchor := lines[cursor]
	if anchor.src == sourceNone {
		return "selected line", plainTabText(lines[cursor : cursor+1])
	}
	for first > 0 && sameBlock(lines[first-1], anchor) {
		first--
	}
	for last < len(lines)-1 && sameBlock(lines[last+1], anchor) {
		last++
	}
	if anchor.src == sourceRun {
		return "selected check", plainTabText(lines[first : last+1])
	}
	return "selected comment", plainTabText(lines[first : last+1])
}

func sameBlock(a, b prLine) bool { return a.src == b.src && a.ref == b.ref }

func (m *model) copyPRBlock() tea.Cmd {
	if m.pr.focus != prDetailFocus {
		m.notice = copyBlockNeedsDetail
		return nil
	}
	what, text := selectedBlock(m.prTabLines(), m.pr.tabCursor[m.pr.tab])
	return m.copyToClipboard(what, text)
}

func (m *model) copyIssueBlock() tea.Cmd {
	if m.issues.focus != prDetailFocus {
		m.notice = copyBlockNeedsDetail
		return nil
	}
	what, text := selectedBlock(m.issueTabLines(), m.issues.tabCursor[m.issues.tab])
	return m.copyToClipboard(what, text)
}
