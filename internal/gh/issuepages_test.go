package gh

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

const issueNode = `{"number":%d,"title":"issue %d","state":"OPEN","url":"u","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`

func issueNodes(numbers ...int) string {
	nodes := make([]string, len(numbers))
	for i, number := range numbers {
		nodes[i] = fmt.Sprintf(issueNode, number, number)
	}
	return strings.Join(nodes, ",")
}

func openPageJSON(more bool, cursor string, numbers ...int) []byte {
	hasNext := "false"
	if more {
		hasNext = "true"
	}
	return []byte(`{"data":{"repository":{"issues":{"totalCount":9,"pageInfo":{"hasNextPage":` + hasNext + `,"endCursor":"` + cursor + `"},"nodes":[` + issueNodes(numbers...) + `]}}}}`)
}

func itemsPageJSON(more bool, cursor string, numbers ...int) []byte {
	hasNext := "false"
	if more {
		hasNext = "true"
	}
	items := make([]string, len(numbers))
	for i, number := range numbers {
		items[i] = `{"fieldValues":{"nodes":[]},"content":{"__typename":"Issue",` + issueNodes(number)[1:] + `}`
	}
	return []byte(`{"data":{"node":{"items":{"totalCount":9,"pageInfo":{"hasNextPage":` + hasNext + `,"endCursor":"` + cursor + `"},"nodes":[` + strings.Join(items, ",") + `]}}}}`)
}

func boardJSON(openMore bool, projectMore bool) []byte {
	flag := func(b bool) string {
		if b {
			return "true"
		}
		return "false"
	}
	return []byte(`{"data":{"repository":{"projectsV2":{"nodes":[{"id":"P1","number":3,"title":"Roadmap","url":"u","field":{"options":[]},` +
		`"items":{"totalCount":4,"pageInfo":{"hasNextPage":` + flag(projectMore) + `,"endCursor":"pc1"},"nodes":[{"fieldValues":{"nodes":[]},"content":{"__typename":"Issue",` + issueNodes(30)[1:] + `}]}}]},` +
		`"issues":{"totalCount":9,"pageInfo":{"hasNextPage":` + flag(openMore) + `,"endCursor":"oc1"},"nodes":[` + issueNodes(1, 2) + `]}}}}`)
}

func TestDecodeBoardKeepsTheCursorsAndProjectID(t *testing.T) {
	board, err := DecodeBoard(boardJSON(true, true))
	if err != nil {
		t.Fatal(err)
	}
	if !board.OpenMore || board.OpenCursor != "oc1" || len(board.Open) != 2 {
		t.Fatalf("open = %+v", board)
	}
	project := board.Projects[0]
	if project.ID != "P1" || !project.More || project.Cursor != "pc1" || len(project.Issues) != 1 {
		t.Fatalf("project = %+v", project)
	}
}

func TestPageLoadersSendTheCursorAndDecodeTheNextPage(t *testing.T) {
	var sent [][]string
	run := func(_ context.Context, args []string) ([]byte, error) {
		sent = append(sent, args)
		if args[len(args)-1] == "after=pc1" {
			return itemsPageJSON(false, "pc2", 31), nil
		}
		return openPageJSON(true, "oc2", 3, 4), nil
	}
	open, err := LoadOpenIssuesPage(context.Background(), run, "o", "r", "oc1")
	if err != nil || !open.More || open.Cursor != "oc2" || len(open.Issues) != 2 || open.Issues[1].Number != 4 {
		t.Fatalf("open page = %+v, %v", open, err)
	}
	items, err := LoadProjectItemsPage(context.Background(), run, "P1", "pc1")
	if err != nil || items.More || len(items.Issues) != 1 || items.Issues[0].Number != 31 {
		t.Fatalf("items page = %+v, %v", items, err)
	}
	if !strings.Contains(strings.Join(sent[0], " "), "after=oc1") || !strings.Contains(strings.Join(sent[1], " "), "id=P1") {
		t.Fatalf("sent = %v", sent)
	}
}

func TestLoadBoardPagesRefetchesAsManyPagesAsWereLoaded(t *testing.T) {
	calls := 0
	run := func(_ context.Context, args []string) ([]byte, error) {
		calls++
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "after=oc1"):
			return openPageJSON(true, "oc2", 3, 4), nil
		case strings.Contains(joined, "after=oc2"):
			return openPageJSON(false, "oc3", 5), nil
		case strings.Contains(joined, "after=pc1"):
			return itemsPageJSON(false, "pc2", 31), nil
		}
		return boardJSON(true, true), nil
	}
	board, err := LoadBoardPages(context.Background(), run, "o", "r", BoardKeep{Open: 5, Projects: map[int]int{3: 2}})
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Open) != 5 || board.OpenMore || len(board.Projects[0].Issues) != 2 || board.Projects[0].More || calls != 4 {
		t.Fatalf("open %d more %v, project %d more %v, calls %d", len(board.Open), board.OpenMore, len(board.Projects[0].Issues), board.Projects[0].More, calls)
	}
	calls = 0
	if board, err = LoadBoardPages(context.Background(), run, "o", "r", BoardKeep{}); err != nil || len(board.Open) != 2 || calls != 1 {
		t.Fatalf("first page only: open %d, calls %d, %v", len(board.Open), calls, err)
	}
}
