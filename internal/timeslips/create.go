package timeslips

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type createTimeslipInput struct {
	UserID    string `json:"user_id"`
	ProjectID string `json:"project_id"`
	TaskID    string `json:"task_id"`
	DatedOn   string `json:"dated_on" jsonschema:"Date worked in YYYY-MM-DD format."`
	Hours     string `json:"hours" jsonschema:"Positive decimal hours, for example 1.5."`
	Comment   string `json:"comment,omitempty"`
}

func validateCreateTimeslip(input createTimeslipInput) error {
	if input.DatedOn == "" {
		return fmt.Errorf("dated_on cannot be empty")
	}

	if _, err := time.Parse(time.DateOnly, input.DatedOn); err != nil {
		return fmt.Errorf("dated_on must be a valid date in YYYY-MM-DD format: %w", err)
	}

	if err := validatePositiveID("user_id", input.UserID); err != nil {
		return err
	}

	if err := validatePositiveID("project_id", input.ProjectID); err != nil {
		return err
	}

	if err := validatePositiveID("task_id", input.TaskID); err != nil {
		return err
	}

	if err := validateTimeslipHours(input.Hours); err != nil {
		return err
	}

	return nil
}

func registerTimeslipCreateTool(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_timeslip",
		Description: "Create a time entry in FreeAgent.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, input createTimeslipInput) (*mcp.CallToolResult, any, error) {
		if err := validateCreateTimeslip(input); err != nil {
			return nil, nil, err
		}
		opts := freeagent.CreateTimeslipOptions{
			UserID:    input.UserID,
			ProjectID: input.ProjectID,
			TaskID:    input.TaskID,
			DatedOn:   input.DatedOn,
			Hours:     input.Hours,
			Comment:   input.Comment,
		}

		mu.Lock()
		defer mu.Unlock()

		timeslip, err := client.CreateTimeslip(opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "create_timeslip", "outcome", "success")
		return nil, map[string]any{"timeslip": timeslip}, nil
	})
}
