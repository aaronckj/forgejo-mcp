package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aaronckjarrett/forgejo-mcp/internal/client"
)

func TestNewClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The gitea SDK calls GET /api/v1/version during NewClient to verify
		// the server version. Return a minimal valid response.
		if r.URL.Path == "/api/v1/version" {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"version": "1.20.0"})
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "test-token")
	require.NoError(t, err)
	assert.NotNil(t, c)
	assert.NotNil(t, c.Gitea())
}

func TestRawGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/version" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"version":"1.20.0"}`))
			return
		}
		if r.URL.Path == "/api/v1/test" {
			assert.Equal(t, "token test-token", r.Header.Get("Authorization"))
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"key":"value"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "test-token")
	require.NoError(t, err)

	var dst map[string]string
	err = c.RawGet(context.Background(), "/test", &dst)
	require.NoError(t, err)
	assert.Equal(t, "value", dst["key"])
}

func TestRawGet4xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/version" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"version":"1.20.0"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "test-token")
	require.NoError(t, err)

	var dst any
	err = c.RawGet(context.Background(), "/missing", &dst)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "404")
}
