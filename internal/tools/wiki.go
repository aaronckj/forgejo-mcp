package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// WikiTools provides MCP tools for Forgejo wiki operations.
// Wiki endpoints are not in the SDK, so raw HTTP is used.
type WikiTools struct{ c *client.Client }

// NewWikiTools creates a WikiTools bound to the given client.
func NewWikiTools(c *client.Client) *WikiTools { return &WikiTools{c: c} }

// Register adds all wiki-related tools to the MCP server.
func (t *WikiTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "wiki_list",
		Description: "List wiki pages in a repository.",
	}, t.HandleList)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "wiki_get",
		Description: "Get a wiki page by name.",
	}, t.HandleGet)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "wiki_upsert",
		Description: "Create or update a wiki page. Tries to update an existing page first; creates it if it does not exist.",
	}, t.HandleUpsert)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// WikiListInput is the input for wiki_list.
type WikiListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}

// WikiGetInput is the input for wiki_get.
type WikiGetInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	PageName string `json:"page_name"`
}

// WikiUpsertInput is the input for wiki_upsert.
type WikiUpsertInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	PageName string `json:"page_name"`
	Content  string `json:"content"`
	Message  string `json:"message,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleList lists wiki pages for a repository.
func (t *WikiTools) HandleList(ctx context.Context, _ *mcp.CallToolRequest, in WikiListInput) (*mcp.CallToolResult, any, error) {
	path := fmt.Sprintf("/repos/%s/%s/wiki/pages", in.Owner, in.Repo)
	var result any
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("list wiki pages %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(result)
}

// HandleGet retrieves a single wiki page by name.
func (t *WikiTools) HandleGet(ctx context.Context, _ *mcp.CallToolRequest, in WikiGetInput) (*mcp.CallToolResult, any, error) {
	path := fmt.Sprintf("/repos/%s/%s/wiki/page/%s", in.Owner, in.Repo, in.PageName)
	var result any
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("get wiki page %s/%s/%s: %w", in.Owner, in.Repo, in.PageName, err)
	}
	return jsonResult(result)
}

// HandleUpsert creates or updates a wiki page.
// It first attempts PATCH (update); if that fails it falls back to POST (create).
func (t *WikiTools) HandleUpsert(ctx context.Context, _ *mcp.CallToolRequest, in WikiUpsertInput) (*mcp.CallToolResult, any, error) {
	contentB64 := base64.StdEncoding.EncodeToString([]byte(in.Content))
	msg := in.Message
	if msg == "" {
		msg = "Update " + in.PageName
	}

	// Try PATCH first (update existing page).
	patchPath := fmt.Sprintf("/repos/%s/%s/wiki/page/%s", in.Owner, in.Repo, in.PageName)
	patchBody, err := json.Marshal(map[string]string{
		"title":           in.PageName,
		"content_base64":  contentB64,
		"message":         msg,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("marshal wiki patch body: %w", err)
	}

	var result any
	patchErr := t.c.RawPatch(ctx, patchPath, bytes.NewReader(patchBody), &result)
	if patchErr == nil {
		return jsonResult(result)
	}

	// PATCH failed — try POST (create new page).
	postPath := fmt.Sprintf("/repos/%s/%s/wiki/new", in.Owner, in.Repo)
	postBody, err := json.Marshal(map[string]string{
		"title":          in.PageName,
		"content_base64": contentB64,
		"message":        msg,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("marshal wiki post body: %w", err)
	}

	var createResult any
	if postErr := t.c.RawPost(ctx, postPath, bytes.NewReader(postBody), &createResult); postErr != nil {
		// Return the original PATCH error since it is more informative.
		return nil, nil, fmt.Errorf("upsert wiki page %s/%s/%s (patch: %v, create: %w)", in.Owner, in.Repo, in.PageName, patchErr, postErr)
	}
	return jsonResult(createResult)
}
