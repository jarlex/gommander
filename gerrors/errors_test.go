package gerrors

import (
	"errors"
	"fmt"
	"testing"
)

func TestValidationErrorExitCode(t *testing.T) {
	ve := &ValidationError{File: "plan.json", Field: "name"}
	if ve.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d", ve.ExitCode())
	}
}

func TestTestFailureErrorExitCode(t *testing.T) {
	tfe := &TestFailureError{Details: "status mismatch"}
	if tfe.ExitCode() != 2 {
		t.Fatalf("expected exit code 2, got %d", tfe.ExitCode())
	}
}

func TestExitCodeTable(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{"nil error", nil, 0},
		{"validation error", &ValidationError{Field: "url"}, 1},
		{"test failure error", &TestFailureError{Details: "fail"}, 2},
		{"wrapped validation error", fmt.Errorf("wrap: %w", &ValidationError{Field: "x"}), 1},
		{"wrapped test failure", fmt.Errorf("wrap: %w", &TestFailureError{Details: "x"}), 2},
		{"generic error", fmt.Errorf("something went wrong"), 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExitCode(tt.err)
			if got != tt.expected {
				t.Fatalf("ExitCode(%v) = %d, want %d", tt.err, got, tt.expected)
			}
		})
	}
}

func TestValidationErrorErrorString(t *testing.T) {
	tests := []struct {
		name     string
		err      *ValidationError
		contains string
	}{
		{
			"file and field",
			&ValidationError{File: "plan.json", Field: "name"},
			"plan.json: missing required field 'name'",
		},
		{
			"file and message",
			&ValidationError{File: "step.json", Message: "custom message"},
			"step.json: custom message",
		},
		{
			"field only",
			&ValidationError{Field: "method"},
			"missing required field 'method'",
		},
		{
			"message only",
			&ValidationError{Message: "something wrong"},
			"something wrong",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.contains {
				t.Fatalf("Error() = %q, want %q", got, tt.contains)
			}
		})
	}
}

func TestTestFailureErrorString(t *testing.T) {
	tests := []struct {
		name     string
		err      *TestFailureError
		expected string
	}{
		{"with details", &TestFailureError{Details: "status 500"}, "test failure: status 500"},
		{"without details", &TestFailureError{}, "test failure"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.expected {
				t.Fatalf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestErrorsAsValidationError(t *testing.T) {
	original := &ValidationError{File: "request.json", Field: "path"}
	wrapped := fmt.Errorf("config error: %w", original)

	var ve *ValidationError
	if !errors.As(wrapped, &ve) {
		t.Fatal("expected errors.As to find ValidationError")
	}
	if ve.File != "request.json" {
		t.Fatalf("expected file 'request.json', got %q", ve.File)
	}
}

func TestErrorsAsTestFailureError(t *testing.T) {
	original := &TestFailureError{Details: "timeout"}
	wrapped := fmt.Errorf("execution: %w", original)

	var tfe *TestFailureError
	if !errors.As(wrapped, &tfe) {
		t.Fatal("expected errors.As to find TestFailureError")
	}
	if tfe.Details != "timeout" {
		t.Fatalf("expected details 'timeout', got %q", tfe.Details)
	}
}

func TestValidationErrorsCollectsMultiple(t *testing.T) {
	errs := &ValidationErrors{
		Errs: []*ValidationError{
			{File: "plan.json", Field: "name"},
			{File: "plan.json", Field: "url"},
		},
	}

	if errs.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d", errs.ExitCode())
	}

	msg := errs.Error()
	if msg != "plan.json: missing required field 'name'; plan.json: missing required field 'url'" {
		t.Fatalf("unexpected error message: %s", msg)
	}

	// Test that errors.As can unwrap to individual ValidationError
	var ve *ValidationError
	if !errors.As(errs, &ve) {
		t.Fatal("expected errors.As to find ValidationError inside ValidationErrors")
	}
}
