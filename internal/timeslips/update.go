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

type updateTimeslipInput struct {
	TimeslipID string  `json:"timeslip_id"`
	UserID     *string `json:"user_id,omitempty"`
	ProjectID  *string `json:"project_id,omitempty"`
	TaskID     *string `json:"task_id,omitempty"`
	DatedOn    *string `json:"dated_on,omitempty" jsonschema:"Date worked in YYYY-MM-DD format."`
	Hours      *string `json:"hours,omitempty" jsonschema:"Positive decimal hours, for example 1.5."`
	Comment    *string `json:"comment,omitempty"`
}

func validateUpdateTimeslip(input updateTimeslipInput) error {
	if err := validatePositiveID("timeslip_id", input.TimeslipID); err != nil {
		return err
	}
	if input.DatedOn != nil {
		if _, err := time.Parse(time.DateOnly, *input.DatedOn); err != nil {
			return fmt.Errorf("dated_on must be a valid date in YYYY-MM-DD format: %w", err)
		}
	}

	if input.UserID != nil {
		if err := validatePositiveID("user_id", *input.UserID); err != nil {
			return err
		}
	}

	if input.ProjectID != nil {
		if err := validatePositiveID("project_id", *input.ProjectID); err != nil {
			return err
		}
	}

	if input.TaskID != nil {
		if err := validatePositiveID("task_id", *input.TaskID); err != nil {
			return err
		}
	}

	if input.Hours != nil {
		if err := validateTimeslipHours(*input.Hours); err != nil {
			return err
		}
	}

	if input.UserID == nil && input.ProjectID == nil && input.TaskID == nil &&
		input.DatedOn == nil && input.Hours == nil && input.Comment == nil {
		return fmt.Errorf("provide at least one field to update")
	}

	return nil
}

func registerTimeslipUpdateTool(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "update_timeslip",
		Description: "Update a time entry in FreeAgent.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, input updateTimeslipInput) (*mcp.CallToolResult, any, error) {
		if err := validateUpdateTimeslip(input); err != nil {
			return nil, nil, err
		}
		opts := freeagent.UpdateTimeslipOptions{
			UserID:    input.UserID,
			ProjectID: input.ProjectID,
			TaskID:    input.TaskID,
			DatedOn:   input.DatedOn,
			Hours:     input.Hours,
			Comment:   input.Comment,
		}

		mu.Lock()
		defer mu.Unlock()

		timeslip, err := client.UpdateTimeslip(input.TimeslipID, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "update_timeslip", "outcome", "success")
		return nil, map[string]any{"timeslip": timeslip}, nil
	})
}
