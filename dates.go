package main

import (
	"fmt"
	"time"
)

func validateDateRange(from, to string) error {
	if from != "" {
		_, err := time.Parse(time.DateOnly, from)
		if err != nil {
			return fmt.Errorf("from_date must be a valid date in YYYY-MM-DD format: %w", err)
		}
	}

	if to != "" {
		_, err := time.Parse(time.DateOnly, to)
		if err != nil {
			return fmt.Errorf("to_date must be a valid date in YYYY-MM-DD format: %w", err)
		}
	}

	if from != "" && to != "" && from > to {
		return fmt.Errorf("from_date must be on or before to_date")
	}

	return nil
}
