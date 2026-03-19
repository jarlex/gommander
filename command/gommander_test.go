package command

import (
	"testing"

	"github.com/jarlex/gommander/gerrors"
	"github.com/jarlex/gommander/plan"
	"github.com/spf13/cobra"
)

func resetFlags() {
	dryRun = false
	format = "table"
	verbose = false
	quiet = false
	timeout = ""
	cnf = nil
}

func TestCommandFlags(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		setupPlan   func()
		expectError bool
		checkError  func(error) bool
	}{
		{
			name: "No plan loaded",
			args: []string{},
			setupPlan: func() {
				cnf = nil
			},
			expectError: true,
		},
		{
			name: "Mutually exclusive flags (verbose and quiet)",
			args: []string{"--verbose", "--quiet"},
			setupPlan: func() {
				cnf = &Config{Plan: &plan.Plan{Name: "Test"}}
			},
			expectError: true,
			checkError: func(err error) bool {
				_, ok := err.(*gerrors.ValidationError)
				return ok
			},
		},
		{
			name: "Invalid format",
			args: []string{"--format", "invalid"},
			setupPlan: func() {
				cnf = &Config{Plan: &plan.Plan{Name: "Test"}}
			},
			expectError: true,
			checkError: func(err error) bool {
				_, ok := err.(*gerrors.ValidationError)
				return ok
			},
		},
		{
			name: "Dry run",
			args: []string{"--dry-run"},
			setupPlan: func() {
				cnf = &Config{Plan: &plan.Plan{Name: "Test"}}
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetFlags()
			cmd := &cobra.Command{RunE: rootCmd.RunE}

			// Parse flags directly
			_ = rootCmd.PersistentFlags().Parse(tt.args)

			tt.setupPlan()

			err := cmd.RunE(cmd, []string{})
			if tt.expectError {
				if err == nil {
					t.Fatalf("Expected error, got nil")
				}
				if tt.checkError != nil && !tt.checkError(err) {
					t.Fatalf("Error did not match expected type: %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("Expected no error, got %v", err)
				}
			}
		})
	}
}
