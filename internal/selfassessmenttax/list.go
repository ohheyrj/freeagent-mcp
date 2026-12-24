package selfassessmenttax

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func registerListSelfAssessmentTaxReturns(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_self_assessment_returns"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List Self Assessment returns for the authenticated FreeAgent user.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := listCurrentReturns(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"self_assessment_returns": result}, nil
	})
}
