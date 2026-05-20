package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

type ActionTools struct{ c *client.Client }
func NewActionTools(c *client.Client) *ActionTools { return &ActionTools{c: c} }
func (t *ActionTools) Register(s *mcp.Server) {}

type WikiTools struct{ c *client.Client }
func NewWikiTools(c *client.Client) *WikiTools { return &WikiTools{c: c} }
func (t *WikiTools) Register(s *mcp.Server) {}

