package tools

import (
	"context"
	"encoding/base64"
	"fmt"

	gitea "code.gitea.io/sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// FileTools provides MCP tools for Forgejo file/content operations.
type FileTools struct{ c *client.Client }

// NewFileTools creates a FileTools bound to the given client.
func NewFileTools(c *client.Client) *FileTools { return &FileTools{c: c} }

// Register adds all file-related tools to the MCP server.
func (t *FileTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "file_get", Description: "Get file contents"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "file_list", Description: "List directory contents"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "file_create", Description: "Create a file"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "file_update", Description: "Update a file (requires current SHA)"}, t.HandleUpdate)
	mcp.AddTool(s, &mcp.Tool{Name: "file_delete", Description: "Delete a file (requires current SHA)"}, t.HandleDelete)
}

// ---------------------------------------------------------------------------
// Input types
// ---------------------------------------------------------------------------

// FileGetInput is the input for file_get.
type FileGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Path  string `json:"path"`
	Ref   string `json:"ref,omitempty"`
}

// FileListInput is the input for file_list.
type FileListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Path  string `json:"path,omitempty"`
	Ref   string `json:"ref,omitempty"`
}

// FileCreateInput is the input for file_create.
type FileCreateInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Content string `json:"content"` // plain text
	Message string `json:"message"`
	Branch  string `json:"branch,omitempty"`
}

// FileUpdateInput is the input for file_update.
type FileUpdateInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Content string `json:"content"` // plain text
	Message string `json:"message"`
	SHA     string `json:"sha"` // required: current blob SHA
	Branch  string `json:"branch,omitempty"`
}

// FileDeleteInput is the input for file_delete.
type FileDeleteInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Message string `json:"message"`
	SHA     string `json:"sha"` // required
	Branch  string `json:"branch,omitempty"`
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// HandleGet retrieves the contents of a file.
func (t *FileTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in FileGetInput) (*mcp.CallToolResult, any, error) {
	fc, _, err := t.c.Gitea().GetContents(in.Owner, in.Repo, in.Ref, in.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("get file %s/%s:%s: %w", in.Owner, in.Repo, in.Path, err)
	}
	result := map[string]any{
		"name": fc.Name,
		"path": fc.Path,
		"sha":  fc.SHA,
		"size": fc.Size,
	}
	if fc.Content != nil {
		decoded, decErr := base64.StdEncoding.DecodeString(*fc.Content)
		if decErr != nil {
			result["content"] = *fc.Content // return raw if not decodable
		} else {
			result["content"] = string(decoded)
		}
	}
	return jsonResult(result)
}

// HandleList lists the contents of a directory.
func (t *FileTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in FileListInput) (*mcp.CallToolResult, any, error) {
	entries, _, err := t.c.Gitea().ListContents(in.Owner, in.Repo, in.Ref, in.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("list dir %s/%s:%s: %w", in.Owner, in.Repo, in.Path, err)
	}
	return jsonResult(entries)
}

// HandleCreate creates a new file in the repository.
func (t *FileTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in FileCreateInput) (*mcp.CallToolResult, any, error) {
	resp, _, err := t.c.Gitea().CreateFile(in.Owner, in.Repo, in.Path, gitea.CreateFileOptions{
		FileOptions: gitea.FileOptions{Message: in.Message, BranchName: in.Branch},
		Content:     base64.StdEncoding.EncodeToString([]byte(in.Content)),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create file %s/%s:%s: %w", in.Owner, in.Repo, in.Path, err)
	}
	return jsonResult(resp)
}

// HandleUpdate updates an existing file in the repository.
func (t *FileTools) HandleUpdate(_ context.Context, _ *mcp.CallToolRequest, in FileUpdateInput) (*mcp.CallToolResult, any, error) {
	resp, _, err := t.c.Gitea().UpdateFile(in.Owner, in.Repo, in.Path, gitea.UpdateFileOptions{
		FileOptions: gitea.FileOptions{Message: in.Message, BranchName: in.Branch},
		SHA:         in.SHA,
		Content:     base64.StdEncoding.EncodeToString([]byte(in.Content)),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("update file %s/%s:%s: %w", in.Owner, in.Repo, in.Path, err)
	}
	return jsonResult(resp)
}

// HandleDelete deletes a file from the repository.
func (t *FileTools) HandleDelete(_ context.Context, _ *mcp.CallToolRequest, in FileDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteFile(in.Owner, in.Repo, in.Path, gitea.DeleteFileOptions{
		FileOptions: gitea.FileOptions{Message: in.Message, BranchName: in.Branch},
		SHA:         in.SHA,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("delete file %s/%s:%s: %w", in.Owner, in.Repo, in.Path, err)
	}
	return textResult(fmt.Sprintf("deleted %s", in.Path)), nil, nil
}
