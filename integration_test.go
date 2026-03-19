package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/jarlex/gommander/command"
)

func TestPlanStepTaskRequestWiringLoadsAndExecutes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/login" {
			t.Fatalf("unexpected path: %s", req.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"ok"}`))
	}))
	defer server.Close()

	configDir := filepath.Join("testdata", "fixtures", "valid-plan")

	cfg, err := command.Read(configDir)
	if err != nil {
		t.Fatalf("failed loading config: %v", err)
	}

	cfg.Plan.URL = server.URL

	if _, err := cfg.Plan.Execute(context.Background(), io.Discard, nil); err != nil {
		t.Fatalf("plan execution failed: %v", err)
	}
}

// TestLintFailureBlocksSuccess validates spec scenario "Lint failure blocks success":
// code that violates configured lint rules causes golangci-lint to exit non-zero.
func TestLintFailureBlocksSuccess(t *testing.T) {
	// Skip if golangci-lint is not available
	lintBin, err := exec.LookPath("golangci-lint")
	if err != nil {
		t.Skip("golangci-lint not available in PATH, skipping lint validation test")
	}

	// Create a temporary directory with a Go file that has a deliberate lint violation
	tmpDir := t.TempDir()

	// Write a go.mod so golangci-lint treats it as a module
	goMod := []byte("module lintfailtest\n\ngo 1.26\n")
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), goMod, 0644); err != nil {
		t.Fatalf("failed to write go.mod: %v", err)
	}

	// Write code with an unused variable — triggers "unused" linter violation
	badCode := []byte(`package lintfailtest

func Bad() {
	x := 42
	_ = x
	y := 10
}
`)
	if err := os.WriteFile(filepath.Join(tmpDir, "bad.go"), badCode, 0644); err != nil {
		t.Fatalf("failed to write bad.go: %v", err)
	}

	// Copy our .golangci.yml so the same lint config applies
	cfgSrc, err := os.ReadFile(".golangci.yml")
	if err != nil {
		t.Fatalf("failed to read project .golangci.yml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, ".golangci.yml"), cfgSrc, 0644); err != nil {
		t.Fatalf("failed to write .golangci.yml: %v", err)
	}

	cmd := exec.Command(lintBin, "run", "./...")
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatalf("expected golangci-lint to exit non-zero for lint-violating code, but it succeeded.\nOutput: %s", string(output))
	}

	// Verify it's an exit error (non-zero), not a crash
	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() == 0 {
			t.Fatalf("expected non-zero exit code from golangci-lint")
		}
		// Success: lint failure was detected and blocked success
	} else {
		t.Fatalf("expected ExitError from golangci-lint, got: %v", err)
	}
}
