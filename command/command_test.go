package command

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func resetRootCommandArgs() {
	rootCmd.SetArgs([]string{})
	cnf = nil
}

func TestExecuteReturnsErrorForUnknownCommand(t *testing.T) {
	t.Cleanup(resetRootCommandArgs)
	cfgFile = ""
	rootCmd.SetArgs([]string{"unknown-command"})

	err := Execute()
	if err == nil {
		t.Fatal("expected error for unknown command")
	}
}

func TestExecuteReturnsErrorWhenConfigIsMissing(t *testing.T) {
	t.Cleanup(resetRootCommandArgs)
	cfgFile = ""
	rootCmd.SetArgs([]string{"--config", filepath.Join("..", "testdata", "fixtures", "does-not-exist")})

	err := Execute()
	if err == nil {
		t.Fatal("expected error when config path is missing")
	}
}

// TestExecuteRunsValidCommandThroughCobra exercises the full Cobra command flow
// with a valid config: PersistentPreRunE loads config, RunE executes the plan.
// This covers spec scenario "Execute selected command through Cobra".
func TestExecuteRunsValidCommandThroughCobra(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"test-ok"}`))
	}))
	defer server.Close()

	t.Cleanup(resetRootCommandArgs)

	// Load config via the Cobra PersistentPreRunE path by setting --config
	configDir := filepath.Join("..", "testdata", "fixtures", "valid-plan")
	rootCmd.SetArgs([]string{"--config", configDir})

	// Intercept: after initConfig loads, override the plan URL to our test server
	origPreRunE := rootCmd.PersistentPreRunE
	rootCmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if err := origPreRunE(cmd, args); err != nil {
			return err
		}
		// Point plan at the test server so Execute actually succeeds
		cnf.Plan.URL = server.URL
		return nil
	}
	t.Cleanup(func() {
		rootCmd.PersistentPreRunE = origPreRunE
	})

	err := Execute()
	if err != nil {
		t.Fatalf("expected Execute to succeed through Cobra flow, got: %v", err)
	}
}
