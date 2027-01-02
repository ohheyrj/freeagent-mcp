// Package inputs converts MCP tool inputs to the decimal and resource URL
// types used by the FreeAgent SDK.
package inputs

import (
	"encoding/json"
	"fmt"
	"regexp"

	"freeagent-mcp/internal/ids"

	"github.com/ohheyrj/go-freeagent"
)

var decimal = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// Decimal validates a decimal string without rounding it through a float.
// An empty string stays empty so the SDK can omit the field.
func Decimal(field, value string) (json.Number, error) {
	if value != "" && !decimal.MatchString(value) {
		return "", fmt.Errorf("%s must be a decimal string", field)
	}
	return json.Number(value), nil
}

// OptionalDecimal validates a partial-update field. Nil leaves the field
// unchanged. A supplied value must not be empty.
func OptionalDecimal(field string, value *string) (*json.Number, error) {
	if value == nil {
		return nil, nil
	}
	if !decimal.MatchString(*value) {
		return nil, fmt.Errorf("%s must be a decimal string", field)
	}
	return new(json.Number(*value)), nil
}

// URL expands a numeric ID to a resource URL in the client's FreeAgent
// environment. path includes both slashes, for example "/projects/".
// An empty ID returns an empty URL.
func URL(client *freeagent.Client, field, path, id string) (string, error) {
	if id == "" {
		return "", nil
	}
	if err := ids.ValidatePositive(field, id); err != nil {
		return "", err
	}
	return client.ResourceURL(path + id), nil
}

// OptionalURL expands a partial-update ID. Nil leaves the field unchanged.
// A supplied ID must be a positive number.
func OptionalURL(client *freeagent.Client, field, path string, id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}
	if err := ids.ValidatePositive(field, *id); err != nil {
		return nil, err
	}
	return new(client.ResourceURL(path + *id)), nil
}
