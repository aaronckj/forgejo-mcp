package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// PRTools provides MCP tools for Forgejo pull request operations.
type PRTools struct{ c *client.Client }

// NewPRTools creates a PRTools bound to the given client.
func NewPRTools(c *client.Client) *PRTools { return &PRTools{c: c} }

// Register adds all PR-related tools to the MCP server.
func (t *PRTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "pr_list", Description: "List pull requests"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_get", Description: "Get a pull request"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_create", Description: "Create a pull request"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_edit", Description: "Edit a pull request"}, t.HandleEdit)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_merge", Description: "Merge a pull request"}, t.HandleMerge)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_comment_create", Description: "Comment on a pull request"}, t.HandleCommentCreate)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// PRListInput is the input for pr_list.
type PRListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	State string `json:"state,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// PRGetInput is the input for pr_get.
type PRGetInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
}

// PRCreateInput is the input for pr_create.
type PRCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Head  string `json:"head"`
	Base  string `json:"base"`
}

// PREditInput is the input for pr_edit.
type PREditInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
	Title  string `json:"title,omitempty"`
	Body   string `json:"body,omitempty"`
	State  string `json:"state,omitempty"`
}

// PRMergeInput is the input for pr_merge.
type PRMergeInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Number   int64  `json:"number"`
	Strategy string `json:"strategy,omitempty"` // merge|squash|rebase
	Message  string `json:"message,omitempty"`
}

// PRCommentCreateInput is the input for pr_comment_create.
type PRCommentCreateInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
	Body   string `json:"body"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists pull requests in a repository.
func (t *PRTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in PRListInput) (*mcp.CallToolResult, any, error) {
	state := gitea.StateOpen
	if in.State == "closed" {
		state = gitea.StateClosed
	}
	if in.State == "all" {
		state = gitea.StateAll
	}
	limit := in.Limit
	if limit == 0 {
		limit = 15
	}
	prs, _, err := t.c.Gitea().ListRepoPullRequests(in.Owner, in.Repo, gitea.ListPullRequestsOptions{
		State:       state,
		ListOptions: gitea.ListOptions{PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list PRs %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(prs)
}

// HandleGet retrieves a single pull request by number.
func (t *PRTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in PRGetInput) (*mcp.CallToolResult, any, error) {
	pr, _, err := t.c.Gitea().GetPullRequest(in.Owner, in.Repo, in.Number)
	if err != nil {
		return nil, nil, fmt.Errorf("get PR %s/%s#%d: %w", in.Owner, in.Repo, in.Number, err)
	}
	return jsonResult(pr)
}

// HandleCreate creates a new pull request.
func (t *PRTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in PRCreateInput) (*mcp.CallToolResult, any, error) {
	pr, _, err := t.c.Gitea().CreatePullRequest(in.Owner, in.Repo, gitea.CreatePullRequestOption{
		Title: in.Title,
		Body:  in.Body,
		Head:  in.Head,
		Base:  in.Base,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create PR %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(pr)
}

// HandleEdit edits an existing pull request.
func (t *PRTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in PREditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditPullRequestOption{Title: in.Title}
	if in.Body != "" {
		opt.Body = &in.Body
	}
	if in.State == "closed" {
		s := gitea.StateClosed
		opt.State = &s
	}
	if in.State == "open" {
		s := gitea.StateOpen
		opt.State = &s
	}
	pr, _, err := t.c.Gitea().EditPullRequest(in.Owner, in.Repo, in.Number, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit PR %s/%s#%d: %w", in.Owner, in.Repo, in.Number, err)
	}
	return jsonResult(pr)
}

// HandleMerge merges a pull request.
func (t *PRTools) HandleMerge(_ context.Context, _ *mcp.CallToolRequest, in PRMergeInput) (*mcp.CallToolResult, any, error) {
	style := gitea.MergeStyleMerge
	if in.Strategy == "squash" {
		style = gitea.MergeStyleSquash
	}
	if in.Strategy == "rebase" {
		style = gitea.MergeStyleRebase
	}
	merged, _, err := t.c.Gitea().MergePullRequest(in.Owner, in.Repo, in.Number, gitea.MergePullRequestOption{
		Style:   style,
		Message: in.Message,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("merge PR %s/%s#%d: %w", in.Owner, in.Repo, in.Number, err)
	}
	if !merged {
		return textResult(fmt.Sprintf("PR #%d not merged (may need checks to pass)", in.Number)), nil, nil
	}
	return textResult(fmt.Sprintf("PR #%d merged", in.Number)), nil, nil
}

// HandleCommentCreate adds a comment to a pull request (uses issue comment endpoint).
func (t *PRTools) HandleCommentCreate(_ context.Context, _ *mcp.CallToolRequest, in PRCommentCreateInput) (*mcp.CallToolResult, any, error) {
	comment, _, err := t.c.Gitea().CreateIssueComment(in.Owner, in.Repo, in.Number, gitea.CreateIssueCommentOption{Body: in.Body})
	if err != nil {
		return nil, nil, fmt.Errorf("pr comment %s/%s#%d: %w", in.Owner, in.Repo, in.Number, err)
	}
	return jsonResult(comment)
}
