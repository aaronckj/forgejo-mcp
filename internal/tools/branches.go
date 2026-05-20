package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// BranchTools provides MCP tools for Forgejo branch operations.
type BranchTools struct{ c *client.Client }

// NewBranchTools creates a BranchTools bound to the given client.
func NewBranchTools(c *client.Client) *BranchTools { return &BranchTools{c: c} }

// Register adds all branch-related tools to the MCP server.
func (t *BranchTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "branch_list", Description: "List branches"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "branch_get", Description: "Get branch details"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "branch_create", Description: "Create a branch"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "branch_delete", Description: "Delete a branch"}, t.HandleDelete)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// BranchListInput is the input for branch_list.
type BranchListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Limit int    `json:"limit,omitempty"`
}

// BranchGetInput is the input for branch_get.
type BranchGetInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
}

// BranchCreateInput is the input for branch_create.
type BranchCreateInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Name    string `json:"name"`              // new branch name
	OldName string `json:"old_name,omitempty"` // source branch
}

// BranchDeleteInput is the input for branch_delete.
type BranchDeleteInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists branches in a repository.
func (t *BranchTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in BranchListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit == 0 {
		limit = 30
	}
	branches, _, err := t.c.Gitea().ListRepoBranches(in.Owner, in.Repo, gitea.ListRepoBranchesOptions{
		ListOptions: gitea.ListOptions{PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list branches %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(branches)
}

// HandleGet retrieves a single branch.
func (t *BranchTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in BranchGetInput) (*mcp.CallToolResult, any, error) {
	branch, _, err := t.c.Gitea().GetRepoBranch(in.Owner, in.Repo, in.Branch)
	if err != nil {
		return nil, nil, fmt.Errorf("get branch %s/%s/%s: %w", in.Owner, in.Repo, in.Branch, err)
	}
	return jsonResult(branch)
}

// HandleCreate creates a new branch from a source branch.
func (t *BranchTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in BranchCreateInput) (*mcp.CallToolResult, any, error) {
	branch, _, err := t.c.Gitea().CreateBranch(in.Owner, in.Repo, gitea.CreateBranchOption{
		BranchName:    in.Name,
		OldBranchName: in.OldName,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create branch %s/%s/%s: %w", in.Owner, in.Repo, in.Name, err)
	}
	return jsonResult(branch)
}

// HandleDelete deletes a branch.
func (t *BranchTools) HandleDelete(_ context.Context, _ *mcp.CallToolRequest, in BranchDeleteInput) (*mcp.CallToolResult, any, error) {
	deleted, _, err := t.c.Gitea().DeleteRepoBranch(in.Owner, in.Repo, in.Branch)
	if err != nil {
		return nil, nil, fmt.Errorf("delete branch %s/%s/%s: %w", in.Owner, in.Repo, in.Branch, err)
	}
	if !deleted {
		return textResult(fmt.Sprintf("branch %s not found", in.Branch)), nil, nil
	}
	return textResult(fmt.Sprintf("deleted branch %s", in.Branch)), nil, nil
}
