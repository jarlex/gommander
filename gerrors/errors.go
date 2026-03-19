package gerrors

import (
	"errors"
	"fmt"
	"strings"
)

// ExitCoder is implemented by errors that carry a specific exit code.
type ExitCoder interface {
	ExitCode() int
}

// ValidationError represents a user/config error (exit code 1).
// It records the source file, the missing or invalid field, and a human-readable message.
type ValidationError struct {
	File    string
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.File != "" && e.Field != "" {
		return fmt.Sprintf("%s: missing required field '%s'", e.File, e.Field)
	}
	if e.File != "" {
		return fmt.Sprintf("%s: %s", e.File, e.Message)
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("missing required field '%s'", e.Field)
}

func (e *ValidationError) ExitCode() int { return 1 }

// ValidationErrors collects multiple validation errors into a single error.
type ValidationErrors struct {
	Errs []*ValidationError
}

func (e *ValidationErrors) Error() string {
	msgs := make([]string, len(e.Errs))
	for i, err := range e.Errs {
		msgs[i] = err.Error()
	}
	return strings.Join(msgs, "; ")
}

func (e *ValidationErrors) ExitCode() int { return 1 }

// Unwrap returns the individual errors for errors.As support.
func (e *ValidationErrors) Unwrap() []error {
	errs := make([]error, len(e.Errs))
	for i, err := range e.Errs {
		errs[i] = err
	}
	return errs
}

// TestFailureError represents a test/assertion failure (exit code 2).
type TestFailureError struct {
	Details string
}

func (e *TestFailureError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("test failure: %s", e.Details)
	}
	return "test failure"
}

func (e *TestFailureError) ExitCode() int { return 2 }

// ExitCode extracts the exit code from an error.
// If the error implements ExitCoder, its code is returned.
// Otherwise returns 1 (generic error).
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var ec ExitCoder
	if errors.As(err, &ec) {
		return ec.ExitCode()
	}
	return 1
}
