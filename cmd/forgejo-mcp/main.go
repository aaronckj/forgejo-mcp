package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/aaronckj/forgejo-mcp/internal/client"
	"github.com/aaronckj/forgejo-mcp/internal/server"
	"github.com/aaronckj/forgejo-mcp/internal/transport"
)

var (
	flagURL       string
	flagToken     string
	flagTransport string
	flagAddress   string
	flagDebug     bool
)

func main() {
	root := &cobra.Command{
		Use:   "forgejo-mcp",
		Short: "MCP server for Forgejo",
	}

	serve := &cobra.Command{
		Use:   "serve",
		Short: "Start the MCP server",
		RunE:  runServe,
	}

	serve.Flags().StringVar(&flagURL, "url", "", "Forgejo base URL (or set FORGEJO_URL)")
	serve.Flags().StringVar(&flagToken, "token", "", "Forgejo API token (or set FORGEJO_TOKEN)")
	serve.Flags().StringVar(&flagTransport, "transport", "stdio", "Transport: stdio or http")
	serve.Flags().StringVar(&flagAddress, "address", ":8080", "HTTP bind address")
	serve.Flags().BoolVar(&flagDebug, "debug", false, "Enable debug logging")

	root.AddCommand(serve)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServe(_ *cobra.Command, _ []string) error {
	if flagURL == "" {
		flagURL = os.Getenv("FORGEJO_URL")
	}
	if flagToken == "" {
		flagToken = os.Getenv("FORGEJO_TOKEN")
	}
	if flagURL == "" {
		return fmt.Errorf("--url or FORGEJO_URL required")
	}
	if flagToken == "" {
		return fmt.Errorf("--token or FORGEJO_TOKEN required")
	}

	c, err := client.New(flagURL, flagToken)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}

	s := server.New(c)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	switch flagTransport {
	case "stdio":
		return transport.RunStdio(ctx, s)
	case "http":
		return transport.RunHTTP(ctx, s, flagAddress)
	default:
		return fmt.Errorf("unknown transport %q (use stdio or http)", flagTransport)
	}
}
