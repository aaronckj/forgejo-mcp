package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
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

	serve.Flags().StringVar(&flagURL, "url", os.Getenv("FORGEJO_URL"), "Forgejo base URL")
	serve.Flags().StringVar(&flagToken, "token", os.Getenv("FORGEJO_TOKEN"), "Forgejo API token")
	serve.Flags().StringVar(&flagTransport, "transport", "stdio", "Transport: stdio or http")
	serve.Flags().StringVar(&flagAddress, "address", ":8080", "HTTP bind address")
	serve.Flags().BoolVar(&flagDebug, "debug", false, "Enable debug logging")

	root.AddCommand(serve)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runServe(cmd *cobra.Command, args []string) error {
	if flagURL == "" {
		return fmt.Errorf("--url or FORGEJO_URL required")
	}
	if flagToken == "" {
		return fmt.Errorf("--token or FORGEJO_TOKEN required")
	}
	_ = context.Background()
	return fmt.Errorf("not yet implemented")
}
