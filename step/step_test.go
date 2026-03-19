package step

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jarlex/gommander/httpclient"
	"github.com/jarlex/gommander/report"
	"github.com/jarlex/gommander/request"
	"github.com/jarlex/gommander/task"
)

func TestReadParsesValidStep(t *testing.T) {
	stepFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "steps", "main.json")
	tasks := map[string]*task.Task{"login": {Name: "login"}}

	s, err := Read(stepFile, tasks)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if s.Name != "main" {
		t.Fatalf("unexpected step name: %s", s.Name)
	}
}

func TestReadRejectsMalformedJSON(t *testing.T) {
	stepFile := filepath.Join("..", "testdata", "fixtures", "malformed", "step-invalid.json")

	_, err := Read(stepFile, map[string]*task.Task{})
	if err == nil {
		t.Fatal("expected malformed JSON error")
	}

	if !strings.Contains(err.Error(), "parse step file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadReturnsErrorOnMissingFile(t *testing.T) {
	_, err := Read("/nonexistent/step.json", map[string]*task.Task{})
	if err == nil {
		t.Fatal("expected error for missing file")
	}

	if !strings.Contains(err.Error(), "read step file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadRejectsUnknownTaskReference(t *testing.T) {
	stepFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "steps", "main.json")

	_, err := Read(stepFile, map[string]*task.Task{})
	if err == nil {
		t.Fatal("expected error for unknown task reference")
	}

	if !strings.Contains(err.Error(), "references unknown task") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteRunsWithValidConcurrency(t *testing.T) {
	s := &Step{Name: "valid", NumPetitions: 3, ConcurrentUsers: 2, Tasks: []*task.Task{}}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost")
	_, err := s.Execute(context.Background(), client, "http://localhost", io.Discard, nil)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestExecuteRunsConcurrentWorkersWithTasks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"ok"}`))
	}))
	defer server.Close()

	req := &request.Request{
		Name:   "step-req",
		Method: "GET",
		Path:   "/health",
		Body:   map[string]interface{}{},
	}
	tsk := &task.Task{
		Name:           "step-task",
		ExpectedStatus: 200,
		NextData:       []string{"result"},
		Request:        req,
	}

	s := &Step{
		Name:            "concurrent-step",
		NumPetitions:    4,
		ConcurrentUsers: 2,
		Tasks:           []*task.Task{tsk},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})

	res, err := s.Execute(context.Background(), client, server.URL, io.Discard, nil)
	if err != nil {
		t.Fatalf("expected concurrent step execution to succeed, got: %v", err)
	}
	if len(res.Results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(res.Results))
	}
}

func TestExecuteReturnsErrorWhenTaskFails(t *testing.T) {
	// Task with no linked request will fail
	tsk := &task.Task{
		Name: "bad-task",
	}

	s := &Step{
		Name:            "failing-step",
		NumPetitions:    1,
		ConcurrentUsers: 1,
		Tasks:           []*task.Task{tsk},
	}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost")
	res, err := s.Execute(context.Background(), client, "http://localhost", io.Discard, nil)
	if err != nil {
		t.Fatalf("expected no execution error (errors are collected in results), got: %v", err)
	}

	if len(res.Results) != 1 || res.Results[0].Err == nil {
		t.Fatalf("expected a failed result, got: %+v", res.Results)
	}
}

func TestExecuteInvokesCallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":"ok"}`))
	}))
	defer server.Close()

	req := &request.Request{
		Name:   "cb-req",
		Method: "GET",
		Path:   "/health",
	}
	tsk := &task.Task{
		Name:           "cb-task",
		ExpectedStatus: 200,
		Request:        req,
	}

	s := &Step{
		Name:            "cb-step",
		NumPetitions:    3,
		ConcurrentUsers: 1,
		Tasks:           []*task.Task{tsk},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})

	var callbackCount int
	cb := func(r report.RequestResult) {
		callbackCount++
	}

	_, err := s.Execute(context.Background(), client, server.URL, io.Discard, cb)
	if err != nil {
		t.Fatalf("expected concurrent step execution to succeed, got: %v", err)
	}
	if callbackCount != 3 {
		t.Fatalf("expected callback to be invoked 3 times, got %d", callbackCount)
	}
}
