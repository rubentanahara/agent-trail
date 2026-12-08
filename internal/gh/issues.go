package gh

import (
	"context"
	"encoding/json"
	"strconv"
	"time"
)

const (
	IssueLimit     = 100
	titleFieldName = "Title"
	issueContent   = "Issue"
	StatusField    = "Status"
)

const fieldValueFragment = `__typename
... on ProjectV2ItemFieldSingleSelectValue{name field{... on ProjectV2FieldCommon{name}}}
... on ProjectV2ItemFieldTextValue{text field{... on ProjectV2FieldCommon{name}}}
... on ProjectV2ItemFieldNumberValue{number field{... on ProjectV2FieldCommon{name}}}
... on ProjectV2ItemFieldDateValue{date field{... on ProjectV2FieldCommon{name}}}
... on ProjectV2ItemFieldIterationValue{title field{... on ProjectV2FieldCommon{name}}}`

const issueFields = `number title state url createdAt updatedAt author{login} assignees(first:5){nodes{login}} labels(first:10){nodes{name}} milestone{title} comments{totalCount} parent{number title} subIssuesSummary{total completed}`

const boardQuery = `query($owner:String!,$name:String!){repository(owner:$owner,name:$name){` +
	`projectsV2(first:10){nodes{id number title url field(name:"Status"){... on ProjectV2SingleSelectField{options{name}}} items(first:100){totalCount ` + pageInfoFields + ` nodes{` + itemFields + `}}}}` +
	`issues(first:100,states:OPEN,orderBy:{field:UPDATED_AT,direction:DESC}){totalCount ` + pageInfoFields + ` nodes{` + issueFields + `}}}}`

const pageInfoFields = `pageInfo{hasNextPage endCursor}`

const itemFields = `fieldValues(first:20){nodes{` + fieldValueFragment + `}} content{__typename ... on Issue{` + issueFields + `}}`

const openIssuesPageQuery = `query($owner:String!,$name:String!,$after:String!){repository(owner:$owner,name:$name){` +
	`issues(first:100,after:$after,states:OPEN,orderBy:{field:UPDATED_AT,direction:DESC}){totalCount ` + pageInfoFields + ` nodes{` + issueFields + `}}}}`

const projectItemsPageQuery = `query($id:ID!,$after:String!){node(id:$id){... on ProjectV2{items(first:100,after:$after){totalCount ` + pageInfoFields + ` nodes{` + itemFields + `}}}}}`

const issueDetailQuery = `query($owner:String!,$name:String!,$number:Int!){repository(owner:$owner,name:$name){issue(number:$number){body ` +
	`comments(first:50){totalCount nodes{id author{login} body createdAt url}} ` +
	`closedByPullRequestsReferences(first:10){nodes{number title state url}} ` +
	`subIssues(first:50){nodes{number title state url}}}}}`

type Field struct {
	Name  string
	Value string
}

type Issue struct {
	Number       int
	Title        string
	State        string
	URL          string
	Author       string
	Assignees    []string
	Labels       []string
	Milestone    string
	Comments     int
	ParentNumber int
	ParentTitle  string
	SubTotal     int
	SubDone      int
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Fields       []Field
}

func (i Issue) Field(name string) string {
	for _, field := range i.Fields {
		if field.Name == name {
			return field.Value
		}
	}
	return ""
}

type Project struct {
	ID      string
	More    bool
	Cursor  string
	Number  int
	Title   string
	URL     string
	Total   int
	Columns []string
	Issues  []Issue
}

type Board struct {
	Projects   []Project
	Open       []Issue
	OpenTotal  int
	OpenMore   bool
	OpenCursor string
}

type IssuePage struct {
	Issues []Issue
	More   bool
	Cursor string
}

type IssueRef struct {
	Number int
	Title  string
	State  string
	URL    string
}

type IssueComment struct {
	ID        string
	Author    string
	Body      string
	URL       string
	CreatedAt time.Time
}

type IssueDetail struct {
	Body         string
	Comments     []IssueComment
	CommentTotal int
	ClosedBy     []IssueRef
	SubIssues    []IssueRef
}

type rawIssue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	State     string    `json:"state"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Author    *struct {
		Login string `json:"login"`
	} `json:"author"`
	Assignees struct {
		Nodes []struct {
			Login string `json:"login"`
		} `json:"nodes"`
	} `json:"assignees"`
	Labels struct {
		Nodes []struct {
			Name string `json:"name"`
		} `json:"nodes"`
	} `json:"labels"`
	Milestone *struct {
		Title string `json:"title"`
	} `json:"milestone"`
	Comments struct {
		TotalCount int `json:"totalCount"`
	} `json:"comments"`
	Parent *struct {
		Number int    `json:"number"`
		Title  string `json:"title"`
	} `json:"parent"`
	SubSummary *struct {
		Total     int `json:"total"`
		Completed int `json:"completed"`
	} `json:"subIssuesSummary"`
}

type rawFieldValue struct {
	Name   string   `json:"name"`
	Text   string   `json:"text"`
	Number *float64 `json:"number"`
	Date   string   `json:"date"`
	Title  string   `json:"title"`
	Field  struct {
		Name string `json:"name"`
	} `json:"field"`
}

type rawPageInfo struct {
	HasNextPage bool   `json:"hasNextPage"`
	EndCursor   string `json:"endCursor"`
}

type rawItems struct {
	TotalCount int              `json:"totalCount"`
	PageInfo   rawPageInfo      `json:"pageInfo"`
	Nodes      []rawProjectItem `json:"nodes"`
}

type rawProjectItem struct {
	FieldValues struct {
		Nodes []rawFieldValue `json:"nodes"`
	} `json:"fieldValues"`
	Content struct {
		Kind string `json:"__typename"`
		rawIssue
	} `json:"content"`
}

type rawBoard struct {
	Data struct {
		Repository struct {
			Projects struct {
				Nodes []struct {
					ID     string `json:"id"`
					Number int    `json:"number"`
					Title  string `json:"title"`
					URL    string `json:"url"`
					Status struct {
						Options []struct {
							Name string `json:"name"`
						} `json:"options"`
					} `json:"field"`
					Items rawItems `json:"items"`
				} `json:"nodes"`
			} `json:"projectsV2"`
			Issues rawIssues `json:"issues"`
		} `json:"repository"`
	} `json:"data"`
}

type rawIssues struct {
	TotalCount int         `json:"totalCount"`
	PageInfo   rawPageInfo `json:"pageInfo"`
	Nodes      []rawIssue  `json:"nodes"`
}

type rawOpenPage struct {
	Data struct {
		Repository struct {
			Issues rawIssues `json:"issues"`
		} `json:"repository"`
	} `json:"data"`
}

type rawItemsPage struct {
	Data struct {
		Node struct {
			Items rawItems `json:"items"`
		} `json:"node"`
	} `json:"data"`
}

type rawRef struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	URL    string `json:"url"`
}

type rawIssueDetail struct {
	Data struct {
		Repository struct {
			Issue struct {
				Body     string `json:"body"`
				Comments struct {
					TotalCount int `json:"totalCount"`
					Nodes      []struct {
						ID        string     `json:"id"`
						Author    *rawAuthor `json:"author"`
						Body      string     `json:"body"`
						URL       string     `json:"url"`
						CreatedAt time.Time  `json:"createdAt"`
					} `json:"nodes"`
				} `json:"comments"`
				ClosedBy struct {
					Nodes []rawRef `json:"nodes"`
				} `json:"closedByPullRequestsReferences"`
				SubIssues struct {
					Nodes []rawRef `json:"nodes"`
				} `json:"subIssues"`
			} `json:"issue"`
		} `json:"repository"`
	} `json:"data"`
}

func BoardArgs(owner, name string) []string {
	return []string{"api", "graphql", "-f", "query=" + boardQuery, "-f", "owner=" + owner, "-f", "name=" + name}
}

func IssueDetailArgs(owner, name string, number int) []string {
	return []string{"api", "graphql", "-f", "query=" + issueDetailQuery, "-f", "owner=" + owner, "-f", "name=" + name, "-F", "number=" + strconv.Itoa(number)}
}

func LoadBoard(ctx context.Context, run Runner, owner, name string) (Board, error) {
	out, err := run(ctx, BoardArgs(owner, name))
	if err != nil {
		return Board{}, err
	}
	return DecodeBoard(out)
}

type BoardKeep struct {
	Open     int
	Projects map[int]int
}

func LoadBoardPages(ctx context.Context, run Runner, owner, name string, keep BoardKeep) (Board, error) {
	board, err := LoadBoard(ctx, run, owner, name)
	if err != nil {
		return Board{}, err
	}
	for board.OpenMore && len(board.Open) < keep.Open {
		page, err := LoadOpenIssuesPage(ctx, run, owner, name, board.OpenCursor)
		if err != nil || page.Cursor == board.OpenCursor {
			return board, err
		}
		board.Open, board.OpenMore, board.OpenCursor = append(board.Open, page.Issues...), page.More, page.Cursor
	}
	for i := range board.Projects {
		project := &board.Projects[i]
		for project.More && len(project.Issues) < keep.Projects[project.Number] {
			page, err := LoadProjectItemsPage(ctx, run, project.ID, project.Cursor)
			if err != nil || page.Cursor == project.Cursor {
				return board, err
			}
			project.Issues, project.More, project.Cursor = append(project.Issues, page.Issues...), page.More, page.Cursor
		}
	}
	return board, nil
}

func LoadIssueDetail(ctx context.Context, run Runner, owner, name string, number int) (IssueDetail, error) {
	out, err := run(ctx, IssueDetailArgs(owner, name, number))
	if err != nil {
		return IssueDetail{}, err
	}
	return DecodeIssueDetail(out)
}

func DecodeBoard(data []byte) (Board, error) {
	var raw rawBoard
	if err := json.Unmarshal(data, &raw); err != nil {
		return Board{}, err
	}
	repo := raw.Data.Repository
	open := repo.Issues.decode()
	board := Board{Open: open.Issues, OpenTotal: repo.Issues.TotalCount, OpenMore: open.More, OpenCursor: open.Cursor}
	for _, node := range repo.Projects.Nodes {
		items := node.Items.decode()
		project := Project{ID: node.ID, Number: node.Number, Title: node.Title, URL: node.URL, Total: node.Items.TotalCount, Issues: items.Issues, More: items.More, Cursor: items.Cursor}
		for _, option := range node.Status.Options {
			project.Columns = append(project.Columns, option.Name)
		}
		board.Projects = append(board.Projects, project)
	}
	return board, nil
}

func (r rawIssues) decode() IssuePage {
	page := IssuePage{More: r.PageInfo.HasNextPage, Cursor: r.PageInfo.EndCursor}
	for _, issue := range r.Nodes {
		page.Issues = append(page.Issues, issue.decode())
	}
	return page
}

func (r rawItems) decode() IssuePage {
	page := IssuePage{More: r.PageInfo.HasNextPage, Cursor: r.PageInfo.EndCursor}
	for _, item := range r.Nodes {
		if item.Content.Kind == issueContent {
			issue := item.Content.decode()
			issue.Fields = decodeFields(item.FieldValues.Nodes)
			page.Issues = append(page.Issues, issue)
		}
	}
	return page
}

func OpenIssuesPageArgs(owner, name, after string) []string {
	return []string{"api", "graphql", "-f", "query=" + openIssuesPageQuery, "-f", "owner=" + owner, "-f", "name=" + name, "-f", "after=" + after}
}

func ProjectItemsPageArgs(projectID, after string) []string {
	return []string{"api", "graphql", "-f", "query=" + projectItemsPageQuery, "-f", "id=" + projectID, "-f", "after=" + after}
}

func LoadOpenIssuesPage(ctx context.Context, run Runner, owner, name, after string) (IssuePage, error) {
	out, err := run(ctx, OpenIssuesPageArgs(owner, name, after))
	if err != nil {
		return IssuePage{}, err
	}
	var raw rawOpenPage
	if err := json.Unmarshal(out, &raw); err != nil {
		return IssuePage{}, err
	}
	return raw.Data.Repository.Issues.decode(), nil
}

func LoadProjectItemsPage(ctx context.Context, run Runner, projectID, after string) (IssuePage, error) {
	out, err := run(ctx, ProjectItemsPageArgs(projectID, after))
	if err != nil {
		return IssuePage{}, err
	}
	var raw rawItemsPage
	if err := json.Unmarshal(out, &raw); err != nil {
		return IssuePage{}, err
	}
	return raw.Data.Node.Items.decode(), nil
}

func (r rawIssue) decode() Issue {
	issue := Issue{
		Number: r.Number, Title: r.Title, State: r.State, URL: r.URL,
		Comments: r.Comments.TotalCount, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if r.Author != nil {
		issue.Author = r.Author.Login
	}
	for _, assignee := range r.Assignees.Nodes {
		issue.Assignees = append(issue.Assignees, assignee.Login)
	}
	for _, label := range r.Labels.Nodes {
		issue.Labels = append(issue.Labels, label.Name)
	}
	if r.Milestone != nil {
		issue.Milestone = r.Milestone.Title
	}
	if r.Parent != nil {
		issue.ParentNumber, issue.ParentTitle = r.Parent.Number, r.Parent.Title
	}
	if r.SubSummary != nil {
		issue.SubTotal, issue.SubDone = r.SubSummary.Total, r.SubSummary.Completed
	}
	return issue
}

func decodeFields(values []rawFieldValue) []Field {
	var fields []Field
	for _, value := range values {
		if text := value.display(); value.Field.Name != "" && value.Field.Name != titleFieldName && text != "" {
			fields = append(fields, Field{Name: value.Field.Name, Value: text})
		}
	}
	return fields
}

func (v rawFieldValue) display() string {
	switch {
	case v.Name != "":
		return v.Name
	case v.Title != "":
		return v.Title
	case v.Date != "":
		return v.Date
	case v.Number != nil:
		return strconv.FormatFloat(*v.Number, 'f', -1, 64)
	}
	return v.Text
}

func DecodeIssueDetail(data []byte) (IssueDetail, error) {
	var raw rawIssueDetail
	if err := json.Unmarshal(data, &raw); err != nil {
		return IssueDetail{}, err
	}
	issue := raw.Data.Repository.Issue
	detail := IssueDetail{Body: issue.Body, CommentTotal: issue.Comments.TotalCount}
	for _, comment := range issue.Comments.Nodes {
		author := comment.Author.decode()
		detail.Comments = append(detail.Comments, IssueComment{ID: comment.ID, Author: author.Login, Body: comment.Body, URL: comment.URL, CreatedAt: comment.CreatedAt})
	}
	for _, ref := range issue.ClosedBy.Nodes {
		detail.ClosedBy = append(detail.ClosedBy, IssueRef(ref))
	}
	for _, ref := range issue.SubIssues.Nodes {
		detail.SubIssues = append(detail.SubIssues, IssueRef(ref))
	}
	return detail, nil
}
