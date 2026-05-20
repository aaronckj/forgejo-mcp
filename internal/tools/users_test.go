package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestUserMe(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/user": map[string]any{
			"login": "testuser", "id": 1, "email": "test@example.com",
		},
	})
	ut := tools.NewUserTools(c)
	result, _, err := ut.HandleMe(context.Background(), nil, tools.UserMeInput{})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "testuser")
}

func TestUserSearch(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/users/search": map[string]any{
			"data": []map[string]any{
				{"login": "alice", "id": 10},
				{"login": "bob", "id": 11},
			},
			"ok": true,
		},
	})
	ut := tools.NewUserTools(c)
	result, _, err := ut.HandleSearch(context.Background(), nil, tools.UserSearchInput{
		Query: "alice",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "alice")
}
