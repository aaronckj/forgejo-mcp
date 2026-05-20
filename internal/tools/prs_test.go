package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestPRList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/pulls": []map[string]any{
			{"number": 1, "title": "First PR", "state": "open"},
			{"number": 2, "title": "Second PR", "state": "open"},
		},
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleList(context.Background(), nil, tools.PRListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "First PR")
	assert.Contains(t, textOf(result), "Second PR")
}

func TestPRGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/pulls/7": map[string]any{
			"number": 7, "title": "Fix the bug", "state": "open",
		},
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleGet(context.Background(), nil, tools.PRGetInput{
		Owner: "owner", Repo: "repo", Number: 7,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Fix the bug")
}

func TestPRCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/pulls": map[string]any{
			"number": 10, "title": "New feature", "state": "open",
		},
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleCreate(context.Background(), nil, tools.PRCreateInput{
		Owner: "owner", Repo: "repo", Title: "New feature", Head: "feature", Base: "main",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "New feature")
}

func TestPREdit(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PATCH /api/v1/repos/owner/repo/pulls/7": map[string]any{
			"number": 7, "title": "Updated title", "state": "closed",
		},
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleEdit(context.Background(), nil, tools.PREditInput{
		Owner: "owner", Repo: "repo", Number: 7, Title: "Updated title", State: "closed",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Updated title")
}

func TestPRMerge(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/pulls/7/merge": nil,
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleMerge(context.Background(), nil, tools.PRMergeInput{
		Owner: "owner", Repo: "repo", Number: 7, Strategy: "merge", Message: "Merge PR",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "7")
}

func TestPRCommentCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/issues/7/comments": map[string]any{
			"id": 300, "body": "Great PR!",
		},
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleCommentCreate(context.Background(), nil, tools.PRCommentCreateInput{
		Owner: "owner", Repo: "repo", Number: 7, Body: "Great PR!",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Great PR!")
}
