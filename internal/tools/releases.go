package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// ReleaseTools provides MCP tools for Forgejo release operations.
type ReleaseTools struct{ c *client.Client }

// NewReleaseTools creates a ReleaseTools bound to the given client.
func NewReleaseTools(c *client.Client) *ReleaseTools { return &ReleaseTools{c: c} }

// Register adds all release-related tools to the MCP server.
func (t *ReleaseTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "release_list",
		Description: "List releases in a repository.",
	}, t.HandleList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "release_create",
		Description: "Create a new release in a repository.",
	}, t.HandleCreate)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "release_edit",
		Description: "Edit an existing release (tag name, title, body, draft/prerelease flags).",
	}, t.HandleEdit)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// ReleaseListInput is the input for release_list.
type ReleaseListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Limit int    `json:"limit,omitempty"`
}

// ReleaseCreateInput is the input for release_create.
type ReleaseCreateInput struct {
	Owner        string `json:"owner"`
	Repo         string `json:"repo"`
	TagName      string `json:"tag_name"`
	Title        string `json:"title,omitempty"`
	Note         string `json:"body,omitempty"`
	IsDraft      bool   `json:"is_draft,omitempty"`
	IsPrerelease bool   `json:"is_prerelease,omitempty"`
}

// ReleaseEditInput is the input for release_edit.
type ReleaseEditInput struct {
	Owner        string `json:"owner"`
	Repo         string `json:"repo"`
	ID           int64  `json:"id"`
	TagName      string `json:"tag_name,omitempty"`
	Title        string `json:"title,omitempty"`
	Note         string `json:"body,omitempty"`
	IsDraft      *bool  `json:"is_draft,omitempty"`
	IsPrerelease *bool  `json:"is_prerelease,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists releases in a repository.
func (t *ReleaseTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in ReleaseListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit < 1 {
		limit = 20
	}
	releases, _, err := t.c.Gitea().ListReleases(in.Owner, in.Repo, gitea.ListReleasesOptions{
		ListOptions: gitea.ListOptions{PageSize: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list releases %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(releases)
}

// HandleCreate creates a new release in a repository.
func (t *ReleaseTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in ReleaseCreateInput) (*mcp.CallToolResult, any, error) {
	release, _, err := t.c.Gitea().CreateRelease(in.Owner, in.Repo, gitea.CreateReleaseOption{
		TagName:      in.TagName,
		Title:        in.Title,
		Note:         in.Note,
		IsDraft:      in.IsDraft,
		IsPrerelease: in.IsPrerelease,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create release %s/%s %q: %w", in.Owner, in.Repo, in.TagName, err)
	}
	return jsonResult(release)
}

// HandleEdit edits an existing release.
func (t *ReleaseTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in ReleaseEditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditReleaseOption{
		TagName:      in.TagName,
		Title:        in.Title,
		Note:         in.Note,
		IsDraft:      in.IsDraft,
		IsPrerelease: in.IsPrerelease,
	}
	release, _, err := t.c.Gitea().EditRelease(in.Owner, in.Repo, in.ID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit release %s/%s id=%d: %w", in.Owner, in.Repo, in.ID, err)
	}
	return jsonResult(release)
}
