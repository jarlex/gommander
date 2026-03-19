package report

import "time"

// RequestResult captures the outcome of a single HTTP request within a step execution.
type RequestResult struct {
	StepName       string        `json:"stepName"`
	TaskName       string        `json:"taskName"`
	RequestName    string        `json:"requestName"`
	User           int           `json:"user"`
	Petition       int           `json:"petition"`
	Duration       time.Duration `json:"duration"`
	StatusCode     int           `json:"statusCode"`
	ExpectedStatus int           `json:"expectedStatus"`
	Err            error         `json:"-"`
	ErrMessage     string        `json:"error,omitempty"`
}

// Passed returns true if the request status matched the expected status and no error occurred.
func (r *RequestResult) Passed() bool {
	return r.Err == nil && r.StatusCode == r.ExpectedStatus
}

// StepResult aggregates all request results for a single step execution.
type StepResult struct {
	Name     string          `json:"name"`
	Results  []RequestResult `json:"results"`
	Duration time.Duration   `json:"duration"`
}

// Counts returns the total, passed, and failed counts for this step.
func (s *StepResult) Counts() (total, passed, failed int) {
	total = len(s.Results)
	for _, r := range s.Results {
		if r.Passed() {
			passed++
		} else {
			failed++
		}
	}
	failed = total - passed
	return
}

// PlanResult aggregates all step results for a complete plan execution.
type PlanResult struct {
	Name     string        `json:"name"`
	Steps    []StepResult  `json:"steps"`
	Duration time.Duration `json:"duration"`
	Total    int           `json:"total"`
	Passed   int           `json:"passed"`
	Failed   int           `json:"failed"`
}

// Summary computes the aggregate counts from all steps.
func (p *PlanResult) Summary() {
	p.Total = 0
	p.Passed = 0
	p.Failed = 0
	for _, s := range p.Steps {
		total, passed, failed := s.Counts()
		p.Total += total
		p.Passed += passed
		p.Failed += failed
	}
}
