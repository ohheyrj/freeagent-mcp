// Package dates validates calendar dates and date ranges in tool inputs.
package dates

import (
	"fmt"
	"time"
)

// Validate checks that value is a date in YYYY-MM-DD format. Empty values are invalid.
func Validate(field, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		return fmt.Errorf("%s must be a valid date in YYYY-MM-DD format: %w", field, err)
	}
	return nil
}

// ValidateRange checks that each non-empty bound is a YYYY-MM-DD date
// and that from does not follow to. Either or both bounds may be empty.
func ValidateRange(from, to string) error {
	if from != "" {
		if err := Validate("from_date", from); err != nil {
			return err
		}
	}

	if to != "" {
		if err := Validate("to_date", to); err != nil {
			return err
		}
	}

	if from != "" && to != "" && from > to {
		return fmt.Errorf("from_date must be on or before to_date")
	}

	return nil
}
