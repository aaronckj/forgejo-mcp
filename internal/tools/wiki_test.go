package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestWikiList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/wiki/pages": []map[string]any{
			{"title": "Home", "last_commit": map[string]any{"message": "init"}},
			{"title": "Setup", "last_commit": map[string]any{"message": "docs"}},
		},
	})
	wt := tools.NewWikiTools(c)
	result, _, err := wt.HandleList(context.Background(), nil, tools.WikiListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	text := textOf(result)
	assert.Contains(t, text, "Home")
	assert.Contains(t, text, "Setup")
}

func TestWikiGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/wiki/page/Home": map[string]any{
			"title":           "Home",
			"content_base64":  "SGVsbG8gd29ybGQ=", // "Hello world"
		},
	})
	wt := tools.NewWikiTools(c)
	result, _, err := wt.HandleGet(context.Background(), nil, tools.WikiGetInput{
		Owner: "owner", Repo: "repo", PageName: "Home",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Home")
}

func TestWikiUpsertUpdate(t *testing.T) {
	// PATCH succeeds → update path.
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PATCH /api/v1/repos/owner/repo/wiki/page/Home": map[string]any{
			"title": "Home",
		},
	})
	wt := tools.NewWikiTools(c)
	result, _, err := wt.HandleUpsert(context.Background(), nil, tools.WikiUpsertInput{
		Owner: "owner", Repo: "repo", PageName: "Home",
		Content: "# Hello\nThis is the home page.",
		Message: "update home",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "Home")
}

func TestWikiUpsertCreate(t *testing.T) {
	// PATCH returns 404 → falls back to POST.
	srv, c := testutil.NewMockServer(t, testutil.Handler{
		// PATCH will fail (not in handler map → 404)
		"POST /api/v1/repos/owner/repo/wiki/new": map[string]any{
			"title": "NewPage",
		},
	})
	_ = srv
	wt := tools.NewWikiTools(c)
	result, _, err := wt.HandleUpsert(context.Background(), nil, tools.WikiUpsertInput{
		Owner: "owner", Repo: "repo", PageName: "NewPage",
		Content: "Some content",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "NewPage")
}

func TestWikiUpsertBothFail(t *testing.T) {
	// Neither PATCH nor POST is registered → both return 404 → error expected.
	_, c := testutil.NewMockServer(t, testutil.Handler{})
	wt := tools.NewWikiTools(c)
	_, _, err := wt.HandleUpsert(context.Background(), nil, tools.WikiUpsertInput{
		Owner: "owner", Repo: "repo", PageName: "Ghost",
		Content: "nothing",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "upsert wiki page")
}
