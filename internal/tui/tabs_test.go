package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

func tabModel(repo string) model {
	return sized(newModel(nil, sampleBatch(), Context{Repo: repo}), 120, 40)
}

func TestBraceKeysCycleMonitorPullRequestsAndIssues(t *testing.T) {
	m := tabModel("/repo")
	want := []topTab{topPullRequests, topIssues, topMonitor, topIssues, topPullRequests, topMonitor}
	keys := []string{"}", "}", "}", "{", "{", "{"}
	for i, key := range keys {
		m = press(m, key)
		if got := m.activeTab(); got != want[i] {
			t.Fatalf("after %q number %d: tab = %d, want %d", key, i, got, want[i])
		}
	}
}

func TestAltNumbersJumpStraightToATab(t *testing.T) {
	m := press(tabModel("/repo"), "alt+3")
	if m.activeTab() != topIssues {
		t.Fatalf("alt+3: tab = %d", m.activeTab())
	}
	if m = press(m, "alt+2"); m.activeTab() != topPullRequests || m.issues.shown {
		t.Fatalf("alt+2: tab = %d, issues shown = %v", m.activeTab(), m.issues.shown)
	}
	if m = press(m, "alt+1"); m.activeTab() != topMonitor || m.pr.shown {
		t.Fatalf("alt+1: tab = %d, pr shown = %v", m.activeTab(), m.pr.shown)
	}
}

func TestEveryScreenShowsTheTabBarWithTheActiveTabMarked(t *testing.T) {
	m := tabModel("/repo")
	for _, key := range []string{"alt+1", "alt+2", "alt+3"} {
		m = press(m, key)
		header := strings.Split(ansi.Strip(m.render()), "\n")[0]
		for _, name := range []string{"Monitor", "Pull requests", "Issues"} {
			if !strings.Contains(header, name) {
				t.Fatalf("%s: header %q lacks %q", key, header, name)
			}
		}
	}
}

func TestTabsStayOnMonitorOutsideASingleRepository(t *testing.T) {
	m := press(tabModel(trail.EveryRepository), "}")
	if m.activeTab() != topMonitor || m.notice != prNeedsRepoNotice {
		t.Fatalf("tab = %d, notice = %q", m.activeTab(), m.notice)
	}
	if m = press(m, "alt+3"); m.activeTab() != topMonitor || m.notice != issuesNeedRepoNotice {
		t.Fatalf("tab = %d, notice = %q", m.activeTab(), m.notice)
	}
}

func TestBraceIsTypedNotSwitchedWhileSearching(t *testing.T) {
	m := press(tabModel("/repo"), "/", "}")
	if m.activeTab() != topMonitor || m.search.Value() != "}" {
		t.Fatalf("tab = %d, search = %q", m.activeTab(), m.search.Value())
	}
}

func TestTabBarFitsEveryWidth(t *testing.T) {
	for _, width := range []int{20, 40, 70, 100, 200} {
		m := sized(newModel(nil, sampleBatch(), Context{Repo: "/repo"}), width, 30)
		for _, key := range []string{"alt+1", "alt+2", "alt+3"} {
			m = press(m, key)
			for _, line := range strings.Split(m.render(), "\n") {
				if got := ansi.StringWidth(line); got > width {
					t.Fatalf("width %d %s: line is %d wide: %q", width, key, got, ansi.Strip(line))
				}
			}
		}
	}
}

func TestMouseClickOnTheHeaderRowIsIgnored(t *testing.T) {
	m := tabModel("/repo")
	m.focus = detailPane
	m.click(tea.Mouse{X: 5, Y: 0, Button: tea.MouseLeft})
	if m.focus != detailPane {
		t.Fatalf("header click moved focus to %d", m.focus)
	}
	m.click(tea.Mouse{X: 5, Y: headerHeight + 1, Button: tea.MouseLeft})
	if m.focus != sessionsPane {
		t.Fatalf("click under the header did not focus the sessions pane: %d", m.focus)
	}
}
