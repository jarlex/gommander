package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jarlex/gommander/gerrors"
	"github.com/jarlex/gommander/httpclient"
	"github.com/jarlex/gommander/report"
	"github.com/jarlex/gommander/step"
)

type Plan struct {
	Type         string   `json:"type"`
	Name         string   `json:"name"`
	AuthType     string   `json:"authType"`
	AuthUser     string   `json:"authUser"`
	AuthPass     string   `json:"authPass"`
	AuthEndpoint string   `json:"authEndpoint"`
	URL          string   `json:"url"`
	Path         string   `json:"path"`
	Insecure     bool     `json:"insecure"`
	Timeout      string   `json:"timeout"`
	StepsNames   []string `json:"steps"`
	Steps        []*step.Step
}

func Read(filePath string, steps map[string]*step.Step) (*Plan, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read plan file %s: %w", filePath, err)
	}

	var p Plan
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("parse plan file %s: %w", filePath, err)
	}

	var valErrs []*gerrors.ValidationError
	if p.Name == "" {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "name"})
	}
	if p.URL == "" {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "url"})
	}
	if len(p.StepsNames) == 0 {
		valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "steps"})
	}
	if p.Timeout != "" {
		if _, err := time.ParseDuration(p.Timeout); err != nil {
			valErrs = append(valErrs, &gerrors.ValidationError{File: filePath, Field: "timeout", Message: fmt.Sprintf("invalid timeout duration: %v", err)})
		}
	}
	if len(valErrs) > 0 {
		return nil, &gerrors.ValidationErrors{Errs: valErrs}
	}

	for _, stepName := range p.StepsNames {
		resolvedStep := steps[stepName]
		if resolvedStep == nil {
			return nil, fmt.Errorf("plan %s references unknown step %s", filePath, stepName)
		}
		p.Steps = append(p.Steps, resolvedStep)
	}

	return &p, nil
}

func (p *Plan) Execute(ctx context.Context, w io.Writer, onResult func(report.RequestResult)) (*report.PlanResult, error) {
	cfg := httpclient.Config{
		BaseURL:            p.URL,
		InsecureSkipVerify: p.Insecure,
	}

	if p.Timeout != "" {
		if d, err := time.ParseDuration(p.Timeout); err == nil {
			cfg.Timeout = d
		}
	}

	switch p.AuthType {
	case "basic":
		cfg.BasicAuth = &httpclient.BasicAuth{
			Username: p.AuthUser,
			Password: p.AuthPass,
		}
	}

	client := httpclient.New(cfg)

	result := &report.PlanResult{
		Name: p.Name,
	}

	now := time.Now()
	for _, s := range p.Steps {
		stepRes, err := s.Execute(ctx, client, p.URL, w, onResult)
		if err != nil {
			return result, err
		}
		result.Steps = append(result.Steps, *stepRes)
	}

	result.Duration = time.Since(now)

	result.Summary()
	if result.Failed > 0 {
		return result, &gerrors.TestFailureError{Details: fmt.Sprintf("%d requests failed", result.Failed)}
	}

	return result, nil
}
