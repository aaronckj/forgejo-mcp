# forgejo-mcp

Forgejo/Gitea MCP server — 47 tools, GitHub-MCP-style parity for self-hosted git.

`forgejo-mcp` is a [Model Context Protocol](https://modelcontextprotocol.io) server that gives
LLM agents (Claude Code, and any other MCP client) full read/write access to a
[Forgejo](https://forgejo.org) or [Gitea](https://gitea.io) instance: issues, pull requests,
files, branches, repositories, releases, CI/CD (Forgejo Actions), wiki, and more. It is the
self-hosted counterpart to GitHub's MCP server, built on the
[gitea-go-sdk](https://gitea.com/gitea/go-sdk) with a thin raw-HTTP layer for endpoints the SDK
does not yet cover (Actions, Wiki, issue dependencies).

## Install

```sh
go install github.com/aaronckj/forgejo-mcp/cmd/forgejo-mcp@latest
```

This drops the `forgejo-mcp` binary in `$(go env GOPATH)/bin`. Make sure that directory is on your
`PATH`. Prebuilt binaries for Linux, macOS, and Windows are also attached to each
[GitHub release](https://github.com/aaronckj/forgejo-mcp/releases).

## Configuration

The server is configured entirely through environment variables (or matching CLI flags):

| Env var         | Flag      | Required | Description                                              |
| --------------- | --------- | -------- | -------------------------------------------------------- |
| `FORGEJO_URL`   | `--url`   | yes      | Base URL of your instance, e.g. `https://git.example.com` |
| `FORGEJO_TOKEN` | `--token` | yes      | A Forgejo/Gitea personal access token                    |

Create the token in your instance under **Settings → Applications → Generate New Token**, granting
the scopes you need (repository, issue, etc.).

## Usage

Run it directly over stdio (the default transport):

```sh
export FORGEJO_URL=https://git.example.com
export FORGEJO_TOKEN=your-token-here
forgejo-mcp serve
```

Or over HTTP:

```sh
forgejo-mcp serve --transport http --address :8080
```

### Wire it into Claude Code

```sh
claude mcp add forgejo -- forgejo-mcp serve
```

Make sure `FORGEJO_URL` and `FORGEJO_TOKEN` are set in the environment Claude Code launches the
server in (e.g. export them in your shell profile, or pass `-e` flags to `claude mcp add`).

## Tool categories

47 tools across 11 domains:

- **Issues (10):** `issue_list`, `issue_get`, `issue_create`, `issue_edit`, `issue_comment_list`,
  `issue_comment_create`, `issue_comment_edit`, `issue_comment_delete`, `issue_dep_add`,
  `issue_dep_remove`
- **Pull requests (6):** `pr_list`, `pr_get`, `pr_create`, `pr_edit`, `pr_merge`, `pr_comment_create`
- **Files (5):** `file_get`, `file_list`, `file_create`, `file_update`, `file_delete`
- **Branches (4):** `branch_list`, `branch_get`, `branch_create`, `branch_delete`
- **Repositories (4):** `repo_list`, `repo_get`, `repo_create`, `repo_search`
- **Labels (3):** `label_list`, `label_create`, `label_delete`
- **Milestones (3):** `milestone_list`, `milestone_create`, `milestone_edit`
- **Releases (3):** `release_list`, `release_create`, `release_edit`
- **Actions / CI (4):** `action_run_list`, `action_run_get`, `action_workflow_list`,
  `action_workflow_trigger`
- **Wiki (3):** `wiki_list`, `wiki_get`, `wiki_upsert`
- **Users (2):** `user_me`, `user_search`

## Building from source

```sh
git clone https://github.com/aaronckj/forgejo-mcp.git
cd forgejo-mcp
go build ./...
go test ./...
```

Releases are cut with [GoReleaser](https://goreleaser.com) and published as GitHub releases.

## License

[MIT](LICENSE)
