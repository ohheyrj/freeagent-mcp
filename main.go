// Command freeagent-mcp serves FreeAgent tools over stdio or Streamable HTTP.
package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

	"freeagent-mcp/internal/auth"
	"freeagent-mcp/internal/tools"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "login" {
		if err := auth.RunLogin(context.Background(), os.Args[2:]); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Setup the MCP server
	impl := &mcp.Implementation{
		Name:    "freeagent-mcp",
		Version: "0.1.0",
	}
	server := mcp.NewServer(impl, nil)

	perms, err := tools.LoadPermissions()
	if err != nil {
		log.Fatal(err)
	}

	// Setup a client for FreeAgent
	client, err := auth.NewClient()

	if err != nil {
		log.Fatal(err)
	}
	slog.Info("Registering MCP tools", "server", impl.Name)
	tools.Register(server, client, perms)

	if addr := os.Getenv("MCP_HTTP_ADDR"); addr != "" {
		handler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
			return server
		}, nil)

		mux := http.NewServeMux()
		mux.Handle("/mcp", handler)
		slog.Info("Starting MCP server", "transport", "http", "addr", addr, "path", "/mcp")

		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Fatal(err)
		}
		return
	}
	slog.Info("Starting MCP server", "transport", "stdio")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
