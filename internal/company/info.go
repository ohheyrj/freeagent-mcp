package company

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facompany "github.com/ohheyrj/go-freeagent/company"
	"log/slog"
	"sync"
)

func registerGetCompanyInformation(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_company_information"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the information of the company within Freeagent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facompany.GetInfo(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"company": result}, nil
	})
}
