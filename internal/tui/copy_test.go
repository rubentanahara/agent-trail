package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

func copyModel(copied *string) model {
	m := sized(newModel(nil, sampleBatch(), Context{Repo: "/repo"}), 160, 40)
	m.clipboard = func(text string) error {
		*copied = text
		return nil
	}
	return m
}

func pressAndRun(m model, key string) (model, string) {
	var msg tea.KeyPressMsg
	switch key {
	case "ctrl+y":
		msg = tea.KeyPressMsg{Code: 'y', Mod: tea.ModCtrl}
	default:
		msg = tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
	}
	updated, cmd := m.Update(msg)
	m = updated.(model)
	return m, runCopy(&m, cmd)
}

func runCopy(m *model, cmd tea.Cmd) string {
	if cmd == nil {
		return ""
	}
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		return ""
	}
	for _, inner := range batch {
		if inner == nil {
			continue
		}
		if msg, isCopied := inner().(copiedMsg); isCopied {
			updated, _ := m.Update(msg)
			*m = updated.(model)
			return msg.what
		}
	}
	return ""
}

func TestCapitalCCopiesTheSelectedEventLine(t *testing.T) {
	var copied string
	m, what := pressAndRun(copyModel(&copied), "C")
	if what != "selected event" || !strings.Contains(copied, "codex result FAILED exit 1") || strings.Contains(copied, "\n") {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
	if m.notice != "copied selected event" {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestCtrlYCopiesEveryVisibleEvent(t *testing.T) {
	var copied string
	m := copyModel(&copied)
	_, what := pressAndRun(m, "ctrl+y")
	if got := strings.Count(copied, "\n") + 1; got != len(m.visible) || !strings.HasSuffix(what, "visible events") {
		t.Fatalf("copied %d lines of %d visible, what = %q:\n%s", got, len(m.visible), what, copied)
	}
}

func TestCapitalCInTheDetailPaneCopiesWhatTheDetailShows(t *testing.T) {
	var copied string
	m := copyModel(&copied)
	m.detailShown, m.detailData = 0, trail.Detail{Text: "full prompt text\nsecond line"}
	m = press(m, "3")
	_, what := pressAndRun(m, "C")
	if what != "detail text" || !strings.Contains(copied, "full prompt text\nsecond line") {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
}

func TestCapitalCInTheSessionsPaneCopiesThePlainSessionFields(t *testing.T) {
	var copied string
	m := press(copyModel(&copied), "1", "down")
	_, what := pressAndRun(m, "C")
	if what != "session fields" || !strings.HasPrefix(copied, "Session ") || strings.Contains(copied, "\x1b") {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
}

func TestCopyReportsAClipboardFailureButStillSendsTheTerminalCopy(t *testing.T) {
	m := copyModel(new(string))
	m.clipboard = func(string) error { return errors.New("no pbcopy") }
	m, what := pressAndRun(m, "C")
	if what == "" || !strings.Contains(m.notice, copiedTerminalOnly) || !strings.Contains(m.notice, "no pbcopy") {
		t.Fatalf("notice = %q", m.notice)
	}
}

func TestCopyWithNothingSelectedSaysSo(t *testing.T) {
	m := sized(newModel(nil, trail.Batch{}, Context{Repo: "/repo"}), 160, 40)
	m.clipboard = func(string) error { t.Fatal("clipboard written with nothing to copy"); return nil }
	m, _ = pressAndRun(m, "C")
	if m.notice != nothingToCopyText {
		t.Fatalf("notice = %q", m.notice)
	}
}

func tabColumn(m model, want topTab) int {
	for x := range m.width {
		if target, ok := m.tabAt(x); ok && target == want {
			return x
		}
	}
	return -1
}

func TestClickingATabSwitchesScreen(t *testing.T) {
	m := tabModel("/repo")
	updated, _ := m.Update(tea.MouseClickMsg(tea.Mouse{X: tabColumn(m, topIssues), Y: 0, Button: tea.MouseLeft}))
	m = updated.(model)
	if m.activeTab() != topIssues {
		t.Fatalf("tab = %d after clicking Issues", m.activeTab())
	}
	updated, _ = m.Update(tea.MouseClickMsg(tea.Mouse{X: tabColumn(m, topMonitor), Y: 0, Button: tea.MouseLeft}))
	if got := updated.(model).activeTab(); got != topMonitor {
		t.Fatalf("tab = %d after clicking Monitor", got)
	}
}

func stubClipboard(m *model, copied *string) {
	m.clipboard = func(text string) error {
		*copied = text
		return nil
	}
}

func TestYCopiesTheSelectedPullRequestRowAndTheDetailTab(t *testing.T) {
	var copied string
	m := openedPRs(t, newFakeGH(t))
	stubClipboard(&m, &copied)
	if what := runCopy(&m, m.copyPRFocused()); what != "selected pull request" || !strings.HasPrefix(copied, "#") || strings.Contains(copied, "\n") {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
	m = pressPR(m, "2")
	if what := runCopy(&m, m.copyPRFocused()); what != "pull request Overview tab" || strings.Contains(copied, "\x1b") || strings.TrimSpace(copied) == "" {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
	if what := runCopy(&m, m.copyPRList()); !strings.HasSuffix(what, "pull request rows") {
		t.Fatalf("what = %q", what)
	}
}

func TestYCopiesTheSelectedIssueRowAndTheDetailTab(t *testing.T) {
	var copied string
	m := openedIssues(t, newIssueFake(t))
	stubClipboard(&m, &copied)
	if what := runCopy(&m, m.copyIssueFocused()); what != "selected issue" || !strings.Contains(copied, "#") || strings.Contains(copied, "▶") || strings.Contains(copied, "\n") {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
	m = pressPR(m, "2")
	if what := runCopy(&m, m.copyIssueFocused()); what != "issue Overview tab" || strings.TrimSpace(copied) == "" {
		t.Fatalf("what = %q, copied = %q", what, copied)
	}
	if what := runCopy(&m, m.copyIssueList()); !strings.HasSuffix(what, "issue rows") {
		t.Fatalf("what = %q", what)
	}
}

func TestSelectedBlockCopiesTheWholeCommentThreadOrCheckOrOneLine(t *testing.T) {
	lines := []prLine{
		{text: "intro", ref: -1, sub: -1},
		{text: "alice", ref: 0, sub: -1, src: sourceComment},
		{text: "  first body", ref: 0, sub: -1, src: sourceComment},
		{text: "", ref: -1, sub: -1},
		{text: "bob", ref: 1, sub: -1, src: sourceComment},
		{text: "  second body", ref: 1, sub: -1, src: sourceComment},
		{text: "check a", ref: 0, sub: -1, src: sourceRun},
		{text: "check b", ref: 1, sub: -1, src: sourceRun},
	}
	cases := []struct {
		cursor     int
		what, text string
	}{
		{0, "selected line", "intro"},
		{2, "selected comment", "alice\n  first body"},
		{4, "selected comment", "bob\n  second body"},
		{7, "selected check", "check b"},
		{99, "selected check", "check b"},
	}
	for _, c := range cases {
		what, text := selectedBlock(lines, c.cursor)
		if what != c.what || text != c.text {
			t.Errorf("cursor %d: (%q, %q), want (%q, %q)", c.cursor, what, text, c.what, c.text)
		}
	}
	if what, text := selectedBlock(nil, 0); what != "" || text != "" {
		t.Fatalf("empty = (%q, %q)", what, text)
	}
}

func TestCtrlLNeedsTheDetailPaneFocused(t *testing.T) {
	var copied string
	m := openedPRs(t, newFakeGH(t))
	stubClipboard(&m, &copied)
	if cmd := m.copyPRBlock(); cmd != nil || m.notice != copyBlockNeedsDetail {
		t.Fatalf("list focus: cmd = %v, notice = %q", cmd != nil, m.notice)
	}
	m = pressPR(m, "2")
	if what := runCopy(&m, m.copyPRBlock()); what == "" || strings.TrimSpace(copied) == "" {
		t.Fatalf("detail focus: what = %q, copied = %q", what, copied)
	}
}
