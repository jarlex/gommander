package report

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestTableReporter_Render(t *testing.T) {
	result := &PlanResult{
		Name:     "Test Plan",
		Duration: 10 * time.Millisecond,
		Steps: []StepResult{
			{
				Name:     "Step 1",
				Duration: 5 * time.Millisecond,
				Results: []RequestResult{
					{
						StepName:       "Step 1",
						TaskName:       "Task 1",
						RequestName:    "Req 1",
						User:           1,
						Petition:       1,
						Duration:       2 * time.Millisecond,
						StatusCode:     200,
						ExpectedStatus: 200,
					},
					{
						StepName:       "Step 1",
						TaskName:       "Task 2",
						RequestName:    "Req 2",
						User:           1,
						Petition:       1,
						Duration:       2 * time.Millisecond,
						StatusCode:     404,
						ExpectedStatus: 200,
						ErrMessage:     "expected 200, got 404",
					},
				},
			},
		},
	}

	tests := []struct {
		name    string
		verbose bool
		quiet   bool
		check   string
	}{
		{"default", false, false, "1 PASS / 1 FAIL"},
		{"verbose", true, false, "Task 1"},
		{"quiet", false, true, "--- Summary ---"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			reporter := &TableReporter{Verbose: tt.verbose, Quiet: tt.quiet}
			err := reporter.Render(result, &buf)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			out := buf.String()
			if !strings.Contains(out, tt.check) {
				t.Errorf("expected %q in output, got: %s", tt.check, out)
			}
			if !strings.Contains(out, "Total Requests: 2") {
				t.Errorf("missing summary in %s", tt.name)
			}
		})
	}
}
