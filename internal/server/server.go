package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server holds the MCP server and Forgejo client reference.
type Server struct {
	mcp *mcp.Server
}

// New creates a new Server stub.
func New() *Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "forgejo-mcp", Version: "0.1.0"}, nil)
	return &Server{mcp: s}
}

// Run starts the server — not yet implemented.
func (s *Server) Run(ctx context.Context) error {
	_ = ctx
	return nil
}
