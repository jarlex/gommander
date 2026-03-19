package report

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

// TableReporter renders plan results as an aligned text table.
type TableReporter struct {
	Verbose bool
	Quiet   bool
}

// Render implements Reporter.
func (tr *TableReporter) Render(result *PlanResult, w io.Writer) error {
	result.Summary()

	if !tr.Quiet {
		tw := tabwriter.NewWriter(w, 0, 8, 2, ' ', 0)
		fmt.Fprintln(tw, "STEP\tUSER\tTASK\tDURATION\tSTATUS\tERROR")

		for _, step := range result.Steps {
			if tr.Verbose {
				for _, req := range step.Results {
					status := "PASS"
					if !req.Passed() {
						status = "FAIL"
					}
					errStr := req.ErrMessage
					if req.Err != nil && errStr == "" {
						errStr = req.Err.Error()
					} else if !req.Passed() && errStr == "" {
						errStr = fmt.Sprintf("expected %d, got %d", req.ExpectedStatus, req.StatusCode)
					}

					fmt.Fprintf(tw, "%s\t%d\t%s\t%v\t%s\t%s\n",
						req.StepName, req.User, req.TaskName, req.Duration, status, errStr)
				}
			} else {
				_, passed, failed := step.Counts()
				fmt.Fprintf(tw, "%s\t-\t-\t%v\t%d PASS / %d FAIL\t\n", step.Name, step.Duration, passed, failed)
			}
		}
		tw.Flush()
		fmt.Fprintln(w)
	}

	// Always print summary
	fmt.Fprintln(w, "--- Summary ---")
	fmt.Fprintf(w, "Plan: %s\n", result.Name)
	fmt.Fprintf(w, "Total Requests: %d\n", result.Total)
	fmt.Fprintf(w, "Passed: %d\n", result.Passed)
	fmt.Fprintf(w, "Failed: %d\n", result.Failed)
	fmt.Fprintf(w, "Total Duration: %v\n", result.Duration)
	if result.Total > 0 {
		var totalReqDur time.Duration
		for _, s := range result.Steps {
			for _, r := range s.Results {
				totalReqDur += r.Duration
			}
		}
		avg := totalReqDur / time.Duration(result.Total)
		fmt.Fprintf(w, "Average Duration: %v\n", avg)
	}

	return nil
}
