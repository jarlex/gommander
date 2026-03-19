package request

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jarlex/gommander/httpclient"
)

func TestReadAcceptsCanonicalParamsBody(t *testing.T) {
	requestFile := filepath.Join("..", "testdata", "fixtures", "valid-plan", "requests", "request-with-params-body.json")

	r, err := Read(requestFile)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(r.ParamsBody) != 1 || r.ParamsBody[0] != "password" {
		t.Fatalf("expected canonical paramsBody to be loaded, got %+v", r.ParamsBody)
	}
}

func TestReadRejectsLegacyParamsBody(t *testing.T) {
	requestFile := filepath.Join("..", "testdata", "fixtures", "legacy", "request-legacy-params-body.json")

	_, err := Read(requestFile)
	if err == nil {
		t.Fatal("expected error for legacy ParamsBody")
	}

	if !strings.Contains(err.Error(), "migrate to canonical 'paramsBody'") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadRejectsMalformedJSON(t *testing.T) {
	requestFile := filepath.Join("..", "testdata", "fixtures", "malformed", "request-invalid.json")

	_, err := Read(requestFile)
	if err == nil {
		t.Fatal("expected malformed JSON error")
	}

	if !strings.Contains(err.Error(), "parse request file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCloneMapDeepCopiesNestedValues(t *testing.T) {
	original := map[string]interface{}{
		"nested": map[string]interface{}{
			"k": "v",
		},
		"list": []interface{}{map[string]interface{}{"x": 1}},
	}

	cloned := cloneMap(original)

	clonedNested := cloned["nested"].(map[string]interface{})
	clonedNested["k"] = "changed"

	clonedList := cloned["list"].([]interface{})
	clonedList[0].(map[string]interface{})["x"] = 2

	origNested := original["nested"].(map[string]interface{})
	if origNested["k"] != "v" {
		t.Fatalf("expected original nested map unchanged, got %v", origNested["k"])
	}

	origList := original["list"].([]interface{})
	if origList[0].(map[string]interface{})["x"] != 1 {
		t.Fatalf("expected original nested slice map unchanged, got %v", origList[0])
	}
}

func TestCloneMapReturnsEmptyMapForNil(t *testing.T) {
	cloned := cloneMap(nil)
	if cloned == nil {
		t.Fatal("expected non-nil empty map from cloneMap(nil)")
	}
	if len(cloned) != 0 {
		t.Fatalf("expected empty map, got %v", cloned)
	}
}

func TestReadReturnsErrorForMissingFile(t *testing.T) {
	_, err := Read("/nonexistent/request.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}

	if !strings.Contains(err.Error(), "read request file") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteWithURLParams(t *testing.T) {
	var receivedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		receivedPath = req.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:      "url-params",
		Method:    "GET",
		Path:      "/users/42",
		ParamsURL: []string{},
		Body:      map[string]interface{}{},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})
	_, _, _, err := r.Execute(context.Background(), client, server.URL, map[string]interface{}{"id": "42"})
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	if receivedPath != "/users/42" {
		t.Fatalf("expected path /users/42, got %s", receivedPath)
	}
}

func TestExecuteWithURLParamsSubstitution(t *testing.T) {
	var receivedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		receivedPath = req.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:      "url-params",
		Method:    "GET",
		Path:      "/users/{{id}}",
		ParamsURL: []string{"id"},
		Body:      map[string]interface{}{},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})
	_, _, _, err := r.Execute(context.Background(), client, server.URL, map[string]interface{}{"id": "42"})
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	if receivedPath != "/users/42" {
		t.Fatalf("expected path /users/42, got %s", receivedPath)
	}
}

func TestExecuteWithURLParamsNumeric(t *testing.T) {
	var receivedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		receivedPath = req.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:      "numeric-param",
		Method:    "GET",
		Path:      "/item/{{count}}",
		ParamsURL: []string{"count"},
		Body:      map[string]interface{}{},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})
	_, _, _, err := r.Execute(context.Background(), client, server.URL, map[string]interface{}{"count": float64(99)})
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	if !strings.HasPrefix(receivedPath, "/item/99") {
		t.Fatalf("expected path starting with /item/99, got %s", receivedPath)
	}
}

func TestExecuteReturnsErrorForMissingURLParam(t *testing.T) {
	r := &Request{
		Name:      "missing-param",
		Method:    "GET",
		Path:      "/users/{{id}}",
		ParamsURL: []string{"id"},
		Body:      map[string]interface{}{},
	}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost:1")
	_, _, _, err := r.Execute(context.Background(), client, "http://localhost:1", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing URL param")
	}

	if !strings.Contains(err.Error(), "necessary param id not present") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteReturnsErrorForEmptyURLParam(t *testing.T) {
	r := &Request{
		Name:      "empty-param",
		Method:    "GET",
		Path:      "/users/{{id}}",
		ParamsURL: []string{"id"},
		Body:      map[string]interface{}{},
	}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost:1")
	_, _, _, err := r.Execute(context.Background(), client, "http://localhost:1", map[string]interface{}{"id": ""})
	if err == nil {
		t.Fatal("expected error for empty URL param")
	}

	if !strings.Contains(err.Error(), "necessary param id not present") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteReturnsErrorForMissingBodyParam(t *testing.T) {
	r := &Request{
		Name:       "missing-body-param",
		Method:     "POST",
		Path:       "/submit",
		ParamsBody: []string{"token"},
		Body:       map[string]interface{}{},
	}

	client := httpclient.NewWithDoer(http.DefaultClient, "http://localhost:1")
	_, _, _, err := r.Execute(context.Background(), client, "http://localhost:1", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for missing body param")
	}

	if !strings.Contains(err.Error(), "necessary param token not present") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteUsesRequestURLWhenSet(t *testing.T) {
	var receivedHost string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		receivedHost = req.Host
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:   "custom-url",
		Method: "GET",
		URL:    server.URL,
		Path:   "/endpoint",
		Body:   map[string]interface{}{},
	}

	client := httpclient.New(httpclient.Config{BaseURL: "http://should-not-use:1", InsecureSkipVerify: true})
	_, _, _, err := r.Execute(context.Background(), client, "http://should-not-use:1", map[string]interface{}{})
	if err != nil {
		t.Fatalf("expected success with custom URL, got: %v", err)
	}

	// The request should have gone to our test server, not the base URL
	if receivedHost == "" {
		t.Fatal("expected request to reach our test server")
	}
}

func TestExecuteUsesIsolatedBodyPerCall(t *testing.T) {
	var (
		mu         sync.Mutex
		receivedID = make(map[string]int)
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()

		var payload map[string]interface{}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		id := payload["id"].(string)

		mu.Lock()
		receivedID[id]++
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:       "isolation",
		Method:     "POST",
		Path:       "/submit",
		ParamsBody: []string{"id"},
		Body: map[string]interface{}{
			"fixed": "value",
		},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})

	var wg sync.WaitGroup
	inputs := []string{"a", "b", "c", "d"}

	for _, id := range inputs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, _, _, err := r.Execute(context.Background(), client, server.URL, map[string]interface{}{"id": id})
			if err != nil {
				t.Errorf("execute failed: %v", err)
			}
		}(id)
	}

	wg.Wait()

	for _, id := range inputs {
		if receivedID[id] != 1 {
			t.Fatalf("expected id %s once, got %d", id, receivedID[id])
		}
	}

	if _, hasID := r.Body["id"]; hasID {
		t.Fatalf("request body mutated unexpectedly: %+v", r.Body)
	}
}

// TestExecuteConcurrentWithEmptyBody exercises concurrent execution when Body is
// nil and when Body is empty, verifying no data races or panics occur.
// This covers spec scenario "Empty or absent body remains safe".
func TestExecuteConcurrentWithNilBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:       "nil-body",
		Method:     "POST",
		Path:       "/empty",
		ParamsBody: []string{},
		Body:       nil,
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})

	var wg sync.WaitGroup
	const workers = 8

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, err := r.Execute(context.Background(), client, server.URL, map[string]interface{}{})
			if err != nil {
				t.Errorf("execute with nil body failed: %v", err)
			}
		}()
	}

	wg.Wait()
}

func TestExecuteConcurrentWithEmptyBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	r := &Request{
		Name:       "empty-body",
		Method:     "POST",
		Path:       "/empty",
		ParamsBody: []string{},
		Body:       map[string]interface{}{},
	}

	client := httpclient.New(httpclient.Config{BaseURL: server.URL, InsecureSkipVerify: true})

	var wg sync.WaitGroup
	const workers = 8

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, err := r.Execute(context.Background(), client, server.URL, map[string]interface{}{})
			if err != nil {
				t.Errorf("execute with empty body failed: %v", err)
			}
		}()
	}

	wg.Wait()
}
