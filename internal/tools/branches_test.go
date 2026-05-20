package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestBranchList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/branches": []map[string]any{
			{"name": "main"},
			{"name": "develop"},
		},
	})
	bt := tools.NewBranchTools(c)
	result, _, err := bt.HandleList(context.Background(), nil, tools.BranchListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "main")
	assert.Contains(t, textOf(result), "develop")
}

func TestBranchGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/branches/main": map[string]any{
			"name": "main",
		},
	})
	bt := tools.NewBranchTools(c)
	result, _, err := bt.HandleGet(context.Background(), nil, tools.BranchGetInput{
		Owner: "owner", Repo: "repo", Branch: "main",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "main")
}

func TestBranchCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/branches": map[string]any{
			"name": "feature/new",
		},
	})
	bt := tools.NewBranchTools(c)
	result, _, err := bt.HandleCreate(context.Background(), nil, tools.BranchCreateInput{
		Owner: "owner", Repo: "repo", Name: "feature/new", OldName: "main",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "feature/new")
}

func TestBranchDelete(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"DELETE /api/v1/repos/owner/repo/branches/old-branch": map[string]any{},
	})
	bt := tools.NewBranchTools(c)
	result, _, err := bt.HandleDelete(context.Background(), nil, tools.BranchDeleteInput{
		Owner: "owner", Repo: "repo", Branch: "old-branch",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "old-branch")
}
