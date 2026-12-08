package tui

import (
	"strings"
	"testing"

	"github.com/rubentanahara/agent-trail/internal/gh"
)

func pagedPullRequestFake(t *testing.T, firstPage, secondPage int) *fakeGH {
	t.Helper()
	fake := newFakeGH(t)
	fake.set(gh.ListArgs(gh.ListLimit), manyPullRequests(t, firstPage))
	fake.set(gh.ReviewRequestedArgs(gh.ListLimit), []byte("[]"))
	fake.set(gh.ListArgs(2*gh.ListLimit), manyPullRequests(t, secondPage))
	fake.set(gh.ReviewRequestedArgs(2*gh.ListLimit), []byte("[]"))
	for i := range secondPage {
		fake.set(gh.ViewArgs(1000+i), viewJSON(t, prBranchPR))
	}
	return fake
}

func TestMovingToTheLastPullRequestLoadsTheNextPage(t *testing.T) {
	fake := pagedPullRequestFake(t, gh.ListLimit, 150)
	m := openedPRs(t, fake)
	if !strings.Contains(screenText(m), "100+") || m.pr.limit != gh.ListLimit {
		t.Fatalf("limit %d:\n%s", m.pr.limit, screenText(m))
	}
	m = pressPR(m, "G")
	if m.pr.limit != 2*gh.ListLimit || len(m.pr.sections.All) != 150 {
		t.Fatalf("limit %d, loaded %d", m.pr.limit, len(m.pr.sections.All))
	}
	if text := screenText(m); strings.Contains(text, "150+") || strings.Contains(text, "100+") {
		t.Fatalf("title should be exact once everything is loaded:\n%s", text)
	}
	if fake.count("pr list --state=open --limit=200") == 0 {
		t.Fatal("the larger page was never requested")
	}
}

func TestPullRequestsDoNotLoadMoreWhileTheCursorIsFarFromTheEnd(t *testing.T) {
	m := openedPRs(t, pagedPullRequestFake(t, gh.ListLimit, 150))
	m = pressPR(m, "down")
	if m.pr.limit != gh.ListLimit {
		t.Fatalf("limit grew to %d on the second row", m.pr.limit)
	}
}

func TestPullRequestsStopLoadingWhenAPageIsNotFull(t *testing.T) {
	m := openedPRs(t, newFakeGH(t))
	m = pressPR(m, "G")
	if m.pr.limit != gh.ListLimit {
		t.Fatalf("limit grew to %d with fewer PRs than the limit", m.pr.limit)
	}
}

const nextIssuePage = `{"data":{"repository":{"issues":{"totalCount":9,"pageInfo":{"hasNextPage":false,"endCursor":"c2"},"nodes":[` +
	`{"number":999,"title":"late issue","state":"OPEN","url":"u","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}]}}}}`

func TestMovingToTheLastIssueLoadsTheNextPage(t *testing.T) {
	fake := newIssueFake(t)
	fake.set(gh.OpenIssuesPageArgs("rubentanahara", "agent-trail", "c1"), []byte(nextIssuePage))
	fake.set(gh.IssueDetailArgs("rubentanahara", "agent-trail", 999), testdata(t, "issue_detail.json"))
	m := openedIssues(t, fake)
	m.issues.view = len(m.issues.board.Projects)
	m.issues.board.OpenMore, m.issues.board.OpenCursor = true, "c1"
	m.issues.rebuildRows()
	before := len(m.issues.board.Open)

	m = pressPR(m, "G")

	if len(m.issues.board.Open) != before+1 || m.issues.board.OpenMore {
		t.Fatalf("open %d (was %d), more %v", len(m.issues.board.Open), before, m.issues.board.OpenMore)
	}
	if _, ok := m.issues.byNumber[999]; !ok {
		t.Fatal("issue 999 from the next page is not in the list")
	}
}

func TestIssuePagesAreNotAppendedTwice(t *testing.T) {
	have := []gh.Issue{{Number: 1}, {Number: 2}}
	got := appendNewIssues(have, []gh.Issue{{Number: 2}, {Number: 3}})
	if len(got) != 3 || got[2].Number != 3 {
		t.Fatalf("got %+v", got)
	}
}
