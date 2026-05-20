package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// LabelTools provides MCP tools for Forgejo label operations.
type LabelTools struct{ c *client.Client }

// NewLabelTools creates a LabelTools bound to the given client.
func NewLabelTools(c *client.Client) *LabelTools { return &LabelTools{c: c} }

// Register adds all label-related tools to the MCP server.
func (t *LabelTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "label_list",
		Description: "List all labels in a repository.",
	}, t.HandleList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "label_create",
		Description: "Create a new label in a repository.",
	}, t.HandleCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "label_delete",
		Description: "Delete a label from a repository.",
	}, t.HandleDelete)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// LabelListInput is the input for label_list.
type LabelListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// LabelCreateInput is the input for label_create.
type LabelCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// LabelDeleteInput is the input for label_delete.
type LabelDeleteInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	ID    int64  `json:"id"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists all labels in a repository.
func (t *LabelTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in LabelListInput) (*mcp.CallToolResult, any, error) {
	labels, _, err := t.c.Gitea().ListRepoLabels(in.Owner, in.Repo, gitea.ListLabelsOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("list labels %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(labels)
}

// HandleCreate creates a new label in a repository.
func (t *LabelTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in LabelCreateInput) (*mcp.CallToolResult, any, error) {
	label, _, err := t.c.Gitea().CreateLabel(in.Owner, in.Repo, gitea.CreateLabelOption{
		Name:  in.Name,
		Color: in.Color,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create label %s/%s %q: %w", in.Owner, in.Repo, in.Name, err)
	}
	return jsonResult(label)
}

// HandleDelete deletes a label from a repository.
func (t *LabelTools) HandleDelete(_ context.Context, _ *mcp.CallToolRequest, in LabelDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteLabel(in.Owner, in.Repo, in.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("delete label %s/%s id=%d: %w", in.Owner, in.Repo, in.ID, err)
	}
	return textResult(fmt.Sprintf("label %d deleted", in.ID)), nil, nil
}
