package tools_test

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

// textOf extracts the text from the first content item of a CallToolResult.
func textOf(r *mcp.CallToolResult) string {
	if r == nil || len(r.Content) == 0 {
		return ""
	}
	if tc, ok := r.Content[0].(*mcp.TextContent); ok {
		return tc.Text
	}
	return ""
}

func TestIssueList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/issues": []map[string]any{
			{"number": 1, "title": "First bug", "state": "open"},
			{"number": 2, "title": "Second bug", "state": "open"},
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleList(context.Background(), nil, tools.IssueListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "First bug")
	assert.Contains(t, textOf(result), "Second bug")
}

func TestIssueGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/issues/42": map[string]any{
			"number": 42, "title": "A specific issue", "state": "open",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleGet(context.Background(), nil, tools.IssueGetInput{
		Owner: "owner", Repo: "repo", Index: 42,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "A specific issue")
}

func TestIssueCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/issues": map[string]any{
			"number": 10, "title": "New issue", "state": "open",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleCreate(context.Background(), nil, tools.IssueCreateInput{
		Owner: "owner", Repo: "repo", Title: "New issue", Body: "Some body",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "New issue")
}

func TestIssueEdit(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PATCH /api/v1/repos/owner/repo/issues/5": map[string]any{
			"number": 5, "title": "Updated title", "state": "closed",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleEdit(context.Background(), nil, tools.IssueEditInput{
		Owner: "owner", Repo: "repo", Index: 5, Title: "Updated title", State: "closed",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Updated title")
}

func TestIssueCommentList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/issues/3/comments": []map[string]any{
			{"id": 100, "body": "First comment"},
			{"id": 101, "body": "Second comment"},
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleCommentList(context.Background(), nil, tools.IssueCommentListInput{
		Owner: "owner", Repo: "repo", Index: 3,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "First comment")
}

func TestIssueCommentCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/issues/3/comments": map[string]any{
			"id": 200, "body": "Hello world",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleCommentCreate(context.Background(), nil, tools.IssueCommentCreateInput{
		Owner: "owner", Repo: "repo", Index: 3, Body: "Hello world",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Hello world")
}

func TestIssueCommentEdit(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PATCH /api/v1/repos/owner/repo/issues/comments/200": map[string]any{
			"id": 200, "body": "Edited comment",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleCommentEdit(context.Background(), nil, tools.IssueCommentEditInput{
		Owner: "owner", Repo: "repo", CommentID: 200, Body: "Edited comment",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Edited comment")
}

func TestIssueCommentDelete(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"DELETE /api/v1/repos/owner/repo/issues/comments/200": nil,
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleCommentDelete(context.Background(), nil, tools.IssueCommentDeleteInput{
		Owner: "owner", Repo: "repo", CommentID: 200,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "deleted")
}

func TestIssueDepAdd(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/issues/1/dependencies": map[string]any{
			"number": 1, "title": "Parent issue",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleDepAdd(context.Background(), nil, tools.IssueDepInput{
		Owner: "owner", Repo: "repo", Index: 1, DepNumber: 2,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "dependency added")
}

func TestIssueDepRemove(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"DELETE /api/v1/repos/owner/repo/issues/1/dependencies": nil,
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleDepRemove(context.Background(), nil, tools.IssueDepInput{
		Owner: "owner", Repo: "repo", Index: 1, DepNumber: 2,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "dependency removed")
}
