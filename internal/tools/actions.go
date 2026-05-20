package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// ActionTools provides MCP tools for Forgejo Actions operations.
type ActionTools struct{ c *client.Client }

// NewActionTools creates an ActionTools bound to the given client.
func NewActionTools(c *client.Client) *ActionTools { return &ActionTools{c: c} }

// Register adds all Actions-related tools to the MCP server.
func (t *ActionTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "action_run_list",
		Description: "List Actions workflow runs for a repository. Requires Forgejo >= 1.26.0.",
	}, t.HandleRunList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "action_run_get",
		Description: "Get a single Actions workflow run by ID. Requires Forgejo >= 1.26.0.",
	}, t.HandleRunGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "action_workflow_list",
		Description: "List workflow definitions in a repository. Requires Forgejo >= 1.25.0.",
	}, t.HandleWorkflowList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "action_workflow_trigger",
		Description: "Trigger a workflow dispatch event. Requires Forgejo >= 1.25.0.",
	}, t.HandleWorkflowTrigger)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// ActionRunListInput is the input for action_run_list.
type ActionRunListInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Status string `json:"status,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// ActionRunGetInput is the input for action_run_get.
type ActionRunGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	RunID int64  `json:"run_id"`
}

// ActionWorkflowListInput is the input for action_workflow_list.
type ActionWorkflowListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// ActionWorkflowTriggerInput is the input for action_workflow_trigger.
type ActionWorkflowTriggerInput struct {
	Owner      string            `json:"owner"`
	Repo       string            `json:"repo"`
	WorkflowID string            `json:"workflow_id"`
	Ref        string            `json:"ref"`
	Inputs     map[string]string `json:"inputs,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleRunList lists workflow runs for a repository.
func (t *ActionTools) HandleRunList(ctx context.Context, _ *mcp.CallToolRequest, in ActionRunListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit < 1 {
		limit = 20
	}
	opt := gitea.ListRepoActionRunsOptions{
		ListOptions: gitea.ListOptions{PageSize: limit},
		Status:      in.Status,
	}
	resp, _, err := t.c.Gitea().ListRepoActionRuns(in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("list action runs %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(resp)
}

// HandleRunGet retrieves a single workflow run by ID.
func (t *ActionTools) HandleRunGet(ctx context.Context, _ *mcp.CallToolRequest, in ActionRunGetInput) (*mcp.CallToolResult, any, error) {
	run, _, err := t.c.Gitea().GetRepoActionRun(in.Owner, in.Repo, in.RunID)
	if err != nil {
		return nil, nil, fmt.Errorf("get action run %s/%s#%d: %w", in.Owner, in.Repo, in.RunID, err)
	}
	return jsonResult(run)
}

// HandleWorkflowList lists workflow definitions in a repository.
func (t *ActionTools) HandleWorkflowList(ctx context.Context, _ *mcp.CallToolRequest, in ActionWorkflowListInput) (*mcp.CallToolResult, any, error) {
	resp, _, err := t.c.Gitea().ListRepoActionWorkflows(in.Owner, in.Repo)
	if err != nil {
		return nil, nil, fmt.Errorf("list workflows %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(resp)
}

// HandleWorkflowTrigger triggers a workflow_dispatch event.
// Returns run details when the server supports them (Forgejo >= 1.25.0).
// If the server does not return run details a confirmation message is returned.
func (t *ActionTools) HandleWorkflowTrigger(ctx context.Context, _ *mcp.CallToolRequest, in ActionWorkflowTriggerInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.CreateActionWorkflowDispatchOption{
		Ref:    in.Ref,
		Inputs: in.Inputs,
	}
	details, _, err := t.c.Gitea().DispatchRepoActionWorkflow(in.Owner, in.Repo, in.WorkflowID, opt, true)
	if err != nil {
		return nil, nil, fmt.Errorf("trigger workflow %s/%s/%s: %w", in.Owner, in.Repo, in.WorkflowID, err)
	}
	if details != nil {
		return jsonResult(details)
	}
	return textResult(fmt.Sprintf("workflow %s dispatched on ref %s", in.WorkflowID, in.Ref)), nil, nil
}
