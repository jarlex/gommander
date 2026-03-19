package httpclient

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type doerStub struct {
	status  int
	body    string
	err     error
	lastReq *http.Request
}

func (d *doerStub) Do(req *http.Request) (*http.Response, error) {
	d.lastReq = req
	if d.err != nil {
		return nil, d.err
	}
	return &http.Response{
		StatusCode: d.status,
		Body:       io.NopCloser(strings.NewReader(d.body)),
	}, nil
}

func TestDoSuccessJSONRoundTrip(t *testing.T) {
	stub := &doerStub{status: 200, body: `{"name":"Jo"}`}
	c := NewWithDoer(stub, "https://api.test")

	result, status, err := c.Do(context.Background(), "POST", "/users", map[string]interface{}{"name": "Jo"})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if status != 200 {
		t.Fatalf("expected status 200, got %d", status)
	}
	if result["name"] != "Jo" {
		t.Fatalf("expected name=Jo, got %v", result["name"])
	}
}

func TestDoSetsAuthHeaders(t *testing.T) {
	stub := &doerStub{status: 200, body: `{"ok":true}`}
	c := &Client{
		doer:      stub,
		baseURL:   "https://api.test",
		basicAuth: &BasicAuth{Username: "admin", Password: "secret"},
	}

	_, _, err := c.Do(context.Background(), "GET", "/protected", nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	user, pass, ok := stub.lastReq.BasicAuth()
	if !ok {
		t.Fatal("expected basic auth to be set")
	}
	if user != "admin" || pass != "secret" {
		t.Fatalf("expected admin:secret, got %s:%s", user, pass)
	}
}

func TestDoURLResolution(t *testing.T) {
	stub := &doerStub{status: 200, body: `{"ok":true}`}
	c := NewWithDoer(stub, "https://api.test")

	_, _, err := c.Do(context.Background(), "GET", "/users", nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if stub.lastReq.URL.String() != "https://api.test/users" {
		t.Fatalf("expected https://api.test/users, got %s", stub.lastReq.URL.String())
	}
}

func TestDoContextCancellationReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(200)
	}))
	defer server.Close()

	c := New(Config{BaseURL: server.URL, Timeout: 5 * time.Second})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, _, err := c.Do(ctx, "GET", "/slow", nil)
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}

func TestNewDefaultTimeout30s(t *testing.T) {
	c := New(Config{BaseURL: "https://example.com"})

	// The underlying doer should be an *http.Client with 30s timeout
	httpClient, ok := c.doer.(*http.Client)
	if !ok {
		t.Fatal("expected doer to be *http.Client")
	}
	if httpClient.Timeout != 30*time.Second {
		t.Fatalf("expected 30s timeout, got %v", httpClient.Timeout)
	}
}

func TestNewCustomTimeout(t *testing.T) {
	c := New(Config{BaseURL: "https://example.com", Timeout: 60 * time.Second})

	httpClient, ok := c.doer.(*http.Client)
	if !ok {
		t.Fatal("expected doer to be *http.Client")
	}
	if httpClient.Timeout != 60*time.Second {
		t.Fatalf("expected 60s timeout, got %v", httpClient.Timeout)
	}
}

func TestNewInsecureSkipVerifyDefaultsFalse(t *testing.T) {
	c := New(Config{BaseURL: "https://example.com"})

	httpClient, ok := c.doer.(*http.Client)
	if !ok {
		t.Fatal("expected doer to be *http.Client")
	}
	transport, ok := httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatal("expected transport to be *http.Transport")
	}
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("expected InsecureSkipVerify=false by default")
	}
}

func TestNewInsecureSkipVerifyTrue(t *testing.T) {
	c := New(Config{BaseURL: "https://example.com", InsecureSkipVerify: true})

	httpClient, ok := c.doer.(*http.Client)
	if !ok {
		t.Fatal("expected doer to be *http.Client")
	}
	transport, ok := httpClient.Transport.(*http.Transport)
	if !ok {
		t.Fatal("expected transport to be *http.Transport")
	}
	if !transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("expected InsecureSkipVerify=true when configured")
	}
}

func TestDoNonJSONResponseReturnsError(t *testing.T) {
	stub := &doerStub{status: 200, body: `not json`}
	c := NewWithDoer(stub, "https://api.test")

	_, _, err := c.Do(context.Background(), "GET", "/text", nil)
	if err == nil {
		t.Fatal("expected error for non-JSON response")
	}
	if !strings.Contains(err.Error(), "decode response") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDo204ReturnsNilMap(t *testing.T) {
	stub := &doerStub{status: 204, body: ``}
	c := NewWithDoer(stub, "https://api.test")

	result, status, err := c.Do(context.Background(), "DELETE", "/item/1", nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if status != 204 {
		t.Fatalf("expected status 204, got %d", status)
	}
	if result != nil {
		t.Fatalf("expected nil result for 204, got %v", result)
	}
}

func TestDoSetsContentTypeForBody(t *testing.T) {
	stub := &doerStub{status: 200, body: `{"ok":true}`}
	c := NewWithDoer(stub, "https://api.test")

	_, _, err := c.Do(context.Background(), "POST", "/data", map[string]interface{}{"key": "val"})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	ct := stub.lastReq.Header.Get("Content-Type")
	if ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %s", ct)
	}
}

func TestDoNoContentTypeWithoutBody(t *testing.T) {
	stub := &doerStub{status: 200, body: `{"ok":true}`}
	c := NewWithDoer(stub, "https://api.test")

	_, _, err := c.Do(context.Background(), "GET", "/data", nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	ct := stub.lastReq.Header.Get("Content-Type")
	if ct != "" {
		t.Fatalf("expected no Content-Type for nil body, got %s", ct)
	}
}

func TestNewWithDoerUsesInjectedDoer(t *testing.T) {
	stub := &doerStub{status: 200, body: `{"injected":true}`}
	c := NewWithDoer(stub, "https://test.local")

	result, _, err := c.Do(context.Background(), "GET", "/check", nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result["injected"] != true {
		t.Fatalf("expected injected=true, got %v", result["injected"])
	}
}
