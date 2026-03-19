package report

import "io"

// Reporter renders plan execution results to a writer.
type Reporter interface {
	Render(result *PlanResult, w io.Writer) error
}
