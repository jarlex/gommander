package plan

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jarlex/gommander/httpclient"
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

	for _, stepName := range p.StepsNames {
		resolvedStep := steps[stepName]
		if resolvedStep == nil {
			return nil, fmt.Errorf("plan %s references unknown step %s", filePath, stepName)
		}
		p.Steps = append(p.Steps, resolvedStep)
	}

	return &p, nil
}

func (p *Plan) Execute(ctx context.Context) error {
	cfg := httpclient.Config{
		BaseURL:            p.URL,
		InsecureSkipVerify: p.Insecure,
	}

	switch p.AuthType {
	case "basic":
		cfg.BasicAuth = &httpclient.BasicAuth{
			Username: p.AuthUser,
			Password: p.AuthPass,
		}
	}

	client := httpclient.New(cfg)

	now := time.Now()
	for _, s := range p.Steps {
		if err := s.Execute(ctx, client, p.URL); err != nil {
			return err
		}
	}

	elapsed := time.Since(now)
	_, err := fmt.Fprintf(os.Stdout, "Full Plan: %d\n", elapsed)
	if err != nil {
		return errors.New("failed to write plan execution output")
	}

	return nil
}
