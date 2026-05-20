package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestReleaseList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/releases": []map[string]any{
			{"id": 1, "tag_name": "v1.0.0", "name": "Release 1.0"},
			{"id": 2, "tag_name": "v2.0.0", "name": "Release 2.0"},
		},
	})
	rt := tools.NewReleaseTools(c)
	result, _, err := rt.HandleList(context.Background(), nil, tools.ReleaseListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v1.0.0")
	assert.Contains(t, textOf(result), "v2.0.0")
}

func TestReleaseCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/releases": map[string]any{
			"id": 3, "tag_name": "v3.0.0", "name": "Release 3.0", "body": "New release notes",
		},
	})
	rt := tools.NewReleaseTools(c)
	result, _, err := rt.HandleCreate(context.Background(), nil, tools.ReleaseCreateInput{
		Owner: "owner", Repo: "repo", TagName: "v3.0.0", Title: "Release 3.0", Note: "New release notes",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v3.0.0")
}

func TestReleaseEdit(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PATCH /api/v1/repos/owner/repo/releases/1": map[string]any{
			"id": 1, "tag_name": "v1.0.1", "name": "Release 1.0.1",
		},
	})
	rt := tools.NewReleaseTools(c)
	result, _, err := rt.HandleEdit(context.Background(), nil, tools.ReleaseEditInput{
		Owner: "owner", Repo: "repo", ID: 1, TagName: "v1.0.1", Title: "Release 1.0.1",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v1.0.1")
}
