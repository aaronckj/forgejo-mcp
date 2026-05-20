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

// Handler maps "METHOD /api/v1/path" → response body (to be JSON-encoded).
type Handler map[string]any

// NewMockServer starts an httptest server responding to the given routes.
// Keys are "METHOD /api/v1/path" e.g. "GET /api/v1/repos/o/r/issues".
// The Gitea SDK probes GET /api/v1/version on client creation — this is
// handled automatically.
func NewMockServer(t *testing.T, routes Handler) (*httptest.Server, *client.Client) {
	return NewMockServerWithVersion(t, "1.20.0", routes)
}

// NewMockServerWithVersion is like NewMockServer but lets the caller control
// the version string returned by GET /api/v1/version. Use this for features
// that require a specific minimum server version (e.g. Actions runs need 1.26.0).
func NewMockServerWithVersion(t *testing.T, version string, routes Handler) (*httptest.Server, *client.Client) {
	t.Helper()
	versionJSON := `{"version":"` + version + `"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// SDK version probe
		if r.URL.Path == "/api/v1/version" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(versionJSON))
			return
		}

		key := r.Method + " " + r.URL.Path
		body, ok := routes[key]
		if !ok {
			// prefix match (ignore query params)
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
