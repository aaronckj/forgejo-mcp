package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

// Actions SDK methods require Forgejo >= 1.26.0 (runs) or >= 1.25.0 (workflows).
// Use a version that satisfies all of them.
const actionsVersion = "1.26.0"

func TestActionRunList(t *testing.T) {
	_, c := testutil.NewMockServerWithVersion(t, actionsVersion, testutil.Handler{
		"GET /api/v1/repos/owner/repo/actions/runs": map[string]any{
			"workflow_runs": []map[string]any{
				{"id": 1, "status": "completed", "conclusion": "success"},
				{"id": 2, "status": "in_progress", "conclusion": ""},
			},
			"total_count": 2,
		},
	})
	at := tools.NewActionTools(c)
	result, _, err := at.HandleRunList(context.Background(), nil, tools.ActionRunListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	text := textOf(result)
	assert.Contains(t, text, "completed")
	assert.Contains(t, text, "in_progress")
}

func TestActionRunListWithStatus(t *testing.T) {
	_, c := testutil.NewMockServerWithVersion(t, actionsVersion, testutil.Handler{
		"GET /api/v1/repos/owner/repo/actions/runs": map[string]any{
			"workflow_runs": []map[string]any{
				{"id": 3, "status": "failure", "conclusion": "failure"},
			},
			"total_count": 1,
		},
	})
	at := tools.NewActionTools(c)
	result, _, err := at.HandleRunList(context.Background(), nil, tools.ActionRunListInput{
		Owner: "owner", Repo: "repo", Status: "failure",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "failure")
}

func TestActionRunGet(t *testing.T) {
	_, c := testutil.NewMockServerWithVersion(t, actionsVersion, testutil.Handler{
		"GET /api/v1/repos/owner/repo/actions/runs/42": map[string]any{
			"id": 42, "status": "completed", "conclusion": "success",
		},
	})
	at := tools.NewActionTools(c)
	result, _, err := at.HandleRunGet(context.Background(), nil, tools.ActionRunGetInput{
		Owner: "owner", Repo: "repo", RunID: 42,
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "success")
}

func TestActionWorkflowList(t *testing.T) {
	_, c := testutil.NewMockServerWithVersion(t, actionsVersion, testutil.Handler{
		"GET /api/v1/repos/owner/repo/actions/workflows": map[string]any{
			"workflows": []map[string]any{
				{"id": "ci.yml", "name": "CI", "state": "active"},
				{"id": "release.yml", "name": "Release", "state": "active"},
			},
			"total_count": 2,
		},
	})
	at := tools.NewActionTools(c)
	result, _, err := at.HandleWorkflowList(context.Background(), nil, tools.ActionWorkflowListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	text := textOf(result)
	assert.Contains(t, text, "ci.yml")
	assert.Contains(t, text, "Release")
}

func TestActionWorkflowTrigger(t *testing.T) {
	_, c := testutil.NewMockServerWithVersion(t, actionsVersion, testutil.Handler{
		"POST /api/v1/repos/owner/repo/actions/workflows/ci.yml/dispatches": map[string]any{
			"workflow_run_id": 99,
			"run_url":         "https://example.com/runs/99",
			"html_url":        "https://example.com/runs/99",
		},
	})
	at := tools.NewActionTools(c)
	result, _, err := at.HandleWorkflowTrigger(context.Background(), nil, tools.ActionWorkflowTriggerInput{
		Owner:      "owner",
		Repo:       "repo",
		WorkflowID: "ci.yml",
		Ref:        "main",
		Inputs:     map[string]string{"env": "production"},
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	// Response contains run details or confirmation message
	assert.NotEmpty(t, textOf(result))
}
