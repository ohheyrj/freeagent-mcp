package main

import (
	"context"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"log"
	"net/http"
	"os"
	"sync"
)

type toolPermissions struct {
	TimeslipsCreate bool
}

func main() {
	// Setup the MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "freeagent-mcp",
		Version: "0.1.0",
	}, nil)

	perms, err := loadToolPermissions()
	if err != nil {
		log.Fatal(err)
	}

	// Setup a client for FreeAgent
	client, err := freeagent.NewClient()

	if err != nil {
		log.Fatal(err)
	}

	registerTools(server, client, perms)

	if addr := os.Getenv("MCP_HTTP_ADDR"); addr != "" {
		handler := mcp.NewStreamableHTTPHandler(func(_ *http.Request) *mcp.Server {
			return server
		}, nil)

		mux := http.NewServeMux()
		mux.Handle("/mcp", handler)

		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Fatal(err)
		}
		return
	}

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

	if perms.TimeslipsCreate {
		registerTimeslipCreateTool(server, client, &mu)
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
	create, err := readBoolEnv("FA_TIMESLIPS_CREATE")
	if err != nil {
		return toolPermissions{}, err
	}

	return toolPermissions{
		TimeslipsCreate: create,
	}, nil
}
