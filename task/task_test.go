package task

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jarlex/gommander/httpclient"
	"github.com/jarlex/gommander/request"
)

func testRequests() map[string]*request.Request {
	return map[string]*request.Request{
		"login-request": {
			Name:       "login-request",
			Method:     "POST",
			Path:       "/login",
			ParamsBody: []string{"password"},
			Body:       map[string]interface{}{},
		},
		"legacy-request": {
			Name:       "legacy-request",
			Method:     "POST",
			Path:       "/legacy",
			ParamsBody: []string{"token"},
			Body:       map[string]interface{}{},
		},
	}
}

func TestReadAcceptsCanonicalPreviousData(t *testing.T) {
	taskFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "tasks", "login.json")

	tk, err := Read(taskFile, testRequests())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if tk.Name != "login" {
		t.Fatalf("unexpected task name: %s", tk.Name)
	}
}

func TestReadRejectsLegacyPreviousData(t *testing.T) {
	taskFile := filepath.Join("..", "testdata", "fixtures", "legacy", "task-legacy-previous-data.json")

	_, err := Read(taskFile, testRequests())
	if err == nil {
		t.Fatal("expected error for legacy previusData")
	}

	if !strings.Contains(err.Error(), "migrate to canonical 'previousData'") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadRejectsMalformedJSON(t *testing.T) {
	taskFile := filepath.Join("..", "testdata", "fixtures", "malformed", "task-invalid.json")

	_, err := Read(taskFile, testRequests())
	if err == nil {
		t.Fatal("expected malformed JSON error")
	}

	if !strings.Contains(err.Error(), "parse task file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadRejectsUnknownRequest(t *testing.T) {
	taskFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "tasks", "login.json")

	_, err := Read(taskFile, map[string]*request.Request{})
	if err == nil {
		t.Fatal("expected unknown request error")
	}

	if !strings.Contains(err.Error(), "references unknown request") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadReturnsErrorForMissingFile(t *testing.T) {
	_, err := Read("/nonexistent/task.json", map[string]*request.Request{})
	if err == nil {
		t.Fatal("expected error for missing file")
	}

	if !strings.Contains(err.Error(), "read task file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteRejectsMissingPreviousData(t *testing.T) {
	tk := &Task{PreviousData: []string{"token"}, Request: &request.Request{}}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost")
	_, _, _, err := tk.Execute(context.Background(), client, "http://localhost", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected missing previous data error")
	}

	if !strings.Contains(err.Error(), "mandatory and not present in previousData") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteRejectsTaskWithoutRequest(t *testing.T) {
	tk := &Task{Name: "no-request"}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost")
	_, _, _, err := tk.Execute(context.Background(), client, "http://localhost", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected missing request error")
	}

	if !strings.Contains(err.Error(), "has no request linked") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteRejectsUnexpectedStatus(t *testing.T) {
	tk := &Task{
		ExpectedStatus: 200,
		Request: &request.Request{
			Method: "GET",
			Path:   "/",
		},
	}

	client := httpclient.NewWithDoer(&doerStub{status: 500, body: `{"token":"ok"}`}, "http://localhost")
	_, _, _, err := tk.Execute(context.Background(), client, "http://localhost", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected status mismatch error")
	}

	if !strings.Contains(err.Error(), "expected status") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteSucceedsAndReturnsNextData(t *testing.T) {
	tk := &Task{
		Name:           "success-task",
		ExpectedStatus: 200,
		NextData:       []string{"token"},
		Request: &request.Request{
			Method: "POST",
			Path:   "/login",
			Body:   map[string]interface{}{"user": "test"},
		},
	}

	client := httpclient.NewWithDoer(&doerStub{status: 200, body: `{"token":"abc123"}`}, "http://localhost")
	nextData, _, duration, err := tk.Execute(context.Background(), client, "http://localhost", map[string]interface{}{})
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	if duration < 0 {
		t.Fatalf("expected positive duration, got %v", duration)
	}

	if nextData["token"] != "abc123" {
		t.Fatalf("expected token=abc123 in nextData, got %v", nextData["token"])
	}
}

func TestExecuteSucceedsWithPreviousData(t *testing.T) {
	tk := &Task{
		Name:           "chain-task",
		ExpectedStatus: 200,
		PreviousData:   []string{"session"},
		NextData:       []string{"result"},
		Request: &request.Request{
			Method: "POST",
			Path:   "/action",
			Body:   map[string]interface{}{},
		},
	}

	client := httpclient.NewWithDoer(&doerStub{status: 200, body: `{"result":"done"}`}, "http://localhost")
	nextData, _, _, err := tk.Execute(context.Background(), client, "http://localhost", map[string]interface{}{"session": "xyz"})
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	if nextData["result"] != "done" {
		t.Fatalf("expected result=done, got %v", nextData["result"])
	}
}

func TestExecuteRejectsMissingNextDataWhenEmpty(t *testing.T) {
	// When the response field exists but is empty string, nextData validation fails.
	tk := &Task{
		Name:           "empty-next",
		ExpectedStatus: 200,
		NextData:       []string{"status"},
		Request: &request.Request{
			Method: "GET",
			Path:   "/",
			Body:   map[string]interface{}{},
		},
	}

	client := httpclient.NewWithDoer(&doerStub{status: 200, body: `{"status":""}`}, "http://localhost")
	_, _, _, err := tk.Execute(context.Background(), client, "http://localhost", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for empty nextData field in response")
	}

	if !strings.Contains(err.Error(), "mandatory and not present in nextData") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteWithNilPreviousDataSucceeds(t *testing.T) {
	tk := &Task{
		Name:           "no-prev",
		ExpectedStatus: 200,
		PreviousData:   nil,
		Request: &request.Request{
			Method: "GET",
			Path:   "/",
			Body:   map[string]interface{}{},
		},
	}

	client := httpclient.NewWithDoer(&doerStub{status: 200, body: `{"ok":true}`}, "http://localhost")
	_, _, _, err := tk.Execute(context.Background(), client, "http://localhost", nil)
	if err != nil {
		t.Fatalf("expected success with nil previousData, got: %v", err)
	}
}

type doerStub struct {
	status int
	body   string
	err    error
}

func (d *doerStub) Do(_ *http.Request) (*http.Response, error) {
	if d.err != nil {
		return nil, d.err
	}

	return &http.Response{
		StatusCode: d.status,
		Body:       io.NopCloser(strings.NewReader(d.body)),
	}, nil
}
