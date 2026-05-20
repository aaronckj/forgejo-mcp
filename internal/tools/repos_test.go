package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestRepoList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/user/repos": []map[string]any{
			{"name": "my-repo", "full_name": "user/my-repo"},
			{"name": "other-repo", "full_name": "user/other-repo"},
		},
	})
	rt := tools.NewRepoTools(c)
	result, _, err := rt.HandleList(context.Background(), nil, tools.RepoListInput{})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "my-repo")
	assert.Contains(t, textOf(result), "other-repo")
}

func TestRepoGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/my-repo": map[string]any{
			"name": "my-repo", "full_name": "owner/my-repo", "description": "A test repo",
		},
	})
	rt := tools.NewRepoTools(c)
	result, _, err := rt.HandleGet(context.Background(), nil, tools.RepoGetInput{
		Owner: "owner", Repo: "my-repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "my-repo")
	assert.Contains(t, textOf(result), "A test repo")
}

func TestRepoCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/user/repos": map[string]any{
			"name": "new-repo", "full_name": "user/new-repo", "private": false,
		},
	})
	rt := tools.NewRepoTools(c)
	result, _, err := rt.HandleCreate(context.Background(), nil, tools.RepoCreateInput{
		Name: "new-repo", Description: "My new repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "new-repo")
}

func TestRepoSearch(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/search": map[string]any{
			"data": []map[string]any{
				{"name": "forgejo-mcp", "full_name": "owner/forgejo-mcp"},
			},
			"ok": true,
		},
	})
	rt := tools.NewRepoTools(c)
	result, _, err := rt.HandleSearch(context.Background(), nil, tools.RepoSearchInput{
		Query: "forgejo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "forgejo-mcp")
}
