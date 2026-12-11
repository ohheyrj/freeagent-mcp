package timeslips

import (
	"fmt"
	"regexp"
	"strings"
)

var decimalHoursPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func validateTimeslipHours(hours string) error {
	if !decimalHoursPattern.MatchString(hours) ||
		!strings.ContainsAny(hours, "123456789") {
		return fmt.Errorf("hours must be a positive decimal, for example 1.5")
	}
	return nil
}
