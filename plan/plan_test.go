package plan

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jarlex/gommander/request"
	"github.com/jarlex/gommander/step"
	"github.com/jarlex/gommander/task"
)

func TestReadParsesValidPlan(t *testing.T) {
	planFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "plan.json")
	steps := map[string]*step.Step{
		"main": {Name: "main"},
	}

	p, err := Read(planFile, steps)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if p.Name != "valid-plan" {
		t.Fatalf("unexpected plan name: %s", p.Name)
	}

	if len(p.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(p.Steps))
	}
}

func TestReadReturnsErrorOnMalformedJSON(t *testing.T) {
	planFile := filepath.Join("..", "testdata", "fixtures", "malformed", "plan-invalid.json")

	_, err := Read(planFile, map[string]*step.Step{})
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}

	if !strings.Contains(err.Error(), "parse plan file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadReturnsErrorOnUnknownStepReference(t *testing.T) {
	planFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "plan.json")

	_, err := Read(planFile, map[string]*step.Step{})
	if err == nil {
		t.Fatal("expected error for missing step reference")
	}

	if !strings.Contains(err.Error(), "references unknown step") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadReturnsErrorOnMissingFile(t *testing.T) {
	_, err := Read("/nonexistent/plan.json", map[string]*step.Step{})
	if err == nil {
		t.Fatal("expected error for missing file")
	}

	if !strings.Contains(err.Error(), "read plan file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteRunsPlanWithNoAuth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"ok"}`))
	}))
	defer server.Close()

	req := &request.Request{
		Name:   "test-request",
		Method: "POST",
		Path:   "/login",
		Body:   map[string]interface{}{"user": "test"},
	}
	tsk := &task.Task{
		Name:           "test-task",
		ExpectedStatus: 200,
		NextData:       []string{"token"},
		Request:        req,
	}
	stp := &step.Step{
		Name:            "test-step",
		NumPetitions:    1,
		ConcurrentUsers: 1,
		Tasks:           []*task.Task{tsk},
	}

	p := &Plan{
		Name:  "test-plan",
		URL:   server.URL,
		Steps: []*step.Step{stp},
	}

	err := p.Execute(context.Background())
	if err != nil {
		t.Fatalf("expected plan execute to succeed, got: %v", err)
	}
}

func TestExecuteRunsPlanWithBasicAuth(t *testing.T) {
	var receivedAuth bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user, pass, ok := req.BasicAuth()
		if ok && user == "admin" && pass == "secret" {
			receivedAuth = true
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"token":"ok"}`))
	}))
	defer server.Close()

	req := &request.Request{
		Name:   "auth-request",
		Method: "GET",
		Path:   "/protected",
		Body:   map[string]interface{}{},
	}
	tsk := &task.Task{
		Name:           "auth-task",
		ExpectedStatus: 200,
		NextData:       []string{"token"},
		Request:        req,
	}
	stp := &step.Step{
		Name:            "auth-step",
		NumPetitions:    1,
		ConcurrentUsers: 1,
		Tasks:           []*task.Task{tsk},
	}

	p := &Plan{
		Name:     "auth-plan",
		URL:      server.URL,
		AuthType: "basic",
		AuthUser: "admin",
		AuthPass: "secret",
		Steps:    []*step.Step{stp},
	}

	err := p.Execute(context.Background())
	if err != nil {
		t.Fatalf("expected auth plan execute to succeed, got: %v", err)
	}

	if !receivedAuth {
		t.Fatal("expected basic auth credentials to be sent")
	}
}

func TestExecuteReturnsErrorOnStepFailure(t *testing.T) {
	// step with 0 ConcurrentUsers will fail validation
	stp := &step.Step{
		Name:            "bad-step",
		NumPetitions:    1,
		ConcurrentUsers: 0,
	}

	p := &Plan{
		Name:  "fail-plan",
		URL:   "http://localhost:1",
		Steps: []*step.Step{stp},
	}

	err := p.Execute(context.Background())
	if err == nil {
		t.Fatal("expected error from step execution failure")
	}

	if !strings.Contains(err.Error(), "concurrentUsers > 0") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteWithEmptySteps(t *testing.T) {
	p := &Plan{
		Name:  "empty-steps",
		URL:   "http://localhost:1",
		Steps: []*step.Step{},
	}

	err := p.Execute(context.Background())
	if err != nil {
		t.Fatalf("expected execute with no steps to succeed, got: %v", err)
	}
}
