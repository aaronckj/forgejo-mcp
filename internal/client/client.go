package client

import (
	gitea "code.gitea.io/sdk/gitea"
)

// Client wraps the Forgejo/Gitea SDK client with additional configuration.
type Client struct {
	inner *gitea.Client
	url   string
}

// New creates a new Client configured for the given Forgejo instance.
func New(url, token string) (*Client, error) {
	c, err := gitea.NewClient(url, gitea.SetToken(token))
	if err != nil {
		return nil, err
	}
	return &Client{inner: c, url: url}, nil
}

// Inner returns the underlying gitea SDK client.
func (c *Client) Inner() *gitea.Client {
	return c.inner
}
