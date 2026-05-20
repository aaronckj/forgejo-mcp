package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckj/forgejo-mcp/internal/client"
)

// ---------------------------------------------------------------------------
// Package-level helpers shared by all tool files in this package.
// ---------------------------------------------------------------------------

// jsonResult marshals v to indented JSON and returns it as a CallToolResult.
func jsonResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal result: %w", err)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(b)}}}, nil, nil
}

// textResult wraps a plain string in a CallToolResult.
func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

// ---------------------------------------------------------------------------
// IssueTools
// ---------------------------------------------------------------------------

// IssueTools provides MCP tools for Forgejo issue operations.
type IssueTools struct {
	c *client.Client
}

// NewIssueTools creates an IssueTools bound to the given client.
func NewIssueTools(c *client.Client) *IssueTools {
	return &IssueTools{c: c}
}

// Register adds all issue-related tools to the MCP server.
func (t *IssueTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_list",
		Description: "List issues in a repository. Filters by state (open/closed/all).",
	}, t.HandleList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_get",
		Description: "Get a single issue by its number.",
	}, t.HandleGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_create",
		Description: "Create a new issue in a repository.",
	}, t.HandleCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_edit",
		Description: "Edit an existing issue (title, body, state, assignees, milestone).",
	}, t.HandleEdit)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_comment_list",
		Description: "List comments on an issue.",
	}, t.HandleCommentList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_comment_create",
		Description: "Add a comment to an issue.",
	}, t.HandleCommentCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_comment_edit",
		Description: "Edit an existing issue comment.",
	}, t.HandleCommentEdit)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_comment_delete",
		Description: "Delete an issue comment.",
	}, t.HandleCommentDelete)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_dep_add",
		Description: "Add a dependency to an issue (issue depends on another issue).",
	}, t.HandleDepAdd)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "issue_dep_remove",
		Description: "Remove a dependency from an issue.",
	}, t.HandleDepRemove)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// IssueListInput is the input for issue_list.
type IssueListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	State string `json:"state,omitempty"` // "open" | "closed" | "all"
	Page  int    `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// IssueGetInput is the input for issue_get.
type IssueGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Index int64  `json:"index"`
}

// IssueCreateInput is the input for issue_create.
type IssueCreateInput struct {
	Owner     string   `json:"owner"`
	Repo      string   `json:"repo"`
	Title     string   `json:"title"`
	Body      string   `json:"body,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
	Labels    []int64  `json:"labels,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
}

// IssueEditInput is the input for issue_edit.
type IssueEditInput struct {
	Owner     string   `json:"owner"`
	Repo      string   `json:"repo"`
	Index     int64    `json:"index"`
	Title     string   `json:"title,omitempty"`
	Body      string   `json:"body,omitempty"`
	State     string   `json:"state,omitempty"` // "open" | "closed"
	Assignees []string `json:"assignees,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
}

// IssueCommentListInput is the input for issue_comment_list.
type IssueCommentListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Index int64  `json:"index"`
	Page  int    `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// IssueCommentCreateInput is the input for issue_comment_create.
type IssueCommentCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Index int64  `json:"index"`
	Body  string `json:"body"`
}

// IssueCommentEditInput is the input for issue_comment_edit.
type IssueCommentEditInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	CommentID int64  `json:"comment_id"`
	Body      string `json:"body"`
}

// IssueCommentDeleteInput is the input for issue_comment_delete.
type IssueCommentDeleteInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	CommentID int64  `json:"comment_id"`
}

// IssueDepInput is the input for issue_dep_add and issue_dep_remove.
type IssueDepInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	Index     int64  `json:"index"`
	DepNumber int64  `json:"dep_number"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists issues in a repository.
func (t *IssueTools) HandleList(ctx context.Context, _ *mcp.CallToolRequest, in IssueListInput) (*mcp.CallToolResult, any, error) {
	state := gitea.StateOpen
	switch strings.ToLower(in.State) {
	case "closed":
		state = gitea.StateClosed
	case "all":
		state = gitea.StateAll
	}

	page := in.Page
	if page < 1 {
		page = 1
	}
	limit := in.Limit
	if limit < 1 {
		limit = 15
	}

	issues, _, err := t.c.Gitea().ListRepoIssues(in.Owner, in.Repo, gitea.ListIssueOption{
		ListOptions: gitea.ListOptions{Page: page, PageSize: limit},
		State:       state,
		Type:        gitea.IssueTypeIssue,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list issues %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(issues)
}

// HandleGet retrieves a single issue by index.
func (t *IssueTools) HandleGet(ctx context.Context, _ *mcp.CallToolRequest, in IssueGetInput) (*mcp.CallToolResult, any, error) {
	issue, _, err := t.c.Gitea().GetIssue(in.Owner, in.Repo, in.Index)
	if err != nil {
		return nil, nil, fmt.Errorf("get issue %s/%s#%d: %w", in.Owner, in.Repo, in.Index, err)
	}
	return jsonResult(issue)
}

// HandleCreate creates a new issue.
func (t *IssueTools) HandleCreate(ctx context.Context, _ *mcp.CallToolRequest, in IssueCreateInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.CreateIssueOption{
		Title:     in.Title,
		Body:      in.Body,
		Assignees: in.Assignees,
		Labels:    in.Labels,
		Milestone: in.Milestone,
	}
	issue, _, err := t.c.Gitea().CreateIssue(in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("create issue %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(issue)
}

// HandleEdit edits an existing issue.
func (t *IssueTools) HandleEdit(ctx context.Context, _ *mcp.CallToolRequest, in IssueEditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditIssueOption{}
	if in.Title != "" {
		opt.Title = in.Title
	}
	if in.Body != "" {
		opt.Body = &in.Body
	}
	if in.State != "" {
		st := gitea.StateType(in.State)
		opt.State = &st
	}
	if len(in.Assignees) > 0 {
		opt.Assignees = in.Assignees
	}
	if in.Milestone != 0 {
		opt.Milestone = &in.Milestone
	}
	issue, _, err := t.c.Gitea().EditIssue(in.Owner, in.Repo, in.Index, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit issue %s/%s#%d: %w", in.Owner, in.Repo, in.Index, err)
	}
	return jsonResult(issue)
}

// HandleCommentList lists comments on an issue.
func (t *IssueTools) HandleCommentList(ctx context.Context, _ *mcp.CallToolRequest, in IssueCommentListInput) (*mcp.CallToolResult, any, error) {
	page := in.Page
	if page < 1 {
		page = 1
	}
	limit := in.Limit
	if limit < 1 {
		limit = 15
	}
	comments, _, err := t.c.Gitea().ListIssueComments(in.Owner, in.Repo, in.Index, gitea.ListIssueCommentOptions{
		ListOptions: gitea.ListOptions{Page: page, PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list comments %s/%s#%d: %w", in.Owner, in.Repo, in.Index, err)
	}
	return jsonResult(comments)
}

// HandleCommentCreate adds a comment to an issue.
func (t *IssueTools) HandleCommentCreate(ctx context.Context, _ *mcp.CallToolRequest, in IssueCommentCreateInput) (*mcp.CallToolResult, any, error) {
	comment, _, err := t.c.Gitea().CreateIssueComment(in.Owner, in.Repo, in.Index, gitea.CreateIssueCommentOption{
		Body: in.Body,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create comment %s/%s#%d: %w", in.Owner, in.Repo, in.Index, err)
	}
	return jsonResult(comment)
}

// HandleCommentEdit edits an existing issue comment.
func (t *IssueTools) HandleCommentEdit(ctx context.Context, _ *mcp.CallToolRequest, in IssueCommentEditInput) (*mcp.CallToolResult, any, error) {
	comment, _, err := t.c.Gitea().EditIssueComment(in.Owner, in.Repo, in.CommentID, gitea.EditIssueCommentOption{
		Body: in.Body,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("edit comment id=%d: %w", in.CommentID, err)
	}
	return jsonResult(comment)
}

// HandleCommentDelete deletes an issue comment.
func (t *IssueTools) HandleCommentDelete(ctx context.Context, _ *mcp.CallToolRequest, in IssueCommentDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteIssueComment(in.Owner, in.Repo, in.CommentID)
	if err != nil {
		return nil, nil, fmt.Errorf("delete comment id=%d: %w", in.CommentID, err)
	}
	return textResult(fmt.Sprintf("comment %d deleted", in.CommentID)), nil, nil
}

// HandleDepAdd adds a dependency to an issue via raw HTTP (not in SDK).
func (t *IssueTools) HandleDepAdd(ctx context.Context, _ *mcp.CallToolRequest, in IssueDepInput) (*mcp.CallToolResult, any, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies", in.Owner, in.Repo, in.Index)
	body, err := json.Marshal(map[string]any{
		"owner": in.Owner,
		"repo":  in.Repo,
		"index": in.DepNumber,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("marshal dep payload: %w", err)
	}
	var result any
	if err := t.c.RawPost(ctx, path, bytes.NewReader(body), &result); err != nil {
		return nil, nil, fmt.Errorf("add dependency %s/%s#%d->%d: %w", in.Owner, in.Repo, in.Index, in.DepNumber, err)
	}
	return textResult(fmt.Sprintf("dependency added: issue %d depends on issue %d", in.Index, in.DepNumber)), nil, nil
}

// HandleDepRemove removes a dependency from an issue via raw HTTP (not in SDK).
func (t *IssueTools) HandleDepRemove(ctx context.Context, _ *mcp.CallToolRequest, in IssueDepInput) (*mcp.CallToolResult, any, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies", in.Owner, in.Repo, in.Index)
	body, err := json.Marshal(map[string]any{
		"owner": in.Owner,
		"repo":  in.Repo,
		"index": in.DepNumber,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("marshal dep payload: %w", err)
	}
	if err := t.c.RawDeleteBody(ctx, path, bytes.NewReader(body)); err != nil {
		return nil, nil, fmt.Errorf("remove dependency %s/%s#%d->%d: %w", in.Owner, in.Repo, in.Index, in.DepNumber, err)
	}
	return textResult(fmt.Sprintf("dependency removed: issue %d no longer depends on issue %d", in.Index, in.DepNumber)), nil, nil
}
