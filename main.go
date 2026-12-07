package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type toolPermissions struct {
	TimeslipsCreate bool
	TimeslipsUpdate bool
}

func main() {
	// Setup the MCP server
	impl := &mcp.Implementation{
		Name:    "freeagent-mcp",
		Version: "0.1.0",
	}
	server := mcp.NewServer(impl, nil)

	perms, err := loadToolPermissions()
	if err != nil {
		log.Fatal(err)
	}

	// Setup a client for FreeAgent
	client, err := freeagent.NewClient()

	if err != nil {
		log.Fatal(err)
	}
	slog.Info("Registering MCP tools", "server", impl.Name)
	registerTools(server, client, perms)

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

func registerTools(server *mcp.Server, client *freeagent.Client, perms toolPermissions) {
	var mu sync.Mutex
	// Register the tools from their own go files.
	registerProjectTools(server, client, &mu)
	registerTaskTools(server, client, &mu)
	registerUserTools(server, client, &mu)
	registerTimeslipTools(server, client, &mu)
	registerBankAccountTools(server, client, &mu)
	registerBankTransactionTools(server, client, &mu)
	slog.Info("MCP tools registered", "access", "read-only")

	if perms.TimeslipsCreate {
		registerTimeslipCreateTool(server, client, &mu)
		slog.Info("MCP write tool enabled", "tool", "create_timeslip")
	}
	if perms.TimeslipsUpdate {
		registerTimeslipUpdateTool(server, client, &mu)
		slog.Info("MCP write tool enabled", "tool", "update_timeslip")
	}

}

func readBoolEnv(name string) (bool, error) {
	switch value := os.Getenv(name); value {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("%s must be true or false, got %q", name, value)
	}
}

func loadToolPermissions() (toolPermissions, error) {
	perms := toolPermissions{}
	createTimeslip, err := readBoolEnv("FA_TIMESLIPS_CREATE")

	if err != nil {
		return toolPermissions{}, err
	}

	perms.TimeslipsCreate = createTimeslip

	updateTimeslip, err := readBoolEnv("FA_TIMESLIPS_UPDATE")

	if err != nil {
		return toolPermissions{}, err
	}

	perms.TimeslipsUpdate = updateTimeslip

	slog.Info("Tool permissions loaded", "permissions", perms)

	return perms, nil
}
