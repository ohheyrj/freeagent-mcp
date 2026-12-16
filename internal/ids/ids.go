// Package ids validates FreeAgent resource IDs supplied as tool inputs.
package ids

import (
	"fmt"
	"strconv"
)

// ValidatePositive checks that value is a positive base-10 uint64 ID.
func ValidatePositive(field, value string) error {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return fmt.Errorf("%s must be a positive numeric ID", field)
	}
	return nil
}
