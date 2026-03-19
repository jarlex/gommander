package request

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jarlex/gommander/gerrors"
	"github.com/jarlex/gommander/httpclient"
)

type Request struct {
	Name       string                 `json:"name"`
	Method     string                 `json:"method"`
	URL        string                 `json:"url"`
	Path       string                 `json:"path"`
	Timeout    string                 `json:"timeout"`
	ParamsURL  []string               `json:"paramsURL"`
	ParamsBody []string               `json:"paramsBody"`
	Body       map[string]interface{} `json:"body"`
}

type requestJSON struct {
	Name       string                 `json:"name"`
	Method     string                 `json:"method"`
	URL        string                 `json:"url"`
	Path       string                 `json:"path"`
	Timeout    string                 `json:"timeout"`
	ParamsURL  []string               `json:"paramsURL"`
	ParamsBody []string               `json:"paramsBody"`
	Body       map[string]interface{} `json:"body"`
}

func Read(filePath string) (*Request, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read request file %s: %w", filePath, err)
	}

	var parsed requestJSON
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("parse request file %s: %w", filePath, err)
	}

	var valErrs []*gerrors.ValidationError
	if parsed.Name == "" {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "name"})
	}
	if parsed.Method == "" {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "method"})
	}
	if parsed.Path == "" {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "path"})
	}
	if parsed.Timeout != "" {
		if _, err := time.ParseDuration(parsed.Timeout); err != nil {
			valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "timeout", Message: fmt.Sprintf("invalid timeout duration: %v", err)})
		}
	}
	if len(valErrs) > 0 {
		return nil, &gerrors.ValidationErrors{Errs: valErrs}
	}

	var keys map[string]json.RawMessage
	if err := json.Unmarshal(raw, &keys); err != nil {
		return nil, fmt.Errorf("decode request keys %s: %w", filePath, err)
	}

	if _, hasLegacy := keys["ParamsBody"]; hasLegacy {
		return nil, fmt.Errorf("request %s uses legacy field 'ParamsBody'; migrate to canonical 'paramsBody'", parsed.Name)
	}

	r := Request(parsed)

	return &r, nil
}

func (r *Request) Execute(ctx context.Context, client *httpclient.Client, base string, callData map[string]interface{}) (map[string]interface{}, int, time.Duration, error) {
	// Determine base URL: request-level URL takes precedence over plan-level base
	effectiveBase := base
	if r.URL != "" {
		effectiveBase = r.URL
	}

	finalPath := r.Path
	// Substitute URL parameters
	if len(r.ParamsURL) != 0 {
		for _, param := range r.ParamsURL {
			value, ok := callData[param]
			if !ok {
				return nil, -1, -1, fmt.Errorf("necessary param %s not present", param)
			}

			var callDataFinal string
			switch typed := value.(type) {
			case float64:
				callDataFinal = fmt.Sprintf("%f", typed)
			case string:
				callDataFinal = typed
			default:
				callDataFinal = fmt.Sprintf("%v", typed)
			}
			finalRemplace := fmt.Sprintf("{{%s}}", param)
			if callDataFinal == "" {
				return nil, -1, -1, fmt.Errorf("necessary param %s not present", param)
			}
			finalPath = strings.Replace(finalPath, finalRemplace, callDataFinal, 1)
		}
	}

	body := cloneMap(r.Body)
	if len(r.ParamsBody) != 0 {
		for _, param := range r.ParamsBody {
			value, ok := callData[param]
			if !ok || value == "" {
				return nil, -1, -1, fmt.Errorf("necessary param %s not present", param)
			}
			body[param] = value
		}
	}

	if r.Timeout != "" {
		if d, err := time.ParseDuration(r.Timeout); err == nil {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}
	}

	now := time.Now()
	respJSON, statusCode, err := client.Do(ctx, r.Method, effectiveBase+finalPath, body)
	if err != nil {
		return nil, -1, -1, fmt.Errorf("Architecture Error: %s", err.Error())
	}

	elapsed := time.Since(now)
	return respJSON, statusCode, elapsed, nil
}

func cloneMap(source map[string]interface{}) map[string]interface{} {
	if source == nil {
		return map[string]interface{}{}
	}

	cloned := make(map[string]interface{}, len(source))
	for key, value := range source {
		cloned[key] = cloneValue(value)
	}

	return cloned
}

func cloneValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		return cloneMap(typed)
	case []interface{}:
		copied := make([]interface{}, len(typed))
		for idx, item := range typed {
			copied[idx] = cloneValue(item)
		}
		return copied
	default:
		return typed
	}
}
