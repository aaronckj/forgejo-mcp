package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// RepoTools provides MCP tools for Forgejo repository operations.
type RepoTools struct{ c *client.Client }

// NewRepoTools creates a RepoTools bound to the given client.
func NewRepoTools(c *client.Client) *RepoTools { return &RepoTools{c: c} }

// Register adds all repo-related tools to the MCP server.
func (t *RepoTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "repo_list",
		Description: "List repositories accessible to the authenticated user.",
	}, t.HandleList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "repo_get",
		Description: "Get details about a specific repository.",
	}, t.HandleGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "repo_create",
		Description: "Create a new repository for the authenticated user.",
	}, t.HandleCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "repo_search",
		Description: "Search for repositories by keyword.",
	}, t.HandleSearch)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// RepoListInput is the input for repo_list.
type RepoListInput struct {
	Limit int `json:"limit,omitempty"`
}

// RepoGetInput is the input for repo_get.
type RepoGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// RepoCreateInput is the input for repo_create.
type RepoCreateInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Private     bool   `json:"private,omitempty"`
	AutoInit    bool   `json:"auto_init,omitempty"`
}

// RepoSearchInput is the input for repo_search.
type RepoSearchInput struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists repositories accessible to the authenticated user.
func (t *RepoTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in RepoListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit < 1 {
		limit = 20
	}
	repos, _, err := t.c.Gitea().ListMyRepos(gitea.ListReposOptions{
		ListOptions: gitea.ListOptions{PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list repos: %w", err)
	}
	return jsonResult(repos)
}

// HandleGet retrieves a single repository by owner and name.
func (t *RepoTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in RepoGetInput) (*mcp.CallToolResult, any, error) {
	repo, _, err := t.c.Gitea().GetRepo(in.Owner, in.Repo)
	if err != nil {
		return nil, nil, fmt.Errorf("get repo %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(repo)
}

// HandleCreate creates a new repository for the authenticated user.
func (t *RepoTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in RepoCreateInput) (*mcp.CallToolResult, any, error) {
	repo, _, err := t.c.Gitea().CreateRepo(gitea.CreateRepoOption{
		Name:        in.Name,
		Description: in.Description,
		Private:     in.Private,
		AutoInit:    in.AutoInit,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create repo %s: %w", in.Name, err)
	}
	return jsonResult(repo)
}

// HandleSearch searches for repositories by keyword.
func (t *RepoTools) HandleSearch(_ context.Context, _ *mcp.CallToolRequest, in RepoSearchInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit < 1 {
		limit = 20
	}
	repos, _, err := t.c.Gitea().SearchRepos(gitea.SearchRepoOptions{
		Keyword:     in.Query,
		ListOptions: gitea.ListOptions{PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("search repos %q: %w", in.Query, err)
	}
	return jsonResult(repos)
}
