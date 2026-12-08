package tui

import (
	"cmp"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

const (
	maxFieldLines   = 2
	maxLabelWidth   = 12
	gaugeCells      = 8
	gaugeFilled     = "▓"
	gaugeEmpty      = "░"
	gaugeWarnAt     = 70
	gaugeDangerAt   = 90
	percentScale    = 100
	middleHeadShare = 3
	wrapBreakpoints = " /-_"
)

func (m model) parentLabel(session trail.Session) string {
	parent, ok := m.sessions[session.Parent]
	if !ok {
		return ""
	}
	return sessionLabel(parent)
}

func (m model) agentsLine(key string) string {
	agents := m.children[key]
	if len(agents) == 0 {
		return ""
	}
	running := 0
	for _, agent := range agents {
		if m.sessions[agent].Liveness == trail.LivenessRunning {
			running++
		}
	}
	return fmt.Sprintf("%d (%d running) · with agents %s", len(agents), running, costLine(m.familySession(key)))
}

func costCell(session trail.Session) string {
	cost := sessionCost(session)
	return strings.Repeat(" ", max(0, costColumnWidth-ansi.StringWidth(cost))) + cost
}

func sessionCost(session trail.Session) string {
	switch {
	case session.PricedCalls == 0:
		return faintStyle.Render(unpricedCost)
	case session.Billing == trail.BillingAPI:
		return apiStyle.Render(trail.ShortDollars(session.Tokens.CostUSD))
	}
	return trail.ShortDollars(session.Tokens.CostUSD)
}

func stateLine(session trail.Session) string {
	activity := optional(" · ", activityText(session))
	switch session.Liveness {
	case trail.LivenessRunning:
		return runningStyle.Render("running"+activity) + optional(" · pid ", pidText(session.PID))
	case trail.LivenessClosed:
		return "closed"
	}
	return "state " + billingNotRecorded + activity
}

func pidText(pid int) string {
	if pid <= 0 {
		return ""
	}
	return fmt.Sprintf("%d", pid)
}

func (m model) infoTitle() string {
	if session, ok := m.sessions[m.sessionKeyAt(m.sessionCursor)]; ok {
		return "Session " + shortID(session.ID)
	}
	return "Totals"
}

func (m model) infoRows(width int) []string {
	session, ok := m.sessions[m.sessionKeyAt(m.sessionCursor)]
	if !ok {
		return m.totalRows(width)
	}
	return renderFields([]infoField{
		field("Name", sessionLabel(session)),
		field("State", joinParts(stateLine(session), m.cliIcon(session.CLI)+string(session.CLI))),
		field("Model", joinParts(session.Model, optional("agent ", session.Agent))),
		field("Cost", joinParts(costShort(session), billingShort(session))),
		field("Turns", m.turns().line(session.Key)),
		field("Limits", m.limitsWithGauge(session)),
		tailField("Branch", m.iconBefore(gitIcon, session.Branch)),
		tailField("Folder", m.iconBefore(folderIcon, session.Cwd)),
		field("Tokens", tokenLine(session.Tokens)),
		field("Parent", m.iconBefore(agentIcon, m.parentLabel(session))),
		field("Agents", m.iconBefore(agentIcon, m.agentsLine(session.Key))),
		field("Reported", reportedLine(session)),
		field("Subagents", strings.Join(session.Subagents, ", ")),
		field("Mode", session.Permission),
		field("Active", activeSpan(session)),
		field("Lines", linesLine(session)),
		field("Events", fmt.Sprintf("%d · %d model calls", session.Events, session.Calls)),
	}, width)
}

func (m model) limitsWithGauge(session trail.Session) string {
	limits := m.sessionLimits(session)
	if !session.HasContext {
		return limits
	}
	return contextGauge(session.ContextPercent) + " " + limits
}

func joinParts(parts ...string) string {
	return strings.Join(nonBlank(parts), " · ")
}

func contextGauge(percent float64) string {
	filled := max(0, min(gaugeCells, int(math.Round(percent/percentScale*gaugeCells))))
	bar := strings.Repeat(gaugeFilled, filled) + strings.Repeat(gaugeEmpty, gaugeCells-filled)
	switch {
	case percent >= gaugeDangerAt:
		return failedStyle.Render(bar)
	case percent >= gaugeWarnAt:
		return waitingStyle.Render(bar)
	}
	return runningStyle.Render(bar)
}

func costShort(session trail.Session) string {
	if session.PricedCalls == 0 {
		return ""
	}
	cost := trail.Dollars(session.Tokens.CostUSD)
	if session.PricedCalls < session.Calls {
		cost += fmt.Sprintf(" (%d unpriced)", session.Calls-session.PricedCalls)
	}
	if session.Billing == trail.BillingAPI {
		return apiStyle.Render(cost)
	}
	return "~" + cost
}

func billingShort(session trail.Session) string {
	if session.Billing == trail.BillingUnknown {
		return ""
	}
	return billingLabel(session)
}

type infoField struct {
	label string
	value string
	tail  bool
}

func field(label, value string) infoField { return infoField{label: label, value: value} }

func tailField(label, value string) infoField {
	return infoField{label: label, value: value, tail: true}
}

func renderFields(fields []infoField, width int) []string {
	present := make([]infoField, 0, len(fields))
	labelWidth := 0
	for _, f := range fields {
		if strings.TrimSpace(f.value) == "" {
			continue
		}
		present = append(present, f)
		labelWidth = max(labelWidth, ansi.StringWidth(f.label))
	}
	labelWidth = min(labelWidth, maxLabelWidth)
	valueWidth := max(1, width-labelWidth-1)
	var rows []string
	for _, f := range present {
		label := labelStyle.Render(fmt.Sprintf("%-*s", labelWidth, f.label))
		for _, line := range fieldLines(f, valueWidth) {
			rows = append(rows, label+" "+line)
			label = strings.Repeat(" ", labelWidth)
		}
	}
	return rows
}

func fieldLines(f infoField, width int) []string {
	if f.tail {
		return []string{truncateMiddle(f.value, width)}
	}
	lines := strings.Split(ansi.Wrap(f.value, width, wrapBreakpoints), "\n")
	if len(lines) > maxFieldLines {
		lines = append(lines[:maxFieldLines-1], strings.Join(lines[maxFieldLines-1:], " "))
	}
	for i := range lines {
		lines[i] += ansi.ResetStyle
	}
	return lines
}

func truncateMiddle(text string, width int) string {
	textWidth := ansi.StringWidth(text)
	if textWidth <= width {
		return text
	}
	if width <= ansi.StringWidth(ellipsis)+1 {
		return ansi.Truncate(text, width, ellipsis)
	}
	head := (width - 1) / middleHeadShare
	tail := width - 1 - head
	return ansi.Truncate(text, head, "") + ellipsis + ansi.TruncateLeft(text, textWidth-tail, "")
}

type sessionTotals struct {
	perCLI         map[trail.CLI]int
	tokens         trail.Usage
	apiCost        float64
	equivalentCost float64
	premium        float64
}

func (m model) sumSessions() sessionTotals {
	totals := sessionTotals{perCLI: map[trail.CLI]int{}}
	for _, key := range m.order {
		if m.isChild(m.sessions[key]) {
			continue
		}
		session := m.familySession(key)
		totals.perCLI[session.CLI]++
		totals.tokens.Input += session.Tokens.Input
		totals.tokens.CacheRead += session.Tokens.CacheRead
		totals.tokens.CacheWrite += session.Tokens.CacheWrite
		totals.tokens.Output += session.Tokens.Output
		totals.premium += session.PremiumRequests
		if session.Billing == trail.BillingAPI {
			totals.apiCost += session.Tokens.CostUSD
		} else {
			totals.equivalentCost += session.Tokens.CostUSD
		}
	}
	return totals
}

func (m model) totalRows(width int) []string {
	totals := m.sumSessions()
	return renderFields([]infoField{
		field("Repo", cmp.Or(m.context.Repo, everyRepositoryLabel)),
		field("Running", fmt.Sprintf("%d sessions", m.runningCount())),
		field("Sessions", m.cliCounts(totals)),
		field("Tokens", tokenLine(totals.tokens)),
		field("API billed", nonZeroDollars(totals.apiCost)),
		field("Subscription", nonZeroDollars(totals.equivalentCost)+optional("", ifPositive(totals.equivalentCost, " API-equivalent"))),
		field("Claude", m.claudeLimitsText()),
		field("Copilot", ifPositive(totals.premium, fmt.Sprintf("%g premium requests", totals.premium))),
		field("Events", fmt.Sprintf("%d", len(m.events))),
		field("Prices", m.pricesLine()),
		field("Legend", strings.TrimSpace(runningGlyph+"running "+waitingGlyph+waitingText+" "+closedGlyph+"closed "+unknownGlyph+"not recorded")),
	}, width)
}

func (m model) cliCounts(totals sessionTotals) string {
	return fmt.Sprintf("%sclaude %d · %scodex %d · %scopilot %d",
		m.cliIcon(trail.Claude), totals.perCLI[trail.Claude], m.cliIcon(trail.Codex), totals.perCLI[trail.Codex], m.cliIcon(trail.Copilot), totals.perCLI[trail.Copilot])
}

func (m model) pricesLine() string {
	if m.context.PriceWarning != "" {
		return failedStyle.Render(m.context.PriceWarning)
	}
	if m.context.PricesAsOf == "" {
		return failedStyle.Render("none loaded, costs not shown")
	}
	return faintStyle.Render("LiteLLM list, " + m.context.PricesAsOf)
}

func reportedLine(session trail.Session) string {
	if !session.HasReportedCost {
		return ""
	}
	return trail.Dollars(session.ReportedCostUSD) + " by Claude Code"
}

func optional(prefix, value string) string {
	if value == "" {
		return ""
	}
	return prefix + value
}

func ifPositive(amount float64, text string) string {
	if amount <= 0 {
		return ""
	}
	return text
}

func nonZeroDollars(amount float64) string {
	return ifPositive(amount, trail.Dollars(amount))
}

func billingLabel(session trail.Session) string {
	switch session.Billing {
	case trail.BillingAPI:
		return apiStyle.Render("API key" + optional(" · ", session.Plan))
	case trail.BillingSubscription:
		return "subscription" + optional(" · ", session.Plan)
	}
	return billingNotRecorded
}

func activeSpan(session trail.Session) string {
	if session.Start.IsZero() {
		return ""
	}
	span := strings.TrimSuffix(session.Last.Sub(session.Start).Round(time.Minute).String(), "0s")
	return fmt.Sprintf("%s → %s (%s)", session.Start.Local().Format("01-02 15:04"), session.Last.Local().Format("15:04"), cmp.Or(span, "<1m"))
}

func tokenLine(u trail.Usage) string {
	if u.Input == 0 && u.Output == 0 {
		return ""
	}
	return fmt.Sprintf("in %s (cache %s/%s) · out %s", trail.Tokens(u.Input), trail.Tokens(u.CacheRead), trail.Tokens(u.CacheWrite), trail.Tokens(u.Output)) +
		optional(" · think ", tokensIfPositive(u.Reasoning))
}

func tokensIfPositive(n int64) string {
	if n <= 0 {
		return ""
	}
	return trail.Tokens(n)
}

func costLine(session trail.Session) string {
	if session.PricedCalls == 0 {
		return ""
	}
	cost := trail.Dollars(session.Tokens.CostUSD)
	if session.PricedCalls < session.Calls {
		cost += fmt.Sprintf(" (%d calls unpriced)", session.Calls-session.PricedCalls)
	}
	if session.Billing == trail.BillingAPI {
		return apiStyle.Render(cost + " billed to API key")
	}
	return "~" + cost + " API-equivalent"
}

func limitsLine(session trail.Session) string {
	var parts []string
	if session.HasRateLimit {
		parts = append(parts, fmt.Sprintf("rate limit %.0f%% used", session.RateLimitPercent))
	}
	if session.HasContext {
		parts = append(parts, fmt.Sprintf("context %.0f%%", session.ContextPercent))
	}
	if session.PremiumRequests > 0 {
		parts = append(parts, fmt.Sprintf("%g premium requests", session.PremiumRequests))
	}
	return strings.Join(parts, " · ")
}

func linesLine(session trail.Session) string {
	if session.LinesAdded == 0 && session.LinesRemoved == 0 {
		return ""
	}
	return fmt.Sprintf("+%d −%d", session.LinesAdded, session.LinesRemoved)
}
