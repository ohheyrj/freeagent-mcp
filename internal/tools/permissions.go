package tools

import (
	"fmt"
	"log/slog"
	"os"
)

type Permissions struct {
	TimeslipsCreate                   bool
	TimeslipsUpdate                   bool
	TimeslipsDelete                   bool
	BankTransactionExplanationCreate  bool
	BankTransactionExplanationApprove bool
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

func LoadPermissions() (Permissions, error) {
	var perms Permissions

	flags := []struct {
		name string
		dest *bool
	}{
		{"FA_TIMESLIPS_CREATE", &perms.TimeslipsCreate},
		{"FA_TIMESLIPS_UPDATE", &perms.TimeslipsUpdate},
		{"FA_TIMESLIPS_DELETE", &perms.TimeslipsDelete},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_CREATE", &perms.BankTransactionExplanationCreate},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE", &perms.BankTransactionExplanationApprove},
	}

	for _, flag := range flags {
		enabled, err := readBoolEnv(flag.name)
		if err != nil {
			return Permissions{}, err
		}
		*flag.dest = enabled
	}

	slog.Info("Tool permissions loaded", "permissions", perms)
	return perms, nil
}
