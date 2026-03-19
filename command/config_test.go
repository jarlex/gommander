package command

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestReadLoadsValidConfig(t *testing.T) {
	configDir := filepath.Join("..", "testdata", "fixtures", "valid-plan")

	cfg, err := Read(configDir)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if cfg == nil || cfg.Plan == nil {
		t.Fatal("expected config plan to be loaded")
	}

	if cfg.Plan.Name != "valid-plan" {
		t.Fatalf("unexpected plan name: %s", cfg.Plan.Name)
	}
}

func TestReadReturnsErrorForMissingFolder(t *testing.T) {
	_, err := Read(filepath.Join("..", "testdata", "fixtures", "missing-plan"))
	if err == nil {
		t.Fatal("expected error for missing config folder")
	}

	if !strings.Contains(err.Error(), "read requests dir") {
		t.Fatalf("unexpected error: %v", err)
	}
}
