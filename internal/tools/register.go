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
