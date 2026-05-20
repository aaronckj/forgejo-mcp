# forgejo-mcp Design Spec

**Date:** 2026-05-20  
**Target instance:** https://git.splendidus.live  
**Repo:** GitHub (public), `go install`-distributable

---

## Overview

A from-scratch Go MCP server for Forgejo with full GitHub-MCP-server parity. Supports stdio (local Claude Code) and HTTP/SSE (central server / multi-user). ~47 tools across 11 domains.

---

## Architecture

```
forgejo-mcp/
├── cmd/forgejo-mcp/
│   └── main.go              # cobra CLI: serve --transport stdio|http
├── internal/
│   ├── client/
│   │   └── client.go        # Forgejo API client; gitea-go-sdk + raw HTTP fallback
│   ├── tools/
│   │   ├── issues.go        # issue CRUD, comments, labels, deps
│   │   ├── prs.go           # PR list/get/create/edit/merge, comments
│   │   ├── files.go         # get/create/update/delete file contents, list directory
│   │   ├── branches.go      # list/get/create/delete branches
│   │   ├── repos.go         # list/get/create/search repos
│   │   ├── labels.go        # repo label CRUD
│   │   ├── milestones.go    # milestone CRUD
│   │   ├── releases.go      # release CRUD + attachments
│   │   ├── actions.go       # list/get runs, trigger workflow, list workflows
│   │   ├── wiki.go          # list/get/create/edit/delete wiki pages
│   │   └── users.go         # get current user, search users
│   ├── server/
│   │   └── server.go        # MCP server init, registers all tool domains
│   └── transport/
│       ├── stdio.go         # stdio transport
│       └── http.go          # SSE + streamable HTTP transport
├── go.mod
└── .goreleaser.yaml         # GitHub releases: linux/mac/win amd64+arm64
```

---

## Dependencies

| Dep | Purpose |
|-----|---------|
| `github.com/modelcontextprotocol/go-sdk/mcp` | Official MCP SDK (protocol, tool registration, transports) |
| `code.gitea.io/gitea-go-sdk/gitea` | Forgejo/Gitea REST client (~70% of API calls) |
| `github.com/spf13/cobra` | CLI (subcommands, flags) |

Raw `net/http` used for API endpoints not covered by gitea-go-sdk: Actions triggers, wiki mutations, issue dependencies.

---

## Configuration

Environment variables (flags override):

```
FORGEJO_URL    Base URL, e.g. https://git.splendidus.live
FORGEJO_TOKEN  API token with write:repository + write:issue + write:user scopes
```

Flags:
```
--url, --token          override env vars
--transport stdio|http  (default: stdio)
--address :8080         HTTP mode bind address
--debug                 verbose request logging
```

HTTP multi-user mode: if no token at startup, require `Authorization: Bearer <token>` per request.

---

## Tool Inventory (~35 tools)

### Issues (10)
- `issue_list` — list with filters (state, labels, milestone, assignee)
- `issue_get` — get single issue
- `issue_create` — create issue
- `issue_edit` — edit title/body/state/labels/assignees/milestone/due_date
- `issue_comment_list` — list comments
- `issue_comment_create` — add comment
- `issue_comment_edit` — edit comment
- `issue_comment_delete` — delete comment
- `issue_dep_add` / `issue_dep_remove` — add/remove issue dependencies

### Pull Requests (6)
- `pr_list` — list PRs (state, labels, assignee filters)
- `pr_get` — get single PR
- `pr_create` — create PR (head, base, title, body, labels)
- `pr_edit` — edit title/body/state/labels/milestone
- `pr_merge` — merge PR (merge|squash|rebase strategy)
- `pr_comment_create` — add review comment

### Files (5)
- `file_get` — get file content (decoded) at path + ref
- `file_list` — list directory contents
- `file_create` — create file with commit message
- `file_update` — update file (requires SHA of current blob)
- `file_delete` — delete file (requires SHA)

### Branches (4)
- `branch_list` — list branches
- `branch_get` — get branch details
- `branch_create` — create branch from SHA or branch name
- `branch_delete` — delete branch

### Repositories (4)
- `repo_list` — list user repos
- `repo_get` — get repo details
- `repo_create` — create repo (name, description, private, auto_init)
- `repo_search` — search repos by keyword/topic

### Labels (3)
- `label_list` / `label_create` / `label_delete`

### Milestones (3)
- `milestone_list` / `milestone_create` / `milestone_edit`

### Releases (3)
- `release_list` / `release_create` / `release_edit`

### Actions / CI (4)
- `action_run_list` — list workflow runs
- `action_run_get` — get run details + status
- `action_workflow_list` — list workflows
- `action_workflow_trigger` — dispatch workflow (workflow_id, ref, inputs)

### Wiki (3)
- `wiki_list` / `wiki_get` / `wiki_upsert`

### Users (2)
- `user_me` — current authenticated user
- `user_search` — search users

---

## Data Flow

```
Claude Code
  │  stdio (local)          HTTP/SSE (central)
  ▼                               ▼
MCP Go SDK (stdio transport)  MCP Go SDK (http transport)
  │                               │
  └──────────── server.go ────────┘
                    │
              tools/*.go
                    │
              client.go
                    │
         gitea-go-sdk + raw HTTP
                    │
         https://git.splendidus.live/api/v1
```

---

## Error Handling

- API 401/403 → clear MCP error with "check FORGEJO_TOKEN scopes"
- API 404 → "not found: {owner}/{repo}"
- API 422 → forward validation message from Forgejo
- Network errors → wrap with context (url attempted)
- file_update/delete with wrong SHA → surface Forgejo's conflict error directly (user must re-fetch SHA)

---

## Testing

- Unit tests per tool file using `httptest.Server` mock (same pattern as Kunde21)
- Integration test tag (`//go:build integration`) requiring live `FORGEJO_URL` + `FORGEJO_TOKEN`
- CI via Forgejo Actions on git.splendidus.live: `go test ./...`, `go vet`, `golangci-lint`

---

## Distribution

- `go install github.com/aaronckjarrett/forgejo-mcp@latest` (or your GH username — set at repo creation)
- goreleaser: binary releases for linux/darwin/windows × amd64/arm64
- Claude Code install after publish: `claude mcp add forgejo -s user -- forgejo-mcp serve`

---

## Claude Code Config (stdio)

```json
{
  "mcpServers": {
    "forgejo": {
      "command": "forgejo-mcp",
      "args": ["serve", "--transport", "stdio"],
      "env": {
        "FORGEJO_URL": "https://git.splendidus.live",
        "FORGEJO_TOKEN": "<token>"
      }
    }
  }
}
```
