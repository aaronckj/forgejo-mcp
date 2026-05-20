package tools_test

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestFileGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/contents/README.md": map[string]any{
			"name":     "README.md",
			"path":     "README.md",
			"sha":      "abc123",
			"size":     11,
			"content":  base64.StdEncoding.EncodeToString([]byte("hello world")),
			"encoding": "base64",
		},
	})
	ft := tools.NewFileTools(c)
	result, _, err := ft.HandleGet(context.Background(), nil, tools.FileGetInput{
		Owner: "owner", Repo: "repo", Path: "README.md",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "hello world")
	assert.Contains(t, textOf(result), "abc123")
}

func TestFileList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/contents/": []map[string]any{
			{"name": "README.md", "path": "README.md", "type": "file"},
			{"name": "src", "path": "src", "type": "dir"},
		},
	})
	ft := tools.NewFileTools(c)
	result, _, err := ft.HandleList(context.Background(), nil, tools.FileListInput{
		Owner: "owner", Repo: "repo", Path: "",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "README.md")
	assert.Contains(t, textOf(result), "src")
}

func TestFileCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/contents/newfile.txt": map[string]any{
			"content": map[string]any{
				"name": "newfile.txt",
				"path": "newfile.txt",
				"sha":  "def456",
			},
		},
	})
	ft := tools.NewFileTools(c)
	result, _, err := ft.HandleCreate(context.Background(), nil, tools.FileCreateInput{
		Owner:   "owner",
		Repo:    "repo",
		Path:    "newfile.txt",
		Content: "hello",
		Message: "add newfile.txt",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "newfile.txt")
}

func TestFileUpdate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"PUT /api/v1/repos/owner/repo/contents/README.md": map[string]any{
			"content": map[string]any{
				"name": "README.md",
				"path": "README.md",
				"sha":  "ghi789",
			},
		},
	})
	ft := tools.NewFileTools(c)
	result, _, err := ft.HandleUpdate(context.Background(), nil, tools.FileUpdateInput{
		Owner:   "owner",
		Repo:    "repo",
		Path:    "README.md",
		Content: "updated content",
		Message: "update README",
		SHA:     "abc123",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "README.md")
}

func TestFileDelete(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"DELETE /api/v1/repos/owner/repo/contents/oldfile.txt": nil,
	})
	ft := tools.NewFileTools(c)
	result, _, err := ft.HandleDelete(context.Background(), nil, tools.FileDeleteInput{
		Owner:   "owner",
		Repo:    "repo",
		Path:    "oldfile.txt",
		Message: "remove oldfile.txt",
		SHA:     "abc123",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, textOf(result), "oldfile.txt")
}
