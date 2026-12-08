package tui

import (
	"cmp"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type topTab int

const (
	topMonitor topTab = iota
	topPullRequests
	topIssues
	topTabCount
)

const (
	prNeedsRepoNotice    = "pull requests need a single repository; start agent-trail inside one"
	issuesNeedRepoNotice = "issues need a single repository; start agent-trail inside one"
	tabSeparator         = "│"
	tabShortNamesBelow   = prSinglePaneBelow
	tabNameMonitor       = "Monitor"
	tabNamePullRequests  = "Pull requests"
	tabNameIssues        = "Issues"
	tabShortNameMonitor  = "Mon"
	tabShortNamePRs      = "PRs"
	tabShortNameIssues   = "Iss"
	tabKeyMonitor        = "alt+1"
	tabKeyPullRequests   = "alt+2"
	tabKeyIssues         = "alt+3"
	tabKeyPrevious       = "{"
	tabKeyNext           = "}"
)

func (m model) activeTab() topTab {
	switch {
	case m.issues.shown:
		return topIssues
	case m.pr.shown:
		return topPullRequests
	}
	return topMonitor
}

func (m model) tabAvailable(target topTab) bool {
	return target == topMonitor || m.prAvailable()
}

func (m model) tabNotice(target topTab) string {
	if target == topIssues {
		return issuesNeedRepoNotice
	}
	return prNeedsRepoNotice
}

func (m model) tabLabel(target topTab) string {
	short := m.width < tabShortNamesBelow
	switch target {
	case topPullRequests:
		return countedLabel(shortOr(short, tabShortNamePRs, tabNamePullRequests), m.pr.loaded, len(m.pr.sections.All))
	case topIssues:
		return countedLabel(shortOr(short, tabShortNameIssues, tabNameIssues), m.issues.loaded, len(m.issues.viewIssues()))
	}
	return shortOr(short, tabShortNameMonitor, tabNameMonitor)
}

func shortOr(short bool, shortName, fullName string) string {
	if short {
		return shortName
	}
	return fullName
}

func countedLabel(name string, loaded bool, count int) string {
	if !loaded {
		return name
	}
	return fmt.Sprintf("%s %d", name, count)
}

func (m model) tabBar() string {
	active := m.activeTab()
	labels := make([]string, topTabCount)
	for target := topTab(0); target < topTabCount; target++ {
		label := " " + m.tabLabel(target) + " "
		switch {
		case target == active:
			label = lipgloss.NewStyle().Bold(true).Reverse(true).Render(label)
		case !m.tabAvailable(target):
			label = faintStyle.Render(label)
		}
		labels[target] = label
	}
	return strings.Join(labels, faintStyle.Render(tabSeparator))
}

func (m model) monitorHeader() string {
	repo := cmp.Or(m.context.Repo, everyRepositoryLabel)
	return m.tabBar() + faintStyle.Render(fmt.Sprintf(" · %s · %d running", repo, m.runningCount()))
}

func (m model) tabsReachable() bool {
	return !m.searching && m.confirmDelete == "" && !m.help.shown && !m.statsScreen.shown && !m.filesScreen.shown &&
		!m.pr.searching && m.pr.confirm == nil && m.pr.log == nil && !m.issues.searching
}

func (m *model) tabKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	if !m.tabsReachable() {
		return nil, false
	}
	switch msg.String() {
	case tabKeyMonitor:
		return m.goToTab(topMonitor), true
	case tabKeyPullRequests:
		return m.goToTab(topPullRequests), true
	case tabKeyIssues:
		return m.goToTab(topIssues), true
	case tabKeyPrevious:
		return m.cycleTab(-1), true
	case tabKeyNext:
		return m.cycleTab(1), true
	}
	return nil, false
}

func (m *model) cycleTab(direction int) tea.Cmd {
	for step := 1; step < int(topTabCount); step++ {
		target := topTab((int(m.activeTab()) + direction*step + int(topTabCount)*int(topTabCount)) % int(topTabCount))
		if m.tabAvailable(target) {
			return m.goToTab(target)
		}
	}
	m.notice = prNeedsRepoNotice
	return nil
}

func (m *model) goToTab(target topTab) tea.Cmd {
	if target == m.activeTab() {
		return nil
	}
	if !m.tabAvailable(target) {
		m.notice = m.tabNotice(target)
		return nil
	}
	m.leaveActiveTab()
	switch target {
	case topPullRequests:
		return m.openPRs()
	case topIssues:
		return m.openIssues()
	}
	return nil
}

func (m *model) leaveActiveTab() {
	switch m.activeTab() {
	case topPullRequests:
		m.closePRs()
		m.remindPending()
	case topIssues:
		m.closeIssues()
	}
}

func (m model) tabAt(x int) (topTab, bool) {
	start := 0
	for target := topTab(0); target < topTabCount; target++ {
		end := start + ansi.StringWidth(" "+m.tabLabel(target)+" ")
		if x >= start && x < end {
			return target, true
		}
		start = end + ansi.StringWidth(tabSeparator)
	}
	return 0, false
}

func (m *model) clickTab(mouse tea.Mouse) (tea.Cmd, bool) {
	if mouse.Button != tea.MouseLeft || mouse.Y != 0 || !m.tabsReachable() {
		return nil, false
	}
	target, ok := m.tabAt(mouse.X)
	if !ok {
		return nil, false
	}
	return m.goToTab(target), true
}
