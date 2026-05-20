package tools

import (
	"context"
	"fmt"
	"time"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// MilestoneTools provides MCP tools for Forgejo milestone operations.
type MilestoneTools struct{ c *client.Client }

// NewMilestoneTools creates a MilestoneTools bound to the given client.
func NewMilestoneTools(c *client.Client) *MilestoneTools { return &MilestoneTools{c: c} }

// Register adds all milestone-related tools to the MCP server.
func (t *MilestoneTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "milestone_list",
		Description: "List milestones in a repository.",
	}, t.HandleList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "milestone_create",
		Description: "Create a new milestone in a repository.",
	}, t.HandleCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "milestone_edit",
		Description: "Edit an existing milestone (title, description, state, deadline).",
	}, t.HandleEdit)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// MilestoneListInput is the input for milestone_list.
type MilestoneListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// MilestoneCreateInput is the input for milestone_create.
type MilestoneCreateInput struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	// Deadline is an optional RFC3339 date string (e.g. "2024-12-31T00:00:00Z").
	Deadline string `json:"deadline,omitempty"`
}

// MilestoneEditInput is the input for milestone_edit.
type MilestoneEditInput struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	ID          int64  `json:"id"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	State       string `json:"state,omitempty"` // "open" | "closed"
	// Deadline is an optional RFC3339 date string.
	Deadline string `json:"deadline,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists milestones in a repository.
func (t *MilestoneTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in MilestoneListInput) (*mcp.CallToolResult, any, error) {
	milestones, _, err := t.c.Gitea().ListRepoMilestones(in.Owner, in.Repo, gitea.ListMilestoneOption{})
	if err != nil {
		return nil, nil, fmt.Errorf("list milestones %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(milestones)
}

// HandleCreate creates a new milestone in a repository.
func (t *MilestoneTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in MilestoneCreateInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.CreateMilestoneOption{
		Title:       in.Title,
		Description: in.Description,
	}
	if in.Deadline != "" {
		dl, err := time.Parse(time.RFC3339, in.Deadline)
		if err != nil {
			return nil, nil, fmt.Errorf("parse deadline %q: %w", in.Deadline, err)
		}
		opt.Deadline = &dl
	}
	milestone, _, err := t.c.Gitea().CreateMilestone(in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("create milestone %s/%s %q: %w", in.Owner, in.Repo, in.Title, err)
	}
	return jsonResult(milestone)
}

// HandleEdit edits an existing milestone.
func (t *MilestoneTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in MilestoneEditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditMilestoneOption{}
	if in.Title != "" {
		opt.Title = in.Title
	}
	if in.Description != "" {
		opt.Description = &in.Description
	}
	if in.State != "" {
		st := gitea.StateType(in.State)
		opt.State = &st
	}
	if in.Deadline != "" {
		dl, err := time.Parse(time.RFC3339, in.Deadline)
		if err != nil {
			return nil, nil, fmt.Errorf("parse deadline %q: %w", in.Deadline, err)
		}
		opt.Deadline = &dl
	}
	milestone, _, err := t.c.Gitea().EditMilestone(in.Owner, in.Repo, in.ID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit milestone %s/%s id=%d: %w", in.Owner, in.Repo, in.ID, err)
	}
	return jsonResult(milestone)
}
