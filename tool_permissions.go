package main

import (
	"fmt"
	"log/slog"
	"os"
)

type toolPermissions struct {
	TimeslipsCreate bool
	TimeslipsUpdate bool
	TimeslipsDelete bool
}

func readBoolEnv(name string) (bool, error) {
	switch value := os.Getenv(name); value {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("%s must be true or false, got %q", name, value)
	}
}

func loadToolPermissions() (toolPermissions, error) {
	var perms toolPermissions

	flags := []struct {
		name string
		dest *bool
	}{
		{"FA_TIMESLIPS_CREATE", &perms.TimeslipsCreate},
		{"FA_TIMESLIPS_UPDATE", &perms.TimeslipsUpdate},
		{"FA_TIMESLIPS_DELETE", &perms.TimeslipsDelete},
	}

	for _, flag := range flags {
		enabled, err := readBoolEnv(flag.name)
		if err != nil {
			return toolPermissions{}, err
		}
		*flag.dest = enabled
	}

	slog.Info("Tool permissions loaded", "permissions", perms)
	return perms, nil
}
