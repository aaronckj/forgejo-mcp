package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestMilestoneList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/milestones": []map[string]any{
			{"id": 1, "title": "v1.0", "state": "open"},
			{"id": 2, "title": "v2.0", "state": "open"},
		},
	})
	mt := tools.NewMilestoneTools(c)
	result, _, err := mt.HandleList(context.Background(), nil, tools.MilestoneListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v1.0")
	assert.Contains(t, textOf(result), "v2.0")
}

func TestMilestoneCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/milestones": map[string]any{
			"id": 3, "title": "v3.0", "state": "open",
		},
	})
	mt := tools.NewMilestoneTools(c)
	result, _, err := mt.HandleCreate(context.Background(), nil, tools.MilestoneCreateInput{
		Owner: "owner", Repo: "repo", Title: "v3.0",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v3.0")
}

func TestMilestoneCreateWithDeadline(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/milestones": map[string]any{
			"id": 4, "title": "v4.0", "state": "open",
		},
	})
	mt := tools.NewMilestoneTools(c)
	result, _, err := mt.HandleCreate(context.Background(), nil, tools.MilestoneCreateInput{
		Owner: "owner", Repo: "repo", Title: "v4.0", Deadline: "2024-12-31T00:00:00Z",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v4.0")
}

func TestMilestoneEdit(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PATCH /api/v1/repos/owner/repo/milestones/1": map[string]any{
			"id": 1, "title": "v1.0-updated", "state": "closed",
		},
	})
	mt := tools.NewMilestoneTools(c)
	result, _, err := mt.HandleEdit(context.Background(), nil, tools.MilestoneEditInput{
		Owner: "owner", Repo: "repo", ID: 1, Title: "v1.0-updated", State: "closed",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "v1.0-updated")
}
