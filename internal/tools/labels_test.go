package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestLabelList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/labels": []map[string]any{
			{"id": 1, "name": "bug", "color": "#d73a4a"},
			{"id": 2, "name": "enhancement", "color": "#a2eeef"},
		},
	})
	lt := tools.NewLabelTools(c)
	result, _, err := lt.HandleList(context.Background(), nil, tools.LabelListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "bug")
	assert.Contains(t, textOf(result), "enhancement")
}

func TestLabelCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/labels": map[string]any{
			"id": 3, "name": "feature", "color": "#0075ca",
		},
	})
	lt := tools.NewLabelTools(c)
	result, _, err := lt.HandleCreate(context.Background(), nil, tools.LabelCreateInput{
		Owner: "owner", Repo: "repo", Name: "feature", Color: "#0075ca",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "feature")
}

func TestLabelDelete(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"DELETE /api/v1/repos/owner/repo/labels/1": nil,
	})
	lt := tools.NewLabelTools(c)
	result, _, err := lt.HandleDelete(context.Background(), nil, tools.LabelDeleteInput{
		Owner: "owner", Repo: "repo", ID: 1,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "deleted")
}
