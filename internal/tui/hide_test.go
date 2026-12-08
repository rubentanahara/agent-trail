package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestHidingTheEventsPaneGivesItsRowsToTheDetail(t *testing.T) {
	m := sized(newModel(nil, familyBatch(), Context{Repo: "/repo"}), 160, 40)
	before := m.layout()
	m = press(m, "@")
	g := m.layout()
	if g.eventsH != 0 || g.detailH != before.eventsH+before.detailH {
		t.Fatalf("layout after hide = %+v, before %+v", g, before)
	}
	if m.focus == eventsPane {
		t.Fatal("focus stayed on the hidden events pane")
	}
	if strings.Contains(ansi.Strip(m.render()), "Events:") {
		t.Fatal("events pane still drawn")
	}
	m = press(m, "@")
	if m.layout() != before {
		t.Fatal("second @ did not restore the layout")
	}
}

func TestHidingSessionsKeepsTheInfoPaneAndHidingBothRemovesTheColumn(t *testing.T) {
	m := sized(newModel(nil, familyBatch(), Context{Repo: "/repo"}), 160, 40)
	m = press(m, "!")
	if g := m.layout(); g.sessionsH != 0 || g.infoH == 0 || !g.showLeft {
		t.Fatalf("layout = %+v", g)
	}
	m = press(m, "$")
	g := m.layout()
	if g.showLeft || g.rightW != 160 {
		t.Fatalf("layout = %+v", g)
	}
}

func TestLastFocusablePaneCannotBeHidden(t *testing.T) {
	m := sized(newModel(nil, familyBatch(), Context{Repo: "/repo"}), 160, 40)
	m = press(m, "!", "@", "#")
	if m.hidden[sessionsPane] && m.hidden[eventsPane] && m.hidden[detailPane] {
		t.Fatal("all three focusable panes hidden")
	}
}

func TestFocusKeyShowsAHiddenPaneAndZoomStillWorks(t *testing.T) {
	m := sized(newModel(nil, familyBatch(), Context{Repo: "/repo"}), 160, 40)
	m = press(m, "#", "tab", "tab", "tab")
	if m.focus == detailPane {
		t.Fatal("tab landed on the hidden detail pane")
	}
	m = press(m, "3")
	if m.hidden[detailPane] || m.focus != detailPane {
		t.Fatal("3 did not show and focus the detail pane")
	}
	m = press(m, "@", "2", "z")
	if g := m.layout(); g.eventsH == 0 || g.detailH != 0 || g.showLeft {
		t.Fatalf("zoomed layout = %+v", g)
	}
}
