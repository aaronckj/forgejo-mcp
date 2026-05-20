package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	gitea "code.gitea.io/sdk/gitea"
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

// RawPut performs an authenticated PUT.
func (c *Client) RawPut(ctx context.Context, path string, body io.Reader, dst any) error {
	return c.rawDo(ctx, http.MethodPut, path, body, dst)
}

// RawPatch performs an authenticated PATCH.
func (c *Client) RawPatch(ctx context.Context, path string, body io.Reader, dst any) error {
	return c.rawDo(ctx, http.MethodPatch, path, body, dst)
}

// RawDelete performs an authenticated DELETE.
func (c *Client) RawDelete(ctx context.Context, path string) error {
	return c.rawDo(ctx, http.MethodDelete, path, nil, nil)
}

// RawDeleteBody performs an authenticated DELETE with a JSON body.
// Some Forgejo endpoints (e.g. issue dependencies) require a body on DELETE.
func (c *Client) RawDeleteBody(ctx context.Context, path string, body io.Reader) error {
	return c.rawDo(ctx, http.MethodDelete, path, body, nil)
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
		b, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return fmt.Errorf("forgejo %s %s: %d (unreadable body: %v)", method, path, resp.StatusCode, readErr)
		}
		return fmt.Errorf("forgejo %s %s: %d %s", method, path, resp.StatusCode, string(b))
	}
	if dst != nil && resp.StatusCode != http.StatusNoContent {
		return json.NewDecoder(resp.Body).Decode(dst)
	}
	return nil
}
