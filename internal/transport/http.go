package transport

import (
	"context"
	"log"
	"net"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RunHTTP(ctx context.Context, s *mcp.Server, address string) error {
	handler := mcp.NewStreamableHTTPHandler(
		func(_ *http.Request) *mcp.Server { return s },
		nil,
	)

	srv := &http.Server{
		Addr:    address,
		Handler: handler,
		BaseContext: func(_ net.Listener) context.Context { return ctx },
	}

	log.Printf("forgejo-mcp HTTP server on %s", address)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case <-ctx.Done():
		return srv.Shutdown(context.Background())
	case err := <-errCh:
		return err
	}
}
