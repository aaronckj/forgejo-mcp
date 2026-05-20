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
