# forgejo-mcp Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a production-ready Forgejo MCP server in Go with ~47 tools across 11 domains, distributable via GitHub releases and `go install`.

**Architecture:** Official MCP Go SDK v1.2.0 for protocol; gitea-go-sdk v0.22 for ~70% of API calls; raw `net/http` for Actions, Wiki, and issue dependencies. Cobra CLI with `serve --transport stdio|http` subcommand.

**Tech Stack:** Go 1.22+, `github.com/modelcontextprotocol/go-sdk` v1.2.0, `code.gitea.io/gitea-go-sdk/gitea` v0.22, `github.com/spf13/cobra` v1.8, goreleaser v2.

---

## File Map

| File | Responsibility |
|------|---------------|
| `cmd/forgejo-mcp/main.go` | Cobra CLI entry point |
| `internal/client/client.go` | Forgejo API client (gitea-go-sdk + raw HTTP) |
| `internal/server/server.go` | Build and return `*mcp.Server` with all tools registered |
| `internal/tools/issues.go` | 10 issue tools |
| `internal/tools/prs.go` | 6 PR tools |
| `internal/tools/files.go` | 5 file tools |
| `internal/tools/branches.go` | 4 branch tools |
| `internal/tools/repos.go` | 4 repo tools |
| `internal/tools/labels.go` | 3 label tools |
| `internal/tools/milestones.go` | 3 milestone tools |
| `internal/tools/releases.go` | 3 release tools |
| `internal/tools/actions.go` | 4 Actions tools (raw HTTP) |
| `internal/tools/wiki.go` | 3 wiki tools (raw HTTP) |
| `internal/tools/users.go` | 2 user tools |
| `internal/testutil/mock.go` | Shared httptest mock server helpers |
| `internal/tools/*_test.go` | Per-domain unit tests |
| `.goreleaser.yaml` | Binary release config |
| `.forgejo/workflows/ci.yaml` | CI on git.splendidus.live |

---

## Task 1: Project scaffold

**Files:**
- Create: `go.mod`
- Create: `cmd/forgejo-mcp/main.go`
- Create: `internal/client/client.go` (stub)

- [ ] **Step 1: Create directory tree**

```bash
cd /home/aaron/projects/forgejo-mcp
mkdir -p cmd/forgejo-mcp internal/client internal/server \
  internal/tools internal/testutil \
  internal/transport .forgejo/workflows
```

- [ ] **Step 2: Write go.mod**

```
module github.com/aaronckjarrett/forgejo-mcp

go 1.22

require (
    code.gitea.io/gitea-go-sdk/gitea v0.22.0
    github.com/modelcontextprotocol/go-sdk v1.2.0
    github.com/spf13/cobra v1.8.1
    github.com/stretchr/testify v1.9.0
)
```

- [ ] **Step 3: Fetch dependencies**

```bash
cd /home/aaron/projects/forgejo-mcp
go mod tidy
```

Expected: `go.sum` created, no errors.

- [ ] **Step 4: Write cmd/forgejo-mcp/main.go stub**

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	flagURL       string
	flagToken     string
	flagTransport string
	flagAddress   string
	flagDebug     bool
)

func main() {
	root := &cobra.Command{
		Use:   "forgejo-mcp",
		Short: "MCP server for Forgejo",
	}

	serve := &cobra.Command{
		Use:   "serve",
		Short: "Start the MCP server",
		RunE:  runServe,
	}

	serve.Flags().StringVar(&flagURL, "url", os.Getenv("FORGEJO_URL"), "Forgejo base URL")
	serve.Flags().StringVar(&flagToken, "token", os.Getenv("FORGEJO_TOKEN"), "Forgejo API token")
	serve.Flags().StringVar(&flagTransport, "transport", "stdio", "Transport: stdio or http")
	serve.Flags().StringVar(&flagAddress, "address", ":8080", "HTTP bind address")
	serve.Flags().BoolVar(&flagDebug, "debug", false, "Enable debug logging")

	root.AddCommand(serve)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServe(cmd *cobra.Command, args []string) error {
	if flagURL == "" {
		return fmt.Errorf("--url or FORGEJO_URL required")
	}
	if flagToken == "" {
		return fmt.Errorf("--token or FORGEJO_TOKEN required")
	}
	_ = context.Background()
	return fmt.Errorf("not yet implemented")
}
```

- [ ] **Step 5: Verify compiles**

```bash
cd /home/aaron/projects/forgejo-mcp && go build ./...
```

Expected: exits 0.

- [ ] **Step 6: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add .
git commit -m "feat: project scaffold with cobra CLI stub"
```

---

## Task 2: Forgejo client

**Files:**
- Create: `internal/client/client.go`
- Create: `internal/client/client_test.go`

- [ ] **Step 1: Write the failing test**

```go
// internal/client/client_test.go
package client_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

func TestNewClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "test-token")
	require.NoError(t, err)
	assert.NotNil(t, c)
	assert.NotNil(t, c.Gitea())
}
```

- [ ] **Step 2: Run test — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/client/...
```

Expected: `client.New undefined`.

- [ ] **Step 3: Implement internal/client/client.go**

```go
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
)

// Client wraps gitea-go-sdk and a raw HTTP client for endpoints
// not supported by the SDK (Actions, Wiki, issue dependencies).
type Client struct {
	g    *gitea.Client
	base string
	tok  string
	http *http.Client
}

func New(baseURL, token string) (*Client, error) {
	g, err := gitea.NewClient(baseURL, gitea.SetToken(token))
	if err != nil {
		return nil, fmt.Errorf("create gitea client: %w", err)
	}
	return &Client{
		g:    g,
		base: baseURL,
		tok:  token,
		http: &http.Client{},
	}, nil
}

// Gitea returns the underlying gitea-go-sdk client.
func (c *Client) Gitea() *gitea.Client { return c.g }

// RawGet performs an authenticated GET to a Forgejo API path and
// decodes the JSON response into dst.
func (c *Client) RawGet(ctx context.Context, path string, dst any) error {
	return c.rawDo(ctx, http.MethodGet, path, nil, dst)
}

// RawPost performs an authenticated POST.
func (c *Client) RawPost(ctx context.Context, path string, body io.Reader, dst any) error {
	return c.rawDo(ctx, http.MethodPost, path, body, dst)
}

// RawDelete performs an authenticated DELETE.
func (c *Client) RawDelete(ctx context.Context, path string) error {
	return c.rawDo(ctx, http.MethodDelete, path, nil, nil)
}

func (c *Client) rawDo(ctx context.Context, method, path string, body io.Reader, dst any) error {
	url := c.base + "/api/v1" + path
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "token "+c.tok)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("http %s %s: %w", method, url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("forgejo %s %s: %d %s", method, path, resp.StatusCode, string(b))
	}
	if dst != nil && resp.StatusCode != http.StatusNoContent {
		return json.NewDecoder(resp.Body).Decode(dst)
	}
	return nil
}
```

- [ ] **Step 4: Run test — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/client/...
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/client/
git commit -m "feat: Forgejo API client with gitea-go-sdk and raw HTTP fallback"
```

---

## Task 3: MCP server core

**Files:**
- Create: `internal/server/server.go`

- [ ] **Step 1: Write internal/server/server.go**

```go
package server

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

const (
	name    = "forgejo-mcp"
	version = "0.1.0"
)

// New builds and returns an MCP server with all Forgejo tools registered.
func New(c *client.Client) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: name, Version: version}, nil)
	tools.Register(s, c)
	return s
}
```

- [ ] **Step 2: Write internal/tools/register.go stub**

```go
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// Register adds all tool domains to the MCP server.
func Register(s *mcp.Server, c *client.Client) {
	NewIssueTools(c).Register(s)
	NewPRTools(c).Register(s)
	NewFileTools(c).Register(s)
	NewBranchTools(c).Register(s)
	NewRepoTools(c).Register(s)
	NewLabelTools(c).Register(s)
	NewMilestoneTools(c).Register(s)
	NewReleaseTools(c).Register(s)
	NewActionTools(c).Register(s)
	NewWikiTools(c).Register(s)
	NewUserTools(c).Register(s)
}
```

- [ ] **Step 3: Add placeholder constructors so it compiles**

Create `internal/tools/placeholders.go` temporarily:

```go
package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type IssueTools struct{ c *client.Client }
func NewIssueTools(c *client.Client) *IssueTools { return &IssueTools{c: c} }
func (t *IssueTools) Register(s *mcp.Server) {}

type PRTools struct{ c *client.Client }
func NewPRTools(c *client.Client) *PRTools { return &PRTools{c: c} }
func (t *PRTools) Register(s *mcp.Server) {}

type FileTools struct{ c *client.Client }
func NewFileTools(c *client.Client) *FileTools { return &FileTools{c: c} }
func (t *FileTools) Register(s *mcp.Server) {}

type BranchTools struct{ c *client.Client }
func NewBranchTools(c *client.Client) *BranchTools { return &BranchTools{c: c} }
func (t *BranchTools) Register(s *mcp.Server) {}

type RepoTools struct{ c *client.Client }
func NewRepoTools(c *client.Client) *RepoTools { return &RepoTools{c: c} }
func (t *RepoTools) Register(s *mcp.Server) {}

type LabelTools struct{ c *client.Client }
func NewLabelTools(c *client.Client) *LabelTools { return &LabelTools{c: c} }
func (t *LabelTools) Register(s *mcp.Server) {}

type MilestoneTools struct{ c *client.Client }
func NewMilestoneTools(c *client.Client) *MilestoneTools { return &MilestoneTools{c: c} }
func (t *MilestoneTools) Register(s *mcp.Server) {}

type ReleaseTools struct{ c *client.Client }
func NewReleaseTools(c *client.Client) *ReleaseTools { return &ReleaseTools{c: c} }
func (t *ReleaseTools) Register(s *mcp.Server) {}

type ActionTools struct{ c *client.Client }
func NewActionTools(c *client.Client) *ActionTools { return &ActionTools{c: c} }
func (t *ActionTools) Register(s *mcp.Server) {}

type WikiTools struct{ c *client.Client }
func NewWikiTools(c *client.Client) *WikiTools { return &WikiTools{c: c} }
func (t *WikiTools) Register(s *mcp.Server) {}

type UserTools struct{ c *client.Client }
func NewUserTools(c *client.Client) *UserTools { return &UserTools{c: c} }
func (t *UserTools) Register(s *mcp.Server) {}
```

- [ ] **Step 4: Verify compiles**

```bash
cd /home/aaron/projects/forgejo-mcp && go build ./...
```

- [ ] **Step 5: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/server/ internal/tools/
git commit -m "feat: MCP server core with placeholder tool domains"
```

---

## Task 4: Test helpers

**Files:**
- Create: `internal/testutil/mock.go`

- [ ] **Step 1: Write internal/testutil/mock.go**

```go
package testutil

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

// Handler maps "METHOD /api/v1/path" → response body (JSON-encoded).
type Handler map[string]any

// NewMockServer starts an httptest server responding to the given routes.
// Keys are "METHOD /api/v1/path" (e.g. "GET /api/v1/repos/o/r/issues").
func NewMockServer(t *testing.T, routes Handler) (*httptest.Server, *client.Client) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		body, ok := routes[key]
		if !ok {
			// also try prefix match for paths with query params
			for k, v := range routes {
				if strings.HasPrefix(key, strings.SplitN(k, "?", 2)[0]) {
					body, ok = v, true
					break
				}
			}
		}
		if !ok {
			t.Logf("mock: unhandled %s", key)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(body); err != nil {
			t.Fatalf("mock encode: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	c, err := client.New(srv.URL, "test-token")
	require.NoError(t, err)
	return srv, c
}

// TextContent extracts the text from the first content item of a CallToolResult.
func TextContent(content []any) string {
	if len(content) == 0 {
		return ""
	}
	if m, ok := content[0].(map[string]any); ok {
		if t, ok := m["text"].(string); ok {
			return t
		}
	}
	return ""
}
```

- [ ] **Step 2: Verify compiles**

```bash
cd /home/aaron/projects/forgejo-mcp && go build ./...
```

- [ ] **Step 3: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/testutil/
git commit -m "feat: shared mock server test helper"
```

---

## Task 5: Issues tools

**Files:**
- Delete: `internal/tools/placeholders.go` (IssueTools section replaced)
- Create: `internal/tools/issues.go`
- Create: `internal/tools/issues_test.go`

- [ ] **Step 1: Write failing test**

```go
// internal/tools/issues_test.go
package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestIssueList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/issues": []map[string]any{
			{"number": 1, "title": "First bug", "state": "open"},
			{"number": 2, "title": "Second bug", "state": "open"},
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleList(context.Background(), nil, tools.IssueListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Contains(t, result.Content[0].Text, "First bug")
}

func TestIssueCreate(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"POST /api/v1/repos/owner/repo/issues": map[string]any{
			"number": 3, "title": "New issue", "state": "open",
		},
	})
	it := tools.NewIssueTools(c)
	result, _, err := it.HandleCreate(context.Background(), nil, tools.IssueCreateInput{
		Owner: "owner", Repo: "repo", Title: "New issue",
	})
	require.NoError(t, err)
	assert.Contains(t, result.Content[0].Text, "New issue")
}
```

- [ ] **Step 2: Run test — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... 2>&1 | head -20
```

- [ ] **Step 3: Implement internal/tools/issues.go**

```go
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type IssueTools struct{ c *client.Client }

func NewIssueTools(c *client.Client) *IssueTools { return &IssueTools{c: c} }

func (t *IssueTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "issue_list", Description: "List repository issues"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_get", Description: "Get a single issue"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_create", Description: "Create an issue"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_edit", Description: "Edit an issue"}, t.HandleEdit)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_comment_list", Description: "List issue comments"}, t.HandleCommentList)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_comment_create", Description: "Add a comment to an issue"}, t.HandleCommentCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_comment_edit", Description: "Edit an issue comment"}, t.HandleCommentEdit)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_comment_delete", Description: "Delete an issue comment"}, t.HandleCommentDelete)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_dep_add", Description: "Add issue dependency"}, t.HandleDepAdd)
	mcp.AddTool(s, &mcp.Tool{Name: "issue_dep_remove", Description: "Remove issue dependency"}, t.HandleDepRemove)
}

// --- Input types ---

type IssueListInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	State     string `json:"state,omitempty"`
	Labels    string `json:"labels,omitempty"`
	Milestone int64  `json:"milestone,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Offset    int    `json:"offset,omitempty"`
}

type IssueGetInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
}

type IssueCreateInput struct {
	Owner     string   `json:"owner"`
	Repo      string   `json:"repo"`
	Title     string   `json:"title"`
	Body      string   `json:"body,omitempty"`
	Labels    []int64  `json:"labels,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
}

type IssueEditInput struct {
	Owner     string   `json:"owner"`
	Repo      string   `json:"repo"`
	Number    int64    `json:"number"`
	Title     string   `json:"title,omitempty"`
	Body      string   `json:"body,omitempty"`
	State     string   `json:"state,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
	Milestone int64    `json:"milestone,omitempty"`
}

type IssueCommentListInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
}

type IssueCommentCreateInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
	Body   string `json:"body"`
}

type IssueCommentEditInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	CommentID int64  `json:"comment_id"`
	Body      string `json:"body"`
}

type IssueCommentDeleteInput struct {
	Owner     string `json:"owner"`
	Repo      string `json:"repo"`
	CommentID int64  `json:"comment_id"`
}

type IssueDepInput struct {
	Owner      string `json:"owner"`
	Repo       string `json:"repo"`
	Number     int64  `json:"number"`
	DepNumber  int64  `json:"dep_number"`
}

// --- Handlers ---

func (t *IssueTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in IssueListInput) (*mcp.CallToolResult, any, error) {
	state := gitea.StateOpen
	if in.State == "closed" {
		state = gitea.StateClosed
	} else if in.State == "all" {
		state = gitea.StateAll
	}
	limit := in.Limit
	if limit == 0 {
		limit = 15
	}
	issues, _, err := t.c.Gitea().ListRepoIssues(in.Owner, in.Repo, gitea.ListIssueOption{
		State:     state,
		ListOptions: gitea.ListOptions{Limit: limit, Page: in.Offset/limit + 1},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list issues: %w", err)
	}
	return jsonResult(issues)
}

func (t *IssueTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in IssueGetInput) (*mcp.CallToolResult, any, error) {
	issue, _, err := t.c.Gitea().GetIssue(in.Owner, in.Repo, in.Number)
	if err != nil {
		return nil, nil, fmt.Errorf("get issue #%d: %w", in.Number, err)
	}
	return jsonResult(issue)
}

func (t *IssueTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in IssueCreateInput) (*mcp.CallToolResult, any, error) {
	issue, _, err := t.c.Gitea().CreateIssue(in.Owner, in.Repo, gitea.CreateIssueOption{
		Title:     in.Title,
		Body:      in.Body,
		Assignees: in.Assignees,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create issue: %w", err)
	}
	return jsonResult(issue)
}

func (t *IssueTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in IssueEditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditIssueOption{
		Title: &in.Title,
		Body:  &in.Body,
	}
	if in.State == "closed" {
		s := gitea.StateClosed
		opt.State = &s
	}
	issue, _, err := t.c.Gitea().EditIssue(in.Owner, in.Repo, in.Number, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit issue #%d: %w", in.Number, err)
	}
	return jsonResult(issue)
}

func (t *IssueTools) HandleCommentList(_ context.Context, _ *mcp.CallToolRequest, in IssueCommentListInput) (*mcp.CallToolResult, any, error) {
	comments, _, err := t.c.Gitea().ListIssueComments(in.Owner, in.Repo, in.Number, gitea.ListIssueCommentOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("list comments: %w", err)
	}
	return jsonResult(comments)
}

func (t *IssueTools) HandleCommentCreate(_ context.Context, _ *mcp.CallToolRequest, in IssueCommentCreateInput) (*mcp.CallToolResult, any, error) {
	comment, _, err := t.c.Gitea().CreateIssueComment(in.Owner, in.Repo, in.Number, gitea.CreateIssueCommentOption{Body: in.Body})
	if err != nil {
		return nil, nil, fmt.Errorf("create comment: %w", err)
	}
	return jsonResult(comment)
}

func (t *IssueTools) HandleCommentEdit(_ context.Context, _ *mcp.CallToolRequest, in IssueCommentEditInput) (*mcp.CallToolResult, any, error) {
	comment, _, err := t.c.Gitea().EditIssueComment(in.Owner, in.Repo, in.CommentID, gitea.EditIssueCommentOption{Body: in.Body})
	if err != nil {
		return nil, nil, fmt.Errorf("edit comment: %w", err)
	}
	return jsonResult(comment)
}

func (t *IssueTools) HandleCommentDelete(_ context.Context, _ *mcp.CallToolRequest, in IssueCommentDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteIssueComment(in.Owner, in.Repo, in.CommentID)
	if err != nil {
		return nil, nil, fmt.Errorf("delete comment: %w", err)
	}
	return textResult("deleted"), nil, nil
}

func (t *IssueTools) HandleDepAdd(ctx context.Context, _ *mcp.CallToolRequest, in IssueDepInput) (*mcp.CallToolResult, any, error) {
	body, _ := json.Marshal(map[string]int64{"created_issue_id": in.DepNumber})
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies", in.Owner, in.Repo, in.Number)
	var result any
	if err := t.c.RawPost(ctx, path, bytes.NewReader(body), &result); err != nil {
		return nil, nil, fmt.Errorf("add dependency: %w", err)
	}
	return textResult("dependency added"), nil, nil
}

func (t *IssueTools) HandleDepRemove(ctx context.Context, _ *mcp.CallToolRequest, in IssueDepInput) (*mcp.CallToolResult, any, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/dependencies?dependency_issue_id=%d",
		in.Owner, in.Repo, in.Number, in.DepNumber)
	if err := t.c.RawDelete(ctx, path); err != nil {
		return nil, nil, fmt.Errorf("remove dependency: %w", err)
	}
	return textResult("dependency removed"), nil, nil
}

// --- Shared helpers (used by all tool files) ---

func jsonResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal result: %w", err)
	}
	return textResult(string(b)), nil, nil
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{{Type: mcp.ContentTypeText, Text: text}},
	}
}
```

- [ ] **Step 4: Remove IssueTools from placeholders.go**

Edit `internal/tools/placeholders.go` — delete the `IssueTools` block (lines defining `IssueTools`, `NewIssueTools`, and its `Register` method).

- [ ] **Step 5: Run tests — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestIssue -v
```

- [ ] **Step 6: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/tools/issues.go internal/tools/issues_test.go internal/tools/placeholders.go
git commit -m "feat: issues tools (list, get, create, edit, comments, deps)"
```

---

## Task 6: PR tools

**Files:**
- Create: `internal/tools/prs.go`
- Create: `internal/tools/prs_test.go`

- [ ] **Step 1: Write failing test**

```go
// internal/tools/prs_test.go
package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestPRList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/pulls": []map[string]any{
			{"number": 1, "title": "Add feature", "state": "open"},
		},
	})
	pt := tools.NewPRTools(c)
	result, _, err := pt.HandleList(context.Background(), nil, tools.PRListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	assert.Contains(t, result.Content[0].Text, "Add feature")
}
```

- [ ] **Step 2: Run test — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestPR 2>&1 | head -10
```

- [ ] **Step 3: Implement internal/tools/prs.go**

```go
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type PRTools struct{ c *client.Client }

func NewPRTools(c *client.Client) *PRTools { return &PRTools{c: c} }

func (t *PRTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "pr_list", Description: "List pull requests"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_get", Description: "Get a pull request"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_create", Description: "Create a pull request"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_edit", Description: "Edit a pull request"}, t.HandleEdit)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_merge", Description: "Merge a pull request"}, t.HandleMerge)
	mcp.AddTool(s, &mcp.Tool{Name: "pr_comment_create", Description: "Comment on a pull request"}, t.HandleCommentCreate)
}

type PRListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	State string `json:"state,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

type PRGetInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
}

type PRCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	Head  string `json:"head"`
	Base  string `json:"base"`
}

type PREditInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
	Title  string `json:"title,omitempty"`
	Body   string `json:"body,omitempty"`
	State  string `json:"state,omitempty"`
}

type PRMergeInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Number   int64  `json:"number"`
	Strategy string `json:"strategy,omitempty"` // merge|squash|rebase
	Message  string `json:"message,omitempty"`
}

type PRCommentCreateInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Number int64  `json:"number"`
	Body   string `json:"body"`
}

func (t *PRTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in PRListInput) (*mcp.CallToolResult, any, error) {
	state := gitea.StateOpen
	if in.State == "closed" {
		state = gitea.StateClosed
	} else if in.State == "all" {
		state = gitea.StateAll
	}
	limit := in.Limit
	if limit == 0 {
		limit = 15
	}
	prs, _, err := t.c.Gitea().ListRepoPullRequests(in.Owner, in.Repo, gitea.ListPullRequestsOptions{
		State:       state,
		ListOptions: gitea.ListOptions{Limit: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list PRs: %w", err)
	}
	return jsonResult(prs)
}

func (t *PRTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in PRGetInput) (*mcp.CallToolResult, any, error) {
	pr, _, err := t.c.Gitea().GetPullRequest(in.Owner, in.Repo, in.Number)
	if err != nil {
		return nil, nil, fmt.Errorf("get PR #%d: %w", in.Number, err)
	}
	return jsonResult(pr)
}

func (t *PRTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in PRCreateInput) (*mcp.CallToolResult, any, error) {
	pr, _, err := t.c.Gitea().CreatePullRequest(in.Owner, in.Repo, gitea.CreatePullRequestOption{
		Title: in.Title,
		Body:  in.Body,
		Head:  in.Head,
		Base:  in.Base,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create PR: %w", err)
	}
	return jsonResult(pr)
}

func (t *PRTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in PREditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditPullRequestOption{
		Title: in.Title,
		Body:  in.Body,
	}
	if in.State == "closed" {
		s := gitea.StateClosed
		opt.State = &s
	}
	pr, _, err := t.c.Gitea().EditPullRequest(in.Owner, in.Repo, in.Number, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit PR #%d: %w", in.Number, err)
	}
	return jsonResult(pr)
}

func (t *PRTools) HandleMerge(ctx context.Context, _ *mcp.CallToolRequest, in PRMergeInput) (*mcp.CallToolResult, any, error) {
	style := gitea.MergeStyleMerge
	switch in.Strategy {
	case "squash":
		style = gitea.MergeStyleSquash
	case "rebase":
		style = gitea.MergeStyleRebase
	}
	_, err := t.c.Gitea().MergePullRequest(in.Owner, in.Repo, in.Number, gitea.MergePullRequestOption{
		Style:   style,
		Message: in.Message,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("merge PR #%d: %w", in.Number, err)
	}
	return textResult(fmt.Sprintf("PR #%d merged", in.Number)), nil, nil
}

func (t *PRTools) HandleCommentCreate(ctx context.Context, _ *mcp.CallToolRequest, in PRCommentCreateInput) (*mcp.CallToolResult, any, error) {
	body, _ := json.Marshal(map[string]string{"body": in.Body})
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/comments", in.Owner, in.Repo, in.Number)
	var comment any
	if err := t.c.RawPost(ctx, path, bytes.NewReader(body), &comment); err != nil {
		return nil, nil, fmt.Errorf("pr comment: %w", err)
	}
	return jsonResult(comment)
}
```

- [ ] **Step 4: Remove PRTools from placeholders.go**

Delete the `PRTools` block from `internal/tools/placeholders.go`.

- [ ] **Step 5: Run tests — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestPR -v
```

- [ ] **Step 6: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/tools/prs.go internal/tools/prs_test.go internal/tools/placeholders.go
git commit -m "feat: PR tools (list, get, create, edit, merge, comment)"
```

---

## Task 7: File tools

**Files:**
- Create: `internal/tools/files.go`
- Create: `internal/tools/files_test.go`

- [ ] **Step 1: Write failing test**

```go
// internal/tools/files_test.go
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
	content := base64.StdEncoding.EncodeToString([]byte("hello world"))
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/contents/README.md": map[string]any{
			"name":    "README.md",
			"content": content,
			"sha":     "abc123",
		},
	})
	ft := tools.NewFileTools(c)
	result, _, err := ft.HandleGet(context.Background(), nil, tools.FileGetInput{
		Owner: "owner", Repo: "repo", Path: "README.md",
	})
	require.NoError(t, err)
	assert.Contains(t, result.Content[0].Text, "hello world")
}
```

- [ ] **Step 2: Run test — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestFile 2>&1 | head -10
```

- [ ] **Step 3: Implement internal/tools/files.go**

```go
package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type FileTools struct{ c *client.Client }

func NewFileTools(c *client.Client) *FileTools { return &FileTools{c: c} }

func (t *FileTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "file_get", Description: "Get file contents"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "file_list", Description: "List directory contents"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "file_create", Description: "Create a file"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "file_update", Description: "Update a file (requires current SHA)"}, t.HandleUpdate)
	mcp.AddTool(s, &mcp.Tool{Name: "file_delete", Description: "Delete a file (requires current SHA)"}, t.HandleDelete)
}

type FileGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Path  string `json:"path"`
	Ref   string `json:"ref,omitempty"`
}

type FileListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Path  string `json:"path,omitempty"`
	Ref   string `json:"ref,omitempty"`
}

type FileCreateInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Content string `json:"content"` // plain text; will be base64-encoded
	Message string `json:"message"`
	Branch  string `json:"branch,omitempty"`
}

type FileUpdateInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Content string `json:"content"` // plain text
	Message string `json:"message"`
	SHA     string `json:"sha"` // current blob SHA — required by Forgejo
	Branch  string `json:"branch,omitempty"`
}

type FileDeleteInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	Path    string `json:"path"`
	Message string `json:"message"`
	SHA     string `json:"sha"`
	Branch  string `json:"branch,omitempty"`
}

func (t *FileTools) HandleGet(ctx context.Context, _ *mcp.CallToolRequest, in FileGetInput) (*mcp.CallToolResult, any, error) {
	fc, _, err := t.c.Gitea().GetContents(in.Owner, in.Repo, in.Ref, in.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("get file %s: %w", in.Path, err)
	}
	// fc.Content is base64-encoded
	decoded, err := base64.StdEncoding.DecodeString(fc.Content)
	if err != nil {
		// return raw if decode fails (binary)
		return jsonResult(fc)
	}
	result := map[string]any{
		"name":    fc.Name,
		"path":    fc.Path,
		"sha":     fc.SHA,
		"content": string(decoded),
		"size":    fc.Size,
	}
	return jsonResult(result)
}

func (t *FileTools) HandleList(ctx context.Context, _ *mcp.CallToolRequest, in FileListInput) (*mcp.CallToolResult, any, error) {
	entries, _, err := t.c.Gitea().ListContents(in.Owner, in.Repo, in.Ref, in.Path)
	if err != nil {
		return nil, nil, fmt.Errorf("list %s: %w", in.Path, err)
	}
	return jsonResult(entries)
}

func (t *FileTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in FileCreateInput) (*mcp.CallToolResult, any, error) {
	resp, _, err := t.c.Gitea().CreateFile(in.Owner, in.Repo, in.Path, gitea.CreateFileOptions{
		FileOptions: gitea.FileOptions{
			Message:       in.Message,
			BranchName:    in.Branch,
			NewBranchName: "",
		},
		Content: base64.StdEncoding.EncodeToString([]byte(in.Content)),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create file %s: %w", in.Path, err)
	}
	return jsonResult(resp)
}

func (t *FileTools) HandleUpdate(ctx context.Context, _ *mcp.CallToolRequest, in FileUpdateInput) (*mcp.CallToolResult, any, error) {
	body, _ := json.Marshal(map[string]any{
		"message":    in.Message,
		"content":    base64.StdEncoding.EncodeToString([]byte(in.Content)),
		"sha":        in.SHA,
		"branch":     in.Branch,
	})
	path := fmt.Sprintf("/repos/%s/%s/contents/%s", in.Owner, in.Repo, in.Path)
	var resp any
	if err := t.c.RawPut(ctx, path, bytes.NewReader(body), &resp); err != nil {
		return nil, nil, fmt.Errorf("update file %s: %w", in.Path, err)
	}
	return jsonResult(resp)
}

func (t *FileTools) HandleDelete(ctx context.Context, _ *mcp.CallToolRequest, in FileDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteFile(in.Owner, in.Repo, in.Path, gitea.DeleteFileOptions{
		FileOptions: gitea.FileOptions{
			Message:    in.Message,
			BranchName: in.Branch,
		},
		SHA: in.SHA,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("delete file %s: %w", in.Path, err)
	}
	return textResult(fmt.Sprintf("deleted %s", in.Path)), nil, nil
}
```

- [ ] **Step 4: Add RawPut to client**

Add to `internal/client/client.go`:

```go
// RawPut performs an authenticated PUT.
func (c *Client) RawPut(ctx context.Context, path string, body io.Reader, dst any) error {
	return c.rawDo(ctx, http.MethodPut, path, body, dst)
}
```

- [ ] **Step 5: Remove FileTools from placeholders.go**

Delete the `FileTools` block from `internal/tools/placeholders.go`.

- [ ] **Step 6: Run tests — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestFile -v
```

- [ ] **Step 7: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/tools/files.go internal/tools/files_test.go \
        internal/tools/placeholders.go internal/client/client.go
git commit -m "feat: file tools (get, list, create, update, delete)"
```

---

## Task 8: Branch tools

**Files:**
- Create: `internal/tools/branches.go`
- Create: `internal/tools/branches_test.go`

- [ ] **Step 1: Write failing test**

```go
// internal/tools/branches_test.go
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
			{"name": "main"}, {"name": "dev"},
		},
	})
	bt := tools.NewBranchTools(c)
	result, _, err := bt.HandleList(context.Background(), nil, tools.BranchListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	assert.Contains(t, result.Content[0].Text, "main")
}
```

- [ ] **Step 2: Run — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestBranch 2>&1 | head -5
```

- [ ] **Step 3: Implement internal/tools/branches.go**

```go
package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type BranchTools struct{ c *client.Client }

func NewBranchTools(c *client.Client) *BranchTools { return &BranchTools{c: c} }

func (t *BranchTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "branch_list", Description: "List branches"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "branch_get", Description: "Get branch details"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "branch_create", Description: "Create a branch"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "branch_delete", Description: "Delete a branch"}, t.HandleDelete)
}

type BranchListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Limit int    `json:"limit,omitempty"`
}

type BranchGetInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
}

type BranchCreateInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	Name     string `json:"name"`
	OldName  string `json:"old_name,omitempty"` // source branch name
}

type BranchDeleteInput struct {
	Owner  string `json:"owner"`
	Repo   string `json:"repo"`
	Branch string `json:"branch"`
}

func (t *BranchTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in BranchListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit == 0 {
		limit = 30
	}
	branches, _, err := t.c.Gitea().ListRepoBranches(in.Owner, in.Repo, gitea.ListRepoBranchesOptions{
		ListOptions: gitea.ListOptions{Limit: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list branches: %w", err)
	}
	return jsonResult(branches)
}

func (t *BranchTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in BranchGetInput) (*mcp.CallToolResult, any, error) {
	branch, _, err := t.c.Gitea().GetRepoBranch(in.Owner, in.Repo, in.Branch)
	if err != nil {
		return nil, nil, fmt.Errorf("get branch %s: %w", in.Branch, err)
	}
	return jsonResult(branch)
}

func (t *BranchTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in BranchCreateInput) (*mcp.CallToolResult, any, error) {
	branch, _, err := t.c.Gitea().CreateBranch(in.Owner, in.Repo, gitea.CreateBranchOption{
		BranchName:    in.Name,
		OldBranchName: in.OldName,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create branch %s: %w", in.Name, err)
	}
	return jsonResult(branch)
}

func (t *BranchTools) HandleDelete(_ context.Context, _ *mcp.CallToolRequest, in BranchDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteRepoBranch(in.Owner, in.Repo, in.Branch)
	if err != nil {
		return nil, nil, fmt.Errorf("delete branch %s: %w", in.Branch, err)
	}
	return textResult(fmt.Sprintf("deleted branch %s", in.Branch)), nil, nil
}
```

- [ ] **Step 4: Remove BranchTools from placeholders.go**

- [ ] **Step 5: Run tests — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestBranch -v
```

- [ ] **Step 6: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/tools/branches.go internal/tools/branches_test.go internal/tools/placeholders.go
git commit -m "feat: branch tools (list, get, create, delete)"
```

---

## Task 9: Repo, Label, Milestone, Release, User tools

**Files:**
- Create: `internal/tools/repos.go`
- Create: `internal/tools/labels.go`
- Create: `internal/tools/milestones.go`
- Create: `internal/tools/releases.go`
- Create: `internal/tools/users.go`
- Create: `internal/tools/repos_test.go`

- [ ] **Step 1: Write failing test**

```go
// internal/tools/repos_test.go
package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestRepoGet(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo": map[string]any{
			"full_name": "owner/repo", "description": "test repo",
		},
	})
	rt := tools.NewRepoTools(c)
	result, _, err := rt.HandleGet(context.Background(), nil, tools.RepoGetInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	assert.Contains(t, result.Content[0].Text, "owner/repo")
}
```

- [ ] **Step 2: Run — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestRepo 2>&1 | head -5
```

- [ ] **Step 3: Implement internal/tools/repos.go**

```go
package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type RepoTools struct{ c *client.Client }

func NewRepoTools(c *client.Client) *RepoTools { return &RepoTools{c: c} }

func (t *RepoTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "repo_list", Description: "List user repositories"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "repo_get", Description: "Get repository details"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "repo_create", Description: "Create a repository"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "repo_search", Description: "Search repositories"}, t.HandleSearch)
}

type RepoListInput struct {
	Limit int `json:"limit,omitempty"`
}
type RepoGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}
type RepoCreateInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Private     bool   `json:"private,omitempty"`
	AutoInit    bool   `json:"auto_init,omitempty"`
}
type RepoSearchInput struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

func (t *RepoTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in RepoListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit == 0 {
		limit = 20
	}
	repos, _, err := t.c.Gitea().ListMyRepos(gitea.ListReposOptions{ListOptions: gitea.ListOptions{Limit: limit}})
	if err != nil {
		return nil, nil, fmt.Errorf("list repos: %w", err)
	}
	return jsonResult(repos)
}

func (t *RepoTools) HandleGet(_ context.Context, _ *mcp.CallToolRequest, in RepoGetInput) (*mcp.CallToolResult, any, error) {
	repo, _, err := t.c.Gitea().GetRepo(in.Owner, in.Repo)
	if err != nil {
		return nil, nil, fmt.Errorf("get repo %s/%s: %w", in.Owner, in.Repo, err)
	}
	return jsonResult(repo)
}

func (t *RepoTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in RepoCreateInput) (*mcp.CallToolResult, any, error) {
	repo, _, err := t.c.Gitea().CreateRepo(gitea.CreateRepoOption{
		Name:        in.Name,
		Description: in.Description,
		Private:     in.Private,
		AutoInit:    in.AutoInit,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create repo %s: %w", in.Name, err)
	}
	return jsonResult(repo)
}

func (t *RepoTools) HandleSearch(_ context.Context, _ *mcp.CallToolRequest, in RepoSearchInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit == 0 {
		limit = 10
	}
	repos, _, err := t.c.Gitea().SearchRepos(gitea.SearchRepoOptions{
		Keyword:     in.Query,
		ListOptions: gitea.ListOptions{Limit: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("search repos: %w", err)
	}
	return jsonResult(repos)
}
```

- [ ] **Step 4: Implement internal/tools/labels.go**

```go
package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type LabelTools struct{ c *client.Client }

func NewLabelTools(c *client.Client) *LabelTools { return &LabelTools{c: c} }

func (t *LabelTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "label_list", Description: "List repository labels"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "label_create", Description: "Create a label"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "label_delete", Description: "Delete a label"}, t.HandleDelete)
}

type LabelListInput struct{ Owner, Repo string }
type LabelCreateInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Name  string `json:"name"`
	Color string `json:"color"` // hex e.g. #ff0000
}
type LabelDeleteInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	ID    int64  `json:"id"`
}

func (t *LabelTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in LabelListInput) (*mcp.CallToolResult, any, error) {
	labels, _, err := t.c.Gitea().ListRepoLabels(in.Owner, in.Repo, gitea.ListLabelsOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("list labels: %w", err)
	}
	return jsonResult(labels)
}

func (t *LabelTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in LabelCreateInput) (*mcp.CallToolResult, any, error) {
	label, _, err := t.c.Gitea().CreateLabel(in.Owner, in.Repo, gitea.CreateLabelOption{
		Name:  in.Name,
		Color: in.Color,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create label: %w", err)
	}
	return jsonResult(label)
}

func (t *LabelTools) HandleDelete(_ context.Context, _ *mcp.CallToolRequest, in LabelDeleteInput) (*mcp.CallToolResult, any, error) {
	_, err := t.c.Gitea().DeleteLabel(in.Owner, in.Repo, in.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("delete label %d: %w", in.ID, err)
	}
	return textResult(fmt.Sprintf("deleted label %d", in.ID)), nil, nil
}
```

- [ ] **Step 5: Implement internal/tools/milestones.go**

```go
package tools

import (
	"context"
	"fmt"
	"time"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type MilestoneTools struct{ c *client.Client }

func NewMilestoneTools(c *client.Client) *MilestoneTools { return &MilestoneTools{c: c} }

func (t *MilestoneTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "milestone_list", Description: "List milestones"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "milestone_create", Description: "Create a milestone"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "milestone_edit", Description: "Edit a milestone"}, t.HandleEdit)
}

type MilestoneListInput struct{ Owner, Repo string }
type MilestoneCreateInput struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	DueDate     string `json:"due_date,omitempty"` // RFC3339
}
type MilestoneEditInput struct {
	Owner       string `json:"owner"`
	Repo        string `json:"repo"`
	ID          int64  `json:"id"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	DueDate     string `json:"due_date,omitempty"`
	State       string `json:"state,omitempty"`
}

func (t *MilestoneTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in MilestoneListInput) (*mcp.CallToolResult, any, error) {
	ms, _, err := t.c.Gitea().ListRepoMilestones(in.Owner, in.Repo, gitea.ListMilestoneOption{})
	if err != nil {
		return nil, nil, fmt.Errorf("list milestones: %w", err)
	}
	return jsonResult(ms)
}

func (t *MilestoneTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in MilestoneCreateInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.CreateMilestoneOption{Title: in.Title, Description: in.Description}
	if in.DueDate != "" {
		d, _ := time.Parse(time.RFC3339, in.DueDate)
		opt.Deadline = &d
	}
	ms, _, err := t.c.Gitea().CreateMilestone(in.Owner, in.Repo, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("create milestone: %w", err)
	}
	return jsonResult(ms)
}

func (t *MilestoneTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in MilestoneEditInput) (*mcp.CallToolResult, any, error) {
	opt := gitea.EditMilestoneOption{Title: &in.Title, Description: &in.Description}
	if in.State == "closed" {
		s := gitea.StateClosed
		opt.State = &s
	}
	ms, _, err := t.c.Gitea().EditMilestone(in.Owner, in.Repo, in.ID, opt)
	if err != nil {
		return nil, nil, fmt.Errorf("edit milestone %d: %w", in.ID, err)
	}
	return jsonResult(ms)
}
```

- [ ] **Step 6: Implement internal/tools/releases.go**

```go
package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type ReleaseTools struct{ c *client.Client }

func NewReleaseTools(c *client.Client) *ReleaseTools { return &ReleaseTools{c: c} }

func (t *ReleaseTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "release_list", Description: "List releases"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "release_create", Description: "Create a release"}, t.HandleCreate)
	mcp.AddTool(s, &mcp.Tool{Name: "release_edit", Description: "Edit a release"}, t.HandleEdit)
}

type ReleaseListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	Limit int    `json:"limit,omitempty"`
}
type ReleaseCreateInput struct {
	Owner      string `json:"owner"`
	Repo       string `json:"repo"`
	TagName    string `json:"tag_name"`
	Name       string `json:"name"`
	Body       string `json:"body,omitempty"`
	Draft      bool   `json:"draft,omitempty"`
	PreRelease bool   `json:"prerelease,omitempty"`
}
type ReleaseEditInput struct {
	Owner   string `json:"owner"`
	Repo    string `json:"repo"`
	ID      int64  `json:"id"`
	TagName string `json:"tag_name,omitempty"`
	Name    string `json:"name,omitempty"`
	Body    string `json:"body,omitempty"`
}

func (t *ReleaseTools) HandleList(_ context.Context, _ *mcp.CallToolRequest, in ReleaseListInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit == 0 {
		limit = 10
	}
	releases, _, err := t.c.Gitea().ListReleases(in.Owner, in.Repo, gitea.ListReleasesOptions{
		ListOptions: gitea.ListOptions{Limit: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("list releases: %w", err)
	}
	return jsonResult(releases)
}

func (t *ReleaseTools) HandleCreate(_ context.Context, _ *mcp.CallToolRequest, in ReleaseCreateInput) (*mcp.CallToolResult, any, error) {
	rel, _, err := t.c.Gitea().CreateRelease(in.Owner, in.Repo, gitea.CreateReleaseOption{
		TagName:      in.TagName,
		Title:        in.Name,
		Note:         in.Body,
		IsDraft:      in.Draft,
		IsPrerelease: in.PreRelease,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create release: %w", err)
	}
	return jsonResult(rel)
}

func (t *ReleaseTools) HandleEdit(_ context.Context, _ *mcp.CallToolRequest, in ReleaseEditInput) (*mcp.CallToolResult, any, error) {
	rel, _, err := t.c.Gitea().EditRelease(in.Owner, in.Repo, in.ID, gitea.EditReleaseOption{
		TagName: in.TagName,
		Title:   in.Name,
		Note:    in.Body,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("edit release %d: %w", in.ID, err)
	}
	return jsonResult(rel)
}
```

- [ ] **Step 7: Implement internal/tools/users.go**

```go
package tools

import (
	"context"
	"fmt"

	gitea "code.gitea.io/gitea-go-sdk/gitea"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type UserTools struct{ c *client.Client }

func NewUserTools(c *client.Client) *UserTools { return &UserTools{c: c} }

func (t *UserTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "user_me", Description: "Get the authenticated user"}, t.HandleMe)
	mcp.AddTool(s, &mcp.Tool{Name: "user_search", Description: "Search users"}, t.HandleSearch)
}

type UserMeInput struct{}
type UserSearchInput struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

func (t *UserTools) HandleMe(_ context.Context, _ *mcp.CallToolRequest, _ UserMeInput) (*mcp.CallToolResult, any, error) {
	user, _, err := t.c.Gitea().GetMyUserInfo()
	if err != nil {
		return nil, nil, fmt.Errorf("get current user: %w", err)
	}
	return jsonResult(user)
}

func (t *UserTools) HandleSearch(_ context.Context, _ *mcp.CallToolRequest, in UserSearchInput) (*mcp.CallToolResult, any, error) {
	limit := in.Limit
	if limit == 0 {
		limit = 10
	}
	users, _, err := t.c.Gitea().SearchUsers(gitea.SearchUsersOption{
		KeyWord:     in.Query,
		ListOptions: gitea.ListOptions{Limit: limit},
	})
	if err != nil {
		return nil, nil, fmt.Errorf("search users: %w", err)
	}
	return jsonResult(users)
}
```

- [ ] **Step 8: Delete internal/tools/placeholders.go** (all remaining stubs are now replaced)

- [ ] **Step 9: Run tests — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestRepo -v
go build ./...
```

- [ ] **Step 10: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/tools/
git commit -m "feat: repo, label, milestone, release, user tools"
```

---

## Task 10: Actions and Wiki tools (raw HTTP)

**Files:**
- Create: `internal/tools/actions.go`
- Create: `internal/tools/wiki.go`
- Create: `internal/tools/actions_test.go`

- [ ] **Step 1: Write failing test**

```go
// internal/tools/actions_test.go
package tools_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/testutil"
	"github.com/aaronckjarrett/forgejo-mcp/internal/tools"
)

func TestActionRunList(t *testing.T) {
	_, c := testutil.NewMockServer(t, testutil.Handler{
		"GET /api/v1/repos/owner/repo/actions/tasks": map[string]any{
			"workflow_runs": []map[string]any{
				{"id": 1, "status": "completed", "conclusion": "success"},
			},
		},
	})
	at := tools.NewActionTools(c)
	result, _, err := at.HandleRunList(context.Background(), nil, tools.ActionRunListInput{
		Owner: "owner", Repo: "repo",
	})
	require.NoError(t, err)
	assert.Contains(t, result.Content[0].Text, "completed")
}
```

- [ ] **Step 2: Run — expect FAIL**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestAction 2>&1 | head -5
```

- [ ] **Step 3: Implement internal/tools/actions.go**

```go
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type ActionTools struct{ c *client.Client }

func NewActionTools(c *client.Client) *ActionTools { return &ActionTools{c: c} }

func (t *ActionTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "action_run_list", Description: "List Actions workflow runs"}, t.HandleRunList)
	mcp.AddTool(s, &mcp.Tool{Name: "action_run_get", Description: "Get a workflow run"}, t.HandleRunGet)
	mcp.AddTool(s, &mcp.Tool{Name: "action_workflow_list", Description: "List workflows"}, t.HandleWorkflowList)
	mcp.AddTool(s, &mcp.Tool{Name: "action_workflow_trigger", Description: "Trigger a workflow dispatch event"}, t.HandleWorkflowTrigger)
}

type ActionRunListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}
type ActionRunGetInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	RunID int64  `json:"run_id"`
}
type ActionWorkflowListInput struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
}
type ActionWorkflowTriggerInput struct {
	Owner      string         `json:"owner"`
	Repo       string         `json:"repo"`
	WorkflowID string         `json:"workflow_id"`
	Ref        string         `json:"ref"`
	Inputs     map[string]any `json:"inputs,omitempty"`
}

func (t *ActionTools) HandleRunList(ctx context.Context, _ *mcp.CallToolRequest, in ActionRunListInput) (*mcp.CallToolResult, any, error) {
	var result any
	path := fmt.Sprintf("/repos/%s/%s/actions/tasks", in.Owner, in.Repo)
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("list runs: %w", err)
	}
	return jsonResult(result)
}

func (t *ActionTools) HandleRunGet(ctx context.Context, _ *mcp.CallToolRequest, in ActionRunGetInput) (*mcp.CallToolResult, any, error) {
	var result any
	path := fmt.Sprintf("/repos/%s/%s/actions/runs/%d", in.Owner, in.Repo, in.RunID)
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("get run %d: %w", in.RunID, err)
	}
	return jsonResult(result)
}

func (t *ActionTools) HandleWorkflowList(ctx context.Context, _ *mcp.CallToolRequest, in ActionWorkflowListInput) (*mcp.CallToolResult, any, error) {
	var result any
	path := fmt.Sprintf("/repos/%s/%s/actions/workflows", in.Owner, in.Repo)
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("list workflows: %w", err)
	}
	return jsonResult(result)
}

func (t *ActionTools) HandleWorkflowTrigger(ctx context.Context, _ *mcp.CallToolRequest, in ActionWorkflowTriggerInput) (*mcp.CallToolResult, any, error) {
	body, _ := json.Marshal(map[string]any{
		"ref":    in.Ref,
		"inputs": in.Inputs,
	})
	path := fmt.Sprintf("/repos/%s/%s/actions/workflows/%s/dispatches",
		in.Owner, in.Repo, in.WorkflowID)
	if err := t.c.RawPost(ctx, path, bytes.NewReader(body), nil); err != nil {
		return nil, nil, fmt.Errorf("trigger workflow %s: %w", in.WorkflowID, err)
	}
	return textResult(fmt.Sprintf("triggered workflow %s on %s", in.WorkflowID, in.Ref)), nil, nil
}
```

- [ ] **Step 4: Implement internal/tools/wiki.go**

```go
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type WikiTools struct{ c *client.Client }

func NewWikiTools(c *client.Client) *WikiTools { return &WikiTools{c: c} }

func (t *WikiTools) Register(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "wiki_list", Description: "List wiki pages"}, t.HandleList)
	mcp.AddTool(s, &mcp.Tool{Name: "wiki_get", Description: "Get a wiki page"}, t.HandleGet)
	mcp.AddTool(s, &mcp.Tool{Name: "wiki_upsert", Description: "Create or update a wiki page"}, t.HandleUpsert)
}

type WikiListInput struct{ Owner, Repo string }
type WikiGetInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	PageName string `json:"page_name"`
}
type WikiUpsertInput struct {
	Owner    string `json:"owner"`
	Repo     string `json:"repo"`
	PageName string `json:"page_name"`
	Content  string `json:"content"`
	Message  string `json:"message,omitempty"`
}

func (t *WikiTools) HandleList(ctx context.Context, _ *mcp.CallToolRequest, in WikiListInput) (*mcp.CallToolResult, any, error) {
	var result any
	path := fmt.Sprintf("/repos/%s/%s/wiki/pages", in.Owner, in.Repo)
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("list wiki pages: %w", err)
	}
	return jsonResult(result)
}

func (t *WikiTools) HandleGet(ctx context.Context, _ *mcp.CallToolRequest, in WikiGetInput) (*mcp.CallToolResult, any, error) {
	var result any
	path := fmt.Sprintf("/repos/%s/%s/wiki/page/%s", in.Owner, in.Repo, in.PageName)
	if err := t.c.RawGet(ctx, path, &result); err != nil {
		return nil, nil, fmt.Errorf("get wiki page %s: %w", in.PageName, err)
	}
	return jsonResult(result)
}

func (t *WikiTools) HandleUpsert(ctx context.Context, _ *mcp.CallToolRequest, in WikiUpsertInput) (*mcp.CallToolResult, any, error) {
	msg := in.Message
	if msg == "" {
		msg = "Update " + in.PageName
	}
	body, _ := json.Marshal(map[string]string{
		"title":   in.PageName,
		"content": in.Content,
		"message": msg,
	})
	// try PATCH (update existing) first; fall back to POST (new page)
	path := fmt.Sprintf("/repos/%s/%s/wiki/page/%s", in.Owner, in.Repo, in.PageName)
	var result any
	if err := t.c.RawPatch(ctx, path, bytes.NewReader(body), &result); err != nil {
		// page may not exist — create it
		newPath := fmt.Sprintf("/repos/%s/%s/wiki/new", in.Owner, in.Repo)
		body2, _ := json.Marshal(map[string]string{
			"title":   in.PageName,
			"content": in.Content,
			"message": msg,
		})
		if err2 := t.c.RawPost(ctx, newPath, bytes.NewReader(body2), &result); err2 != nil {
			return nil, nil, fmt.Errorf("upsert wiki page %s: patch: %v; create: %v", in.PageName, err, err2)
		}
	}
	return jsonResult(result)
}
```

- [ ] **Step 5: Add RawPatch to client**

Add to `internal/client/client.go`:

```go
func (c *Client) RawPatch(ctx context.Context, path string, body io.Reader, dst any) error {
	return c.rawDo(ctx, http.MethodPatch, path, body, dst)
}
```

- [ ] **Step 6: Run tests — expect PASS**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./internal/tools/... -run TestAction -v
go build ./...
```

- [ ] **Step 7: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add internal/tools/actions.go internal/tools/wiki.go \
        internal/tools/actions_test.go internal/client/client.go
git commit -m "feat: Actions and Wiki tools (raw HTTP)"
```

---

## Task 11: Wire transports + complete CLI

**Files:**
- Create: `internal/transport/stdio.go`
- Create: `internal/transport/http.go`
- Modify: `cmd/forgejo-mcp/main.go`

- [ ] **Step 1: Implement internal/transport/stdio.go**

```go
package transport

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RunStdio(ctx context.Context, s *mcp.Server) error {
	return s.Run(ctx, &mcp.StdioTransport{})
}
```

- [ ] **Step 2: Implement internal/transport/http.go**

```go
package transport

import (
	"context"
	"log"
	"net"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RunHTTP(ctx context.Context, s *mcp.Server, address string) error {
	handler := mcp.NewSSEHTTPHandler(func(r *http.Request) *mcp.Server { return s })

	srv := &http.Server{
		Addr:    address,
		Handler: handler,
		BaseContext: func(_ net.Listener) context.Context { return ctx },
	}

	log.Printf("forgejo-mcp HTTP server listening on %s", address)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case <-ctx.Done():
		_ = handler.Close()
		return srv.Shutdown(context.Background())
	case err := <-errCh:
		return err
	}
}
```

- [ ] **Step 3: Complete cmd/forgejo-mcp/main.go**

Replace the stub `runServe` function:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
	"github.com/aaronckjarrett/forgejo-mcp/internal/server"
	"github.com/aaronckjarrett/forgejo-mcp/internal/transport"
)

var (
	flagURL       string
	flagToken     string
	flagTransport string
	flagAddress   string
	flagDebug     bool
)

func main() {
	root := &cobra.Command{
		Use:   "forgejo-mcp",
		Short: "MCP server for Forgejo",
	}

	serve := &cobra.Command{
		Use:   "serve",
		Short: "Start the MCP server",
		RunE:  runServe,
	}

	serve.Flags().StringVar(&flagURL, "url", os.Getenv("FORGEJO_URL"), "Forgejo base URL")
	serve.Flags().StringVar(&flagToken, "token", os.Getenv("FORGEJO_TOKEN"), "Forgejo API token")
	serve.Flags().StringVar(&flagTransport, "transport", "stdio", "Transport: stdio or http")
	serve.Flags().StringVar(&flagAddress, "address", ":8080", "HTTP bind address")
	serve.Flags().BoolVar(&flagDebug, "debug", false, "Enable debug logging")

	root.AddCommand(serve)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServe(_ *cobra.Command, _ []string) error {
	if flagURL == "" {
		return fmt.Errorf("--url or FORGEJO_URL required")
	}
	if flagToken == "" {
		return fmt.Errorf("--token or FORGEJO_TOKEN required")
	}

	c, err := client.New(flagURL, flagToken)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	s := server.New(c)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	switch flagTransport {
	case "stdio":
		return transport.RunStdio(ctx, s)
	case "http":
		return transport.RunHTTP(ctx, s, flagAddress)
	default:
		return fmt.Errorf("unknown transport %q (use stdio or http)", flagTransport)
	}
}
```

- [ ] **Step 4: Build and smoke-test**

```bash
cd /home/aaron/projects/forgejo-mcp
go build -o /tmp/forgejo-mcp ./cmd/forgejo-mcp
FORGEJO_URL=https://git.splendidus.live FORGEJO_TOKEN=x /tmp/forgejo-mcp serve --transport stdio < /dev/null
```

Expected: starts then exits cleanly (stdin closes → stdio transport exits).

- [ ] **Step 5: Run full test suite**

```bash
cd /home/aaron/projects/forgejo-mcp && go test ./... -v 2>&1 | tail -30
```

Expected: all PASS.

- [ ] **Step 6: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add cmd/ internal/transport/ internal/server/
git commit -m "feat: wire stdio and HTTP/SSE transports into CLI"
```

---

## Task 12: goreleaser + Forgejo CI

**Files:**
- Create: `.goreleaser.yaml`
- Create: `.forgejo/workflows/ci.yaml`

- [ ] **Step 1: Write .goreleaser.yaml**

```yaml
# .goreleaser.yaml
version: 2

before:
  hooks:
    - go mod tidy

builds:
  - id: forgejo-mcp
    main: ./cmd/forgejo-mcp
    binary: forgejo-mcp
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w

archives:
  - id: forgejo-mcp
    name_template: "{{ .ProjectName }}_{{ .Os }}_{{ .Arch }}"
    format: tar.gz
    format_overrides:
      - goos: windows
        format: zip

checksum:
  name_template: checksums.txt

changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
```

- [ ] **Step 2: Write .forgejo/workflows/ci.yaml**

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"

      - name: Test
        run: go test ./...

      - name: Vet
        run: go vet ./...

      - name: Build
        run: go build ./...
```

- [ ] **Step 3: Commit**

```bash
cd /home/aaron/projects/forgejo-mcp
git add .goreleaser.yaml .forgejo/
git commit -m "ci: add goreleaser config and Forgejo Actions CI workflow"
```

---

## Task 13: Push to GitHub and install

- [ ] **Step 1: Create GitHub repo**

```bash
gh repo create aaronckjarrett/forgejo-mcp --public --description "MCP server for Forgejo"
```

- [ ] **Step 2: Push**

```bash
cd /home/aaron/projects/forgejo-mcp
git remote add origin https://github.com/aaronckjarrett/forgejo-mcp.git
git branch -M main
git push -u origin main
```

- [ ] **Step 3: Generate Forgejo API token**

```bash
docker exec -u git forgejo forgejo admin user generate-access-token \
  --username aaron \
  --token-name forgejo-mcp \
  --scopes "write:repository,write:issue,write:user" \
  --raw
```

Copy the token output.

- [ ] **Step 4: Install binary**

```bash
go install github.com/aaronckjarrett/forgejo-mcp@latest
```

- [ ] **Step 5: Add to Claude Code**

```bash
claude mcp add forgejo -s user \
  -e FORGEJO_URL=https://git.splendidus.live \
  -e FORGEJO_TOKEN=<token-from-step-3> \
  -- forgejo-mcp serve --transport stdio
```

- [ ] **Step 6: Verify tools load**

Start a new Claude Code session and run:
```
list forgejo mcp tools
```

Expected: ~47 tools listed (issue_list, pr_list, file_get, branch_list, etc.).

---

## Self-Review Notes

- `jsonResult` and `textResult` helpers are defined in `issues.go` — all other tool files in the same package use them without re-declaring.
- `RawPut` and `RawPatch` are added to `client.go` in Tasks 7 and 10 respectively — later tasks depend on these being present.
- `placeholders.go` is deleted in Task 9 after all stubs are replaced — verify no compilation errors before deleting.
- gitea-go-sdk method names (`ListRepoIssues`, `CreateIssue`, etc.) match the v0.22 API — if `go mod tidy` pulls a different version, verify method signatures match.
- `mcp.ContentTypeText` constant — if the SDK version doesn't export this, replace with the string literal `"text"`.
