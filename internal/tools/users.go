package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// UserTools provides MCP tools for Forgejo user operations.
type UserTools struct{ c *client.Client }

// NewUserTools creates a UserTools bound to the given client.
func NewUserTools(c *client.Client) *UserTools { return &UserTools{c: c} }

// Register adds all user-related tools to the MCP server.
func (t *UserTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "user_me",
		Description: "Get the profile of the authenticated user.",
	}, t.HandleMe)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "user_search",
		Description: "Search for users by keyword.",
	}, t.HandleSearch)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// UserMeInput is the input for user_me (no parameters needed).
type UserMeInput struct{}

// UserSearchInput is the input for user_search.
type UserSearchInput struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleMe returns the authenticated user's profile.
func (t *UserTools) HandleMe(_ context.Context, _ *mcp.CallToolRequest, _ UserMeInput) (*mcp.CallToolResult, any, error) {
	user, _, err := t.c.Gitea().GetMyUserInfo()
	if err != nil {
		return nil, nil, fmt.Errorf("get my user info: %w", err)
	}
	return jsonResult(user)
}

// HandleSearch searches for users by keyword.
func (t *UserTools) HandleSearch(_ context.Context, _ *mcp.CallToolRequest, in UserSearchInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit < 1 {
		limit = 20
	}
	users, _, err := t.c.Gitea().SearchUsers(gitea.SearchUsersOption{
		KeyWord:     in.Query,
		ListOptions: gitea.ListOptions{PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("search users %q: %w", in.Query, err)
	}
	return jsonResult(users)
}
