package main

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"log"
	"net/http"
	"os"
	"sync"
)

func main() {
	// Setup the MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "freeagent-mcp",
		Version: "0.1.0",
	}, nil)

	// Setup a client for FreeAgent
	client, err := freeagent.NewClient()

	if err != nil {
		log.Fatal(err)
	}

	registerTools(server, client)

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

func registerTools(server *mcp.Server, client *freeagent.Client) {
	var mu sync.Mutex
	// Register the tools from their own go files.
	registerProjectTools(server, client, &mu)
	registerTaskTools(server, client, &mu)
	registerUserTools(server, client, &mu)
	registerTimeslipTools(server, client, &mu)
	registerBankAccountTools(server, client, &mu)
	registerBankTransactionTools(server, client, &mu)
}
