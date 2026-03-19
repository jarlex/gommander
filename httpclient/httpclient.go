package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Doer abstracts HTTP execution. *http.Client satisfies this.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// BasicAuth holds credentials for HTTP Basic Authentication.
type BasicAuth struct {
	Username string
	Password string
}

// Config holds all settings needed to construct a Client.
type Config struct {
	BaseURL            string
	BasicAuth          *BasicAuth
	InsecureSkipVerify bool
	Timeout            time.Duration
}

// Client is an HTTP client that wraps a Doer with base URL and auth headers.
type Client struct {
	doer      Doer
	baseURL   string
	basicAuth *BasicAuth
}

// New creates a production Client from the given Config.
// It defaults Timeout to 30s if unset, and InsecureSkipVerify to false.
func New(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: cfg.InsecureSkipVerify, //nolint:gosec // user opt-in via config
		},
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}

	return &Client{
		doer:      httpClient,
		baseURL:   cfg.BaseURL,
		basicAuth: cfg.BasicAuth,
	}
}

// NewWithDoer creates a Client with an injected Doer for testing.
func NewWithDoer(doer Doer, baseURL string) *Client {
	return &Client{
		doer:    doer,
		baseURL: baseURL,
	}
}

// Do builds an HTTP request from the base URL + path, JSON-encodes the body,
// executes via the Doer, and JSON-decodes the response.
// It returns the decoded JSON map, the HTTP status code, and any error.
func (c *Client) Do(ctx context.Context, method, path string, body interface{}) (map[string]interface{}, int, error) {
	// Resolve URL: base + path
	resolvedURL, err := resolveURL(c.baseURL, path)
	if err != nil {
		return nil, 0, fmt.Errorf("resolve URL: %w", err)
	}

	// Encode body
	var bodyReader io.Reader
	if body != nil {
		buf := &bytes.Buffer{}
		if err := json.NewEncoder(buf).Encode(body); err != nil {
			return nil, 0, fmt.Errorf("encode body: %w", err)
		}
		bodyReader = buf
	}

	// Build request
	req, err := http.NewRequestWithContext(ctx, method, resolvedURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("create request: %w", err)
	}

	// Set headers
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.basicAuth != nil {
		req.SetBasicAuth(c.basicAuth.Username, c.basicAuth.Password)
	}

	// Execute
	resp, err := c.doer.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	// Handle 204 No Content
	if resp.StatusCode == http.StatusNoContent {
		return nil, resp.StatusCode, nil
	}

	// Decode response
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, resp.StatusCode, fmt.Errorf("decode response: %w", err)
	}

	return result, resp.StatusCode, nil
}

// resolveURL resolves a path against the base URL.
func resolveURL(base, path string) (string, error) {
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("parse base URL %q: %w", base, err)
	}

	pathURL, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("parse path %q: %w", path, err)
	}

	return baseURL.ResolveReference(pathURL).String(), nil
}
