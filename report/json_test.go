package report

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestJSONReporter_Render(t *testing.T) {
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
				},
			},
		},
	}

	var buf bytes.Buffer
	reporter := &JSONReporter{}
	err := reporter.Render(result, &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, `"name": "Test Plan"`) {
		t.Errorf("missing plan name in json")
	}
	if !strings.Contains(out, `"total": 1`) {
		t.Errorf("missing correct total in json")
	}
}
