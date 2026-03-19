package report

import (
	"encoding/json"
	"io"
)

// JSONReporter renders plan results as JSON.
type JSONReporter struct{}

// Render implements Reporter.
func (jr *JSONReporter) Render(result *PlanResult, w io.Writer) error {
	result.Summary()
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}
