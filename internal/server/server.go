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
