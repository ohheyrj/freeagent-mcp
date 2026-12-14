package selfassessmenttax

import (
	"context"
	"freeagent-mcp/internal/dates"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type getSelfAssessmentTaxReturnInput struct {
	PeriodEndsOn string `json:"period_ends_on" jsonschema:"Period end date in YYYY-MM-DD format. Use the period_ends_on value from list_self_assessment_returns."`
}

func registerGetCurrentUserSelfAssessmentTaxReturn(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_self_assessment_return"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a Self Assessment return for the authenticated FreeAgent user.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, input getSelfAssessmentTaxReturnInput) (*mcp.CallToolResult, any, error) {
		if err := dates.Validate("period_ends_on", input.PeriodEndsOn); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := client.GetCurrentUserSelfAssessmentReturn(input.PeriodEndsOn)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"self_assessment_return": result}, nil
	})
}
