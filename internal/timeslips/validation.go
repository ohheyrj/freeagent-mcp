package timeslips

import (
	"fmt"
	"regexp"
	"strconv"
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

func validatePositiveID(field, value string) error {
	output, err := strconv.ParseUint(value, 10, 64)
	if err != nil || output == 0 {
		return fmt.Errorf("%s: field must be a positive numeric ID", field)
	}
	return nil
}
