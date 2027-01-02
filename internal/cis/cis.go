// Package cis provides MCP tools for reading Construction Industry Scheme (CIS) details.
package cis

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facis "github.com/ohheyrj/go-freeagent/cis"
)

// Register adds the read-only CIS tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListCISBands(server, client, mu)
	registerGetCISSettings(server, client, mu)
}

// registerListCISBands adds list_cis_bands, which returns the company's bands under cis_bands.
func registerListCISBands(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_cis_bands"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List the Construction Industry Scheme (CIS) deduction bands selected for the company. deduction_rate is a decimal fraction, e.g. 0.2 for 20%. Requires enrolment in CIS for Subcontractors (UK only) and Estimates & Invoices access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facis.ListBands(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"cis_bands": result}, nil
	})
}

// registerGetCISSettings adds get_cis_settings, which returns the registrations under cis_settings.
func registerGetCISSettings(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_cis_settings"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's Construction Industry Scheme (CIS) contractor and subcontractor registrations. A null section means the company is not registered in that capacity. UK limited companies and sole traders only; requires Full Access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facis.GetSettings(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"cis_settings": result}, nil
	})
}
