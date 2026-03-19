package main_test

import (
	"os"
	"os/exec"
	"testing"
)

func TestMainExitCodes(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "gommander-test", "main.go")
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to build binary: %v", err)
	}
	defer os.Remove("gommander-test")

	tests := []struct {
		name     string
		args     []string
		wantExit int
	}{
		{
			name:     "Invalid command",
			args:     []string{"--invalid"},
			wantExit: 1,
		},
		{
			name:     "Help command",
			args:     []string{"--help"},
			wantExit: 0,
		},
		{
			name:     "No plan loaded",
			args:     []string{"--config", "nonexistent.yml"},
			wantExit: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("./gommander-test", tt.args...)
			err := cmd.Run()

			exitCode := 0
			if err != nil {
				if exitError, ok := err.(*exec.ExitError); ok {
					exitCode = exitError.ExitCode()
				} else {
					t.Fatalf("Failed to run binary: %v", err)
				}
			}

			if exitCode != tt.wantExit {
				t.Errorf("Expected exit code %d, got %d", tt.wantExit, exitCode)
			}
		})
	}
}
